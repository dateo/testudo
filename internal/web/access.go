package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/cluster"
	"github.com/dateo/testudo/internal/lbrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/signins"
)

// Access to published services. A load-balancer router can require a login
// and membership in a group. The proxy asks this program about every
// request to such a router (forward authentication, on loopback), and this
// file is the answer.
//
// A visitor without access is sent to the console to log in, by whichever
// way they normally do. The console then hands the browser a ticket for
// the service's host name; presenting it there sets a cookie for that host.
// The cookie is only a reference: what it refers to is the visitor's
// console session, so logging out, losing the group or being disabled
// closes the published service at the next request.

const (
	accessCookie = "testudo_access"
	ticketParam  = "testudo_ticket"
	ticketTTL    = time.Minute
	nextCookie   = "testudo_next"
)

// accessPass is a ticket (good once, for a minute) or a grant (the cookie
// of a published service, for as long as the console session lasts),
// named by the hash of its token (internal/signins). A ticket for a
// cluster session is the leader's, so the proxy that takes it may run on
// another member than the console that handed it out; a grant is the
// proxy's member's own.
type accessPass struct {
	// SID is the key of the console session (signins.Key of its token).
	SID     string    `json:"sid"`
	Host    string    `json:"host"`
	Expires time.Time `json:"expires"`
}

// consoleURL is the address people reach this console at: the configured
// one, or the one the identity provider redirects back to.
func (s *Server) consoleURL() string {
	if s.PublicURL != "" {
		return strings.TrimRight(s.PublicURL, "/")
	}
	if p := s.oidcProvider(); p != nil {
		if u, err := url.Parse(p.RedirectURL); err == nil && u.Host != "" {
			return u.Scheme + "://" + u.Host
		}
	}
	return ""
}

func hostOnly(h string) string {
	if host, _, err := net.SplitHostPort(h); err == nil {
		return strings.ToLower(host)
	}
	return strings.ToLower(h)
}

// protectedHost reports whether an enabled router that requires a login
// serves the host. Tickets are only made for such hosts, so the login page
// cannot be used to send a browser somewhere else.
func (s *Server) protectedHost(host string) bool {
	st := s.modelState()
	if st == nil {
		return false
	}
	host = hostOnly(host)
	if httpsResourceHost(st, host) {
		return true
	}
	for _, e := range st.List(model.KindLBRouter) {
		rt := e.(*model.LBRouter)
		if !rt.Enabled || len(rt.RequireGroups) == 0 {
			continue
		}
		for _, name := range rt.Hosts {
			name = strings.ToLower(name)
			if rest, ok := strings.CutPrefix(name, "*."); ok {
				if strings.HasSuffix(host, "."+rest) {
					return true
				}
			} else if name == host {
				return true
			}
		}
	}
	return false
}

// liveSession returns the console session with key when it is still
// good, brought up to date with the model and the provider. token is the
// session's own, when the request carries it ("" for a grant's).
func (s *Server) liveSession(r *http.Request, key, token string) *sessionRecord {
	rec := s.sessionByKey(key)
	if rec == nil || time.Now().After(rec.expiresAt) {
		return nil
	}
	if !s.current(rec) || !s.oidcFresh(r.Context(), rec, token) {
		return nil
	}
	return rec
}

// getPass finds the ticket or grant of token this member may use: the
// cluster's, or its own. name is where it is stored.
func (s *Server) getPass(prefix, token string, p *accessPass) (name string, ok bool) {
	if !validEntryID(token) {
		return "", false
	}
	key := s.keyOf(token)
	if name = signins.Name(prefix, "", key); s.shared.get(name, p) {
		return name, true
	}
	if member, _ := s.signInSelf(); member != "" {
		if name = signins.Name(prefix, member, key); s.shared.get(name, p) {
			return name, true
		}
	}
	return "", false
}

