package web

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/oidcauth"
	"github.com/dateo/testudo/internal/samlauth"
)

// Single sign-on on the captive portal (docs/decisions/0038-portal-sign-in.md):
// the console's OIDC and SAML providers, answering at the portal's own
// HTTPS address. A flow belongs to the device and the portal that started
// it; the answer is checked the console's way, and the login then goes
// through portalAdmit like a password's (groups, second factor).

// portalSSOCallback is where the OIDC provider sends the browser back;
// the SAML provider posts to samlauth.ACSPath on the portal's address.
const portalSSOCallback = "/portal/sso/callback"

type portalSSOFlow struct {
	portal, addr string
	oidc         *oidcauth.Flow
	samlRequest  string
	created      time.Time
}

type portalSSO struct {
	mu    sync.Mutex
	flows map[string]portalSSOFlow // by OIDC state or SAML relay state
}

func (ps *portalSSO) put(key string, f portalSSOFlow) bool {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.flows == nil {
		ps.flows = map[string]portalSSOFlow{}
	}
	for k, v := range ps.flows {
		if time.Since(v.created) > oidcFlowTTL {
			delete(ps.flows, k)
		}
	}
	if len(ps.flows) >= oidcMaxFlows {
		return false
	}
	ps.flows[key] = f
	return true
}

// take returns the flow once, for the device and the portal that started
// it, while it is fresh.
func (ps *portalSSO) take(key, portal, addr string) (portalSSOFlow, bool) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	f, ok := ps.flows[key]
	delete(ps.flows, key)
	if !ok || f.portal != portal || f.addr != addr || time.Since(f.created) > oidcFlowTTL {
		return portalSSOFlow{}, false
	}
	return f, true
}

// portalBase is the portal's HTTPS address by its name, which the
// providers know; "" without a name.
func portalBase(p *model.CaptivePortal) string {
	if p.Hostname == "" {
		return ""
	}
	port := portalTLSPort(p)
	if port == 443 {
		return "https://" + p.Hostname
	}
	return "https://" + net.JoinHostPort(p.Hostname, strconv.Itoa(port))
}

var errPortalSSO = errors.New("Single sign-on is not available here. Ask the staff.")