// handleForwardAuth answers the proxy: 2xx lets the request through, and
// anything else is sent to the visitor as it is.
func (s *Server) handleForwardAuth(w http.ResponseWriter, r *http.Request) {
	host := r.Header.Get("X-Forwarded-Host")
	proto := r.Header.Get("X-Forwarded-Proto")
	uri := r.Header.Get("X-Forwarded-Uri")
	if host == "" || !strings.HasPrefix(uri, "/") {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if proto != "https" {
		proto = "http"
	}
	resourceID := r.URL.Query().Get("resource")
	required := map[string]bool{}
	for _, g := range strings.Split(r.URL.Query().Get("groups"), ",") {
		if g != "" {
			required[g] = true
		}
	}
	// A visitor coming back from the console with a ticket.
	if u, err := url.ParseRequestURI(uri); err == nil && u.Query().Get(ticketParam) != "" {
		q := u.Query()
		ticket := q.Get(ticketParam)
		q.Del(ticketParam)
		u.RawQuery = q.Encode()
		var t accessPass
		name, ok := s.getPass(ticketEntry, ticket, &t)
		if ok {
			s.shared.del(name) // a ticket is good once
		}
		if ok && time.Now().Before(t.Expires) && t.Host == hostOnly(host) {
			id := newSessionID()
			expires := time.Now().Add(sessionTTL)
			if rec := s.sessionByKey(t.SID); rec != nil {
				expires = rec.expiresAt
			}
			_ = s.shared.put(signins.Name(grantEntry, s.recordsAs(), s.keyOf(id)), accessPass{SID: t.SID, Host: t.Host, Expires: expires})
			http.SetCookie(w, &http.Cookie{Name: accessCookie, Value: id, Path: "/", HttpOnly: true,
				Secure: proto == "https", SameSite: http.SameSiteLaxMode})
			// Absolute: the proxy would resolve a relative address against
			// this listener's own.
			http.Redirect(w, r, proto+"://"+host+u.RequestURI(), http.StatusFound)
			return
		}
		uri = u.RequestURI() // fall through and ask for a login again
	}

	if c, err := r.Cookie(accessCookie); err == nil {
		var g accessPass
		if name, ok := s.getPass(grantEntry, c.Value, &g); ok && g.Host == hostOnly(host) {
			if rec := s.liveSession(r, g.SID, ""); rec != nil {
				if resourceID != "" {
					s.httpsResourceAnswer(w, rec, resourceID, hostOnly(host))
					return
				}
				for _, id := range rec.principal.Groups {
					if required[id] {
						w.Header().Set("X-Forwarded-User", rec.user)
						w.WriteHeader(http.StatusOK)
						return
					}
				}
				s.Engine.Audit(rec.user, "access_denied", fmt.Sprintf(`{"host":%q,"reason":"not in a required group"}`, hostOnly(host)), nil)
				http.Error(w, "You are logged in as "+rec.user+", and this service is not open to you.", http.StatusForbidden)
				return
			}
			s.shared.del(name)
		}
	}

	console := s.consoleURL()
	if console == "" || (r.Header.Get("X-Forwarded-Method") != "" && r.Header.Get("X-Forwarded-Method") != http.MethodGet) {
		// Nowhere to send the visitor, or not a page load: refuse plainly.
		http.Error(w, "This service requires a login.", http.StatusUnauthorized)
		return
	}
	to := console + "/access/login?" + url.Values{"host": {host}, "proto": {proto}, "rd": {uri}}.Encode()
	http.Redirect(w, r, to, http.StatusFound)
}

// handleAccessLogin runs on the console, with a session: it hands the
// browser a ticket for the service it came from.
func (s *Server) handleAccessLogin(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	host, proto, rd := q.Get("host"), q.Get("proto"), q.Get("rd")
	if proto != "https" {
		proto = "http"
	}
	if !strings.HasPrefix(rd, "/") || strings.HasPrefix(rd, "//") || !s.protectedHost(host) {
		http.Error(w, "unknown service", http.StatusBadRequest)
		return
	}
	c, err := r.Cookie(sessionCookieName)
	var rec *sessionRecord
	if err == nil && validEntryID(c.Value) {
		rec = s.liveSession(r, s.keyOf(c.Value), c.Value)
	}
	if rec == nil {
		// Log in first, then come back here.
		http.SetCookie(w, &http.Cookie{Name: nextCookie, Value: url.QueryEscape(r.URL.RequestURI()), Path: "/", HttpOnly: true,
			Secure: s.TLS.Enabled(), SameSite: http.SameSiteLaxMode, MaxAge: 600})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	ticket := newSessionID()
	if err := s.newTicket(r.Context(), rec, c.Value, ticket, hostOnly(host)); err != nil {
		http.Error(w, "the ticket could not be stored", http.StatusServiceUnavailable)
		return
	}
	u, err := url.ParseRequestURI(rd)
	if err != nil {
		http.Error(w, "unknown service", http.StatusBadRequest)
		return
	}
	qq := u.Query()
	qq.Set(ticketParam, ticket)
	u.RawQuery = qq.Encode()
	http.Redirect(w, r, proto+"://"+host+u.RequestURI(), http.StatusFound)
}

// afterLogin is where a fresh login goes: back to the service that asked
// for it, or to the console.
func (s *Server) afterLogin(w http.ResponseWriter, r *http.Request) string {
	c, err := r.Cookie(nextCookie)
	if err != nil {
		return "/"
	}
	http.SetCookie(w, &http.Cookie{Name: nextCookie, Value: "", Path: "/", MaxAge: -1})
	next, err := url.QueryUnescape(c.Value)
	if err != nil || !(strings.HasPrefix(next, "/access/login?") || afterSignInTarget(next)) {
		return "/"
	}
	return next
}

// newTicket stores the ticket of token for the console session rec (whose
// own token is session) and host. A cluster session's ticket is the
// leader's, good on every member's proxy; on a member the leader is asked
// to store it, and while it cannot be reached the ticket is this
// member's own.
func (s *Server) newTicket(ctx context.Context, rec *sessionRecord, session, token, host string) error {
	key := s.keyOf(token)
	as := s.recordsAs()
	if rec.member == "" && as != "" && s.Engine != nil {
		body, _ := json.Marshal(ticketAsk{Session: session, Ticket: key, Host: host})
		_, err := s.Engine.AskLeader(ctx, opTicket, body)
		var refused *cluster.LeaderError
		if err == nil || errors.As(err, &refused) {
			return err
		}
	}
	return s.shared.put(signins.Name(ticketEntry, as, key), accessPass{SID: rec.key, Host: host, Expires: time.Now().Add(ticketTTL)})
}

// ticketAsk is a member's request for a ticket of a cluster session:
// Session is the session's token, which the browser presented to the
// member (its entry name, which every member can list, proves nothing).
type ticketAsk struct {
	Session string `json:"session"`
	Ticket  string `json:"ticket"`
	Host    string `json:"host"`
}

// askTicket stores, on the leader, the ticket the member from asks for:
// of a cluster session that is good, for a host that requires a login.
func (s *Server) askTicket(from string, body []byte) ([]byte, error) {
	var in ticketAsk
	if json.Unmarshal(body, &in) != nil || !signins.ValidKey(in.Ticket) || !validEntryID(in.Session) {
		return nil, errors.New("unreadable ticket")
	}
	key := signins.Key(in.Session)
	rec := s.sessionAt("", key)
	if rec == nil || time.Now().After(rec.expiresAt) || rec.enroll || rec.device != "" || !s.current(rec) {
		return nil, errors.New("no such session")
	}
	if !s.protectedHost(in.Host) {
		return nil, errors.New("unknown service")
	}
	if s.Engine != nil {
		s.Engine.Audit(rec.user, "access_ticket", fmt.Sprintf(`{"host":%q,"via":%q}`, hostOnly(in.Host), from), nil)
	}
	return nil, s.shared.put(signins.Name(ticketEntry, "", in.Ticket), accessPass{SID: key, Host: hostOnly(in.Host), Expires: time.Now().Add(ticketTTL)})
}

// dropAccess forgets the grants that hang on a console session, as far as
// this member may: the cluster's and its own (the leader collects the
// rest when they run out).
func (s *Server) dropAccess(key string) {
	self, _ := s.signInSelf()
	for _, name := range s.shared.names(grantEntry) {
		tag, _, ok := signins.Parse(grantEntry, name)
		// The former builds name a grant by its token.
		ok = ok || s.former()
		if ok && tag != "" && tag != signins.Tag(self) {
			continue
		}
		var g accessPass
		if !ok || !s.shared.get(name, &g) || g.SID == key {
			s.shared.del(name)
		}
	}
}

// validEntryID accepts what newSessionID makes, so a cookie or a ticket
// from a visitor cannot name anything else in the secret store.
func validEntryID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// httpsResourceAnswer decides about a request to an https resource of the
// access layer for a logged-in person (ADR 0036, DA4).
func (s *Server) httpsResourceAnswer(w http.ResponseWriter, rec *sessionRecord, resourceID, host string) {
	st := s.modelState()
	var res *model.AccessResource
	if st != nil {
		res = httpsResourceFor(st, resourceID, host)
	}
	if res == nil {
		http.Error(w, "unknown service", http.StatusForbidden)
		return
	}
	if under := accessUnder(st, rec, res, time.Now()); under != "" {
		w.Header().Set("X-Forwarded-User", rec.user)
		w.Header().Set(lbrender.GrantHeader, under)
		w.WriteHeader(http.StatusOK)
		return
	}
	s.Engine.Audit(rec.user, "access_denied", fmt.Sprintf(`{"host":%q,"resource":%q,"reason":"no grant"}`, host, res.ID), nil)
	http.Error(w, "You are logged in as "+rec.user+", and you have no access to "+res.Name+" now. Request it in the console.", http.StatusForbidden)
}