// portalSSOStart sends the browser to the provider the form chose.
func (s *Server) portalSSOStart(w http.ResponseWriter, r *http.Request, p *model.CaptivePortal, addr string, v *portalView) {
	base := portalBase(p)
	via := r.FormValue("via")
	if base == "" || (via == "oidc" && v.OIDC == "") || (via == "saml" && v.SAML == "") || (via != "oidc" && via != "saml") {
		v.Error = errPortalSSO.Error()
		s.portalShow(w, p, addr, v, http.StatusForbidden)
		return
	}
	var key, to string
	f := portalSSOFlow{portal: p.ID, addr: addr, created: time.Now()}
	if via == "oidc" {
		c, _, err := s.oidcClientAt(r.Context(), base+portalSSOCallback)
		if err != nil {
			log.Printf("portal %s: oidc: %v", p.Name, err)
			v.Error = errPortalSSO.Error()
			s.portalShow(w, p, addr, v, http.StatusBadGateway)
			return
		}
		flow, u := c.Start()
		key, to, f.oidc = flow.State, u, &flow
	} else {
		sp, err := s.samlSPAt(base)
		if err != nil {
			log.Printf("portal %s: saml: %v", p.Name, err)
			v.Error = errPortalSSO.Error()
			s.portalShow(w, p, addr, v, http.StatusBadGateway)
			return
		}
		b := make([]byte, 24)
		_, _ = rand.Read(b)
		key = base64.RawURLEncoding.EncodeToString(b)
		id, u, err := sp.Start(key)
		if err != nil {
			log.Printf("portal %s: saml: %v", p.Name, err)
			v.Error = errPortalSSO.Error()
			s.portalShow(w, p, addr, v, http.StatusBadGateway)
			return
		}
		to, f.samlRequest = u, id
	}
	if !s.portals.sso.put(key, f) {
		v.Error = "Too many sign-ins at once. Try again in a moment."
		s.portalShow(w, p, addr, v, http.StatusServiceUnavailable)
		return
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// portalSSOFinish is the provider's answer, on the portal's mux: OIDC's
// callback or SAML's assertion consumer service.
func (s *Server) portalSSOFinish(id, via string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, st := s.portalOf(id)
		if p == nil || !p.Enabled {
			http.Error(w, "this portal is closed", http.StatusServiceUnavailable)
			return
		}
		addr := clientIP(r)
		v := s.portalBaseView(p)
		v.Platform = platformOf(r.UserAgent())
		if _, q := s.Engine.NACQuarantineOf(addr); q {
			v.Error = "This device is in quarantine: it cannot go online here."
			s.portalShow(w, p, addr, &v, http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		login, err := s.portalSSOLogin(r, p, addr, via)
		if err != nil {
			s.Engine.Audit(login.Username, "portal.signin", fmt.Sprintf(`{"portal":%q,"from":%q,"method":%q,"result":"denied"}`, p.Name, addr, via), err)
			v.Error = "The sign-in could not be verified. Start again."
			s.portalShow(w, p, addr, &v, http.StatusUnauthorized)
			return
		}
		// A proven single sign-on registers the person as a remote user,
		// as on the console (ADR I1).
		if _, err := identity.Resolve(st, login); !errors.Is(err, identity.ErrDisabled) {
			s.Engine.RegisterSignIn(login)
		}
		user, until, err := s.portalAdmit(p, st, login, false, addr, &v)
		s.portalResult(w, p, addr, user, until, err, via, &v)
	}
}

// portalSSOLogin checks the provider's answer against the flow the
// device started on this portal.
func (s *Server) portalSSOLogin(r *http.Request, p *model.CaptivePortal, addr, via string) (identity.Login, error) {
	base := portalBase(p)
	if base == "" {
		return identity.Login{}, errPortalSSO
	}
	if via == "oidc" {
		q := r.URL.Query()
		f, ok := s.portals.sso.take(q.Get("state"), p.ID, addr)
		if !ok || f.oidc == nil {
			return identity.Login{}, errors.New("unknown or old sign-in")
		}
		if e := q.Get("error"); e != "" {
			return identity.Login{}, errors.New(e)
		}
		c, _, err := s.oidcClientAt(r.Context(), base+portalSSOCallback)
		if err != nil {
			return identity.Login{}, err
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		id, _, err := c.Finish(ctx, *f.oidc, q.Get("code"))
		if err != nil {
			return identity.Login{}, err
		}
		return identity.Login{Source: identity.SourceOIDC, Username: id.Username, Subject: id.Subject, Groups: id.Groups}, nil
	}
	if r.Method != http.MethodPost {
		return identity.Login{}, errors.New("the answer must be posted")
	}
	f, ok := s.portals.sso.take(r.FormValue("RelayState"), p.ID, addr)
	if !ok || f.samlRequest == "" {
		return identity.Login{}, errors.New("unknown or old sign-in")
	}
	sp, err := s.samlSPAt(base)
	if err != nil {
		return identity.Login{}, err
	}
	id, err := sp.Finish(r, f.samlRequest)
	if err != nil {
		return identity.Login{}, err
	}
	return identity.Login{Source: identity.SourceSAML, Username: id.Username, Subject: id.Subject, Groups: id.Groups}, nil
}

// portalSSORoutes adds the providers' answers to a portal's mux. They come
// from the provider's page, so the portal's Origin check does not apply:
// the flow's state, bound to the device, is what protects them.
func (s *Server) portalSSORoutes(mux *http.ServeMux, id string) {
	mux.HandleFunc(portalSSOCallback, s.portalSSOFinish(id, "oidc"))
	mux.HandleFunc(samlauth.ACSPath, s.portalSSOFinish(id, "saml"))
	mux.HandleFunc("GET /portal/api", s.portalAPI(id))
}

// portalAPI answers the captive-portal API (RFC 8908) DHCP points devices
// at (RFC 8910): whether this device is held, where to sign in, and how
// long its session has left.
func (s *Server) portalAPI(id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := s.portalOf(id)
		if p == nil || !p.Enabled {
			http.Error(w, "this portal is closed", http.StatusServiceUnavailable)
			return
		}
		addr := clientIP(r)
		ans := map[string]any{"captive": true}
		if u := portalBase(p); u != "" {
			ans["user-portal-url"] = u + "/"
		}
		if en, ok := s.Engine.PortalSession(p.ID, addr); ok {
			if _, q := s.Engine.NACQuarantineOf(addr); !q {
				ans["captive"] = false
				if left := int(time.Until(en.Expires).Seconds()); left > 0 {
					ans["seconds-remaining"] = left
				}
				ans["can-extend-session"] = false
			}
		}
		w.Header().Set("Content-Type", "application/captive+json")
		w.Header().Set("Cache-Control", "private, no-store")
		_ = json.NewEncoder(w).Encode(ans)
	}
}
