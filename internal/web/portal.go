package web

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/mail"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/mailer"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/portal"
)

// The captive portal's page: each enabled portal of the node is served on
// its port, where the packet filter sends the web requests of the devices
// in its zones that have not signed in. A sign-in lets the device's
// address through for the session (the engine's map of users on the
// network holds it).

type portalState struct {
	mu      sync.Mutex
	servers map[int]*portalServer // by port
	limit   portal.Limiter
	pending portal.Pending
	steps   portalSteps
	sso     portalSSO
	onboard portalOnboard
}

type portalServer struct {
	id, version string
	srv         *http.Server
	cert        *portalCert // the HTTPS side's; nil on plain HTTP
}

const portalSession = 8 * time.Hour

// portalCSP: the page's own files only. Forms post to the portal itself;
// the single sign-on form's answer is a redirect to the provider, which
// form-action must allow (any https address: the provider is the model's).
const portalCSP = "default-src 'self'; img-src 'self' data:; form-action 'self' https:; frame-ancestors 'none'; base-uri 'none'"

// startPortals follows the model's portals.
func (s *Server) startPortals(ctx context.Context) {
	store := s.Engine.ConfigStore()
	if store == nil {
		return
	}
	s.portals.limit = portal.Limiter{Max: 10, Window: 5 * time.Minute}
	s.portals.pending = portal.Pending{TTL: 15 * time.Minute}
	changes, cancel := store.Subscribe(16)
	go func() {
		defer cancel()
		s.reconcilePortals()
		for {
			select {
			case <-ctx.Done():
				s.portals.mu.Lock()
				for _, p := range s.portals.servers {
					p.srv.Close()
				}
				s.portals.mu.Unlock()
				return
			case <-changes:
				s.reconcilePortals()
			}
		}
	}()
}

// nodePortals are the enabled portals that apply to this node, by port.
func (s *Server) nodePortals(st *confstore.State) map[int]*model.CaptivePortal {
	site, node := s.Engine.NodeLocation(st)
	out := map[int]*model.CaptivePortal{}
	for _, o := range st.List(model.KindCaptivePortal) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			continue
		}
		p := eff.(*model.CaptivePortal)
		if !p.Enabled {
			continue
		}
		out[portalHTTPPort(p)] = p
	}
	return out
}

// portalHTTPPort is where plain HTTP is caught (the firewall sends port 80
// of a device not signed in there); portalTLSPort serves the page.
func portalHTTPPort(p *model.CaptivePortal) int { return p.HTTPPort() }

func portalTLSPort(p *model.CaptivePortal) int { return p.HTTPSPort() }

func (s *Server) reconcilePortals() {
	st := s.modelState()
	if st == nil {
		return
	}
	// Each portal listens twice: plain HTTP, which only sends the browser
	// on, and HTTPS, which serves the page and every sign-in (ADR 0038).
	type want struct {
		p   *model.CaptivePortal
		tls bool
	}
	wants := map[int]want{}
	for port, p := range s.nodePortals(st) {
		wants[port] = want{p: p}
		wants[portalTLSPort(p)] = want{p: p, tls: true}
	}
	ps := &s.portals
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.servers == nil {
		ps.servers = map[int]*portalServer{}
	}
	for port, run := range ps.servers {
		w, ok := wants[port]
		if !ok || w.p.ID != run.id || w.tls != (run.cert != nil) {
			run.srv.Close()
			delete(ps.servers, port)
			continue
		}
		if run.cert != nil {
			run.cert.update(s, st, w.p)
		}
	}
	for port, w := range wants {
		if _, ok := ps.servers[port]; ok {
			continue
		}
		p := w.p
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
		if err != nil {
			log.Printf("portal %s: %v", p.Name, err)
			continue
		}
		run := &portalServer{id: p.ID}
		run.srv = &http.Server{Handler: s.portalRedirect(p.ID), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second}
		if w.tls {
			run.cert = &portalCert{}
			run.cert.update(s, st, p)
			run.srv.Handler = s.portalHandler(p.ID)
			run.srv.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: run.cert.get}
			ln = tls.NewListener(ln, run.srv.TLSConfig)
		}
		ps.servers[port] = run
		go func() {
			if err := run.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("portal %s: %v", p.Name, err)
			}
		}()
	}
}

// portalRedirect is the plain-HTTP side, where the firewall sends a
// device's web requests: every request goes on to the page on HTTPS. With
// a certificate of its own the portal is reached by its name, which the
// certificate is for; otherwise at the address the device reached (the
// node's in its zone), which needs no DNS before signing in and is in the
// local CA's certificate.
func (s *Server) portalRedirect(id string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, _ := s.portalOf(id)
		if p == nil {
			http.NotFound(w, r)
			return
		}
		local := ""
		if a, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
			local = a.String()
		}
		to := portalRedirectTarget(p, local)
		if to == "" {
			http.Error(w, "the portal has no address here", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, to, http.StatusFound)
	})
}

// portalRedirectTarget is the page's HTTPS address for a device that
// reached the node at local (host:port).
func portalRedirectTarget(p *model.CaptivePortal, local string) string {
	host := ""
	if !p.Certificate.IsZero() {
		host = p.Hostname
	}
	if host == "" {
		host, _, _ = net.SplitHostPort(local)
	}
	if host == "" {
		return ""
	}
	return "https://" + net.JoinHostPort(host, strconv.Itoa(portalTLSPort(p))) + "/"
}

// portalOf is the portal's object as it is now.
func (s *Server) portalOf(id string) (*model.CaptivePortal, *confstore.State) {
	st := s.modelState()
	if st == nil {
		return nil, nil
	}
	// The portal mails with its credential's value.
	st = s.Engine.FillSecrets(st)
	site, node := s.Engine.NodeLocation(st)
	o, ok := st.Get(model.KindCaptivePortal, id)
	if !ok {
		return nil, st
	}
	eff, _, err := model.Effective(o, site, node)
	if err != nil {
		return nil, st
	}
	return eff.(*model.CaptivePortal), st
}

type portalView struct {
	Title, Terms, Error, Notice, Email    string
	Vouchers, Directory, Accept, Register bool
	Confirm                               bool // a code was sent
	// The account sign-in: the name typed, the code field with the
	// password (the host's PAM), the code step's token.
	Username, CodeToken string
	PAMCode             bool
	// OIDC and SAML name the enabled identity providers when the portal
	// offers single sign-on.
	OIDC, SAML string
	SignedIn   bool
	User       string
	Until      string
	// Quarantine is set for a device in network access quarantine: the page
	// says why and what to do, and offers no sign-in.
	Quarantine *portalQuarantine
	// Device onboarding (ADR 0037 W14): what the device looks like, the
	// set-up after an account signed in, the Android set-up, and the
	// network a signed-in account could set up by signing in again.
	Platform  string
	Onboard   *portalOnboardView
	Android   *portalAndroidView
	SetupSSID string
}

type portalQuarantine struct {
	MAC, Reason, Since, Remediation string
}

// portalTmpl is the portal's page: the design system's LoginPage for
// guests (assets/portal.html).
var portalTmpl = template.Must(template.ParseFS(assetsFS, "assets/portal.html"))

// portalAssets are the console's files a portal serves: the page's styles,
// fonts and logo. Nothing else of the console is reachable from a guest
// network (need-to-know).
var portalAssets = map[string]bool{
	"tokens.css": true, "components.css": true, "login.css": true, "portal.css": true, "favicon.svg": true,
	"brand/testudo-horizontal-by-dateo-reversed.svg": true,
	"fonts/ibm-plex-sans-latin-wght-normal.woff2":    true, "fonts/ibm-plex-sans-latin-ext-wght-normal.woff2": true,
	"fonts/ibm-plex-sans-latin-wght-italic.woff2": true, "fonts/ibm-plex-mono-latin-400-normal.woff2": true,
	"fonts/ibm-plex-mono-latin-500-normal.woff2": true,
}

// portalStatic serves portalAssets from the console's prepared set.
func (s *Server) portalStatic(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/static/")
	if s.static == nil || !portalAssets[name] {
		http.NotFound(w, r)
		return
	}
	r2 := r.Clone(r.Context())
	r2.URL.Path = "/" + name
	s.static.ServeHTTP(w, r2)
}

// portalHandler serves one portal's page and sign-ins.
func (s *Server) portalHandler(id string) http.Handler {
	mux := http.NewServeMux()
	s.portalSSORoutes(mux, id)
	s.portalOnboardRoutes(mux, id)
	mux.HandleFunc("/static/", s.portalStatic)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", portalCSP)
		w.Header().Set("Cache-Control", "no-store")
		p, st := s.portalOf(id)
		if p == nil || !p.Enabled {
			http.Error(w, "this portal is closed", http.StatusServiceUnavailable)
			return
		}
		addr := clientIP(r)
		v := s.portalBaseView(p)
		v.Platform = platformOf(r.UserAgent())
		q, quarantined := s.Engine.NACQuarantineOf(addr)
		if quarantined {
			v.Quarantine = &portalQuarantine{MAC: q.MAC, Reason: q.Reason, Remediation: p.Remediation}
			if !q.Since.IsZero() {
				v.Quarantine.Since = q.Since.Local().Format("Mon 2 Jan 15:04")
			}
		}
		show := func(status int) { s.portalShow(w, p, addr, &v, status) }
		if r.Method != http.MethodPost {
			show(http.StatusOK)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "null" && !strings.HasSuffix(o, "://"+r.Host) {
			http.Error(w, "cross-origin request rejected", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
		_ = r.ParseForm()
		if quarantined {
			// Remediation page only: no sign-in, a check at most every ten
			// minutes.
			if r.URL.Path != "/portal/check" {
				v.Error = "This device is in quarantine: it cannot go online here."
				show(http.StatusForbidden)
				return
			}
			if s.Engine.NACAskCheck(q, addr) {
				v.Notice = "The IT team has your request. This page changes once the device is let out."
			} else {
				v.Notice = "Your request is already with the IT team."
			}
			show(http.StatusOK)
			return
		}
		if r.URL.Path == "/portal/logout" {
			s.Engine.PortalSignOut(p.ID, addr)
			v.Notice = "You are signed out."
			show(http.StatusOK)
			return
		}
		if !s.portals.limit.Allow(addr, time.Now()) {
			v.Error = "Too many attempts. Wait a few minutes."
			show(http.StatusTooManyRequests)
			return
		}
		if p.Terms != "" && r.URL.Path != "/portal/confirm" && r.URL.Path != "/portal/code" && r.FormValue("accept") != "1" {
			v.Error = "Accept the terms of use to go online."
			show(http.StatusBadRequest)
			return
		}
		if r.URL.Path == "/portal/sso" {
			s.portalSSOStart(w, r, p, addr, &v)
			return
		}
		user, until, err := s.portalSignIn(r.Context(), p, st, r, addr, &v)
		s.portalResult(w, p, addr, user, until, err, strings.TrimPrefix(r.URL.Path, "/portal/"), &v)
	})
	return mux
}

// portalBaseView is the page of p before anything happened.
func (s *Server) portalBaseView(p *model.CaptivePortal) portalView {
	v := portalView{Title: p.Title, Terms: p.Terms}
	if v.Title == "" {
		v.Title = "Guest network"
	}
	for _, m := range p.Methods {
		switch m {
		case "vouchers":
			v.Vouchers = true
		case "directory":
			v.Directory = true
		case "terms":
			v.Accept = true
		case "register":
			v.Register = true
		case "sso":
			// Single sign-on answers at the portal's name only (Rules):
			// without one the buttons would lead nowhere.
			if p.Hostname == "" {
				continue
			}
			if o := s.oidcProvider(); o != nil {
				v.OIDC = o.Name
			}
			if o := s.samlProvider(); o != nil {
				v.SAML = o.Name
			}
		}
	}
	return v
}

// portalShow writes the page, with the device's session when it has one.
func (s *Server) portalShow(w http.ResponseWriter, p *model.CaptivePortal, addr string, v *portalView, status int) {
	if en, ok := s.Engine.PortalSession(p.ID, addr); ok && v.Quarantine == nil {
		v.SignedIn, v.Until = true, en.Expires.Local().Format("Mon 15:04")
		if !strings.HasPrefix(en.User, "voucher:") && !strings.HasPrefix(en.User, "guest:") {
			v.User = en.User
			if v.Onboard == nil && v.Android == nil && !p.Onboard.IsZero() {
				if st := s.modelState(); st != nil {
					if ne, ok := st.Get(model.KindWiFiNetwork, p.Onboard.ID); ok {
						v.SetupSSID = ne.(*model.WiFiNetwork).SSID
					}
				}
			}
		}
	}
	w.Header().Set("Content-Security-Policy", portalCSP)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = portalTmpl.Execute(w, v)
}

// portalResult ends a sign-in attempt: an error, a step that goes on
// (an empty user), or the device online.
func (s *Server) portalResult(w http.ResponseWriter, p *model.CaptivePortal, addr, user string, until time.Time, err error, method string, v *portalView) {
	if err != nil {
		v.Error = err.Error()
		s.portalShow(w, p, addr, v, http.StatusForbidden)
		return
	}
	if user == "" { // a step: registration's, or the one-time code
		s.portalShow(w, p, addr, v, http.StatusOK)
		return
	}
	if err := s.Engine.PortalSignIn(p.ID, addr, user, nil, time.Until(until)); err != nil {
		v.Error = "The sign-in could not be recorded. Ask the staff."
		s.portalShow(w, p, addr, v, http.StatusInternalServerError)
		return
	}
	s.Engine.Audit(user, "portal.signin", fmt.Sprintf(`{"portal":%q,"from":%q,"method":%q}`, p.Name, addr, method), nil)
	v.Notice = "You are online in a moment."
	// The page of this answer is signed in, whether or not the session has
	// reached the engine's view yet (it lands with the firewall's change).
	v.SignedIn, v.Until = true, until.Local().Format("Mon 15:04")
	if !strings.HasPrefix(user, "voucher:") && !strings.HasPrefix(user, "guest:") {
		v.User = user
	}
	if accountMethod(method) {
		s.portalOnboardOffer(p, addr, user, v)
	}
	s.portalShow(w, p, addr, v, http.StatusOK)
}

func portalDuration(p *model.CaptivePortal) time.Duration {
	if d, err := time.ParseDuration(p.Duration); err == nil && d > 0 {
		return d
	}
	return portalSession
}

// portalSignIn checks one way of signing in and returns who signed in and
// until when; an empty user with no error is a step that goes on.
func (s *Server) portalSignIn(ctx context.Context, p *model.CaptivePortal, st *confstore.State, r *http.Request, addr string, v *portalView) (string, time.Time, error) {
	now := time.Now()
	allowed := func(m string) bool { return slices.Contains(p.Methods, m) }
	switch r.URL.Path {
	case "/portal/voucher":
		if !allowed("vouchers") {
			break
		}
		vo, err := s.Engine.UseVoucher(st, p.ID, r.FormValue("code"), now)
		if err != nil {
			return "", now, errors.New("That code does not work: " + err.Error() + ".")
		}
		others := 0
		for _, en := range s.Engine.PortalDevices(p.ID, vo.User) {
			if en.Address != addr {
				others++
			}
		}
		if others >= vo.Devices {
			return "", now, fmt.Errorf("That code is in use on %d devices already.", others)
		}
		return vo.User, vo.Until, nil
	case "/portal/accept":
		if allowed("terms") {
			return "guest:" + addr, now.Add(portalDuration(p)), nil
		}
	case "/portal/login":
		if !allowed("directory") {
			break
		}
		return s.portalLogin(ctx, p, st, r.FormValue("username"), r.FormValue("password"), r.FormValue("code"), addr, v)
	case "/portal/code":
		if !allowed("directory") {
			break
		}
		return s.portalCode(p, st, r.FormValue("step"), r.FormValue("code"), addr, v)
	case "/portal/register":
		if !allowed("register") {
			break
		}
		a, err := mail.ParseAddress(strings.TrimSpace(r.FormValue("email")))
		if err != nil || strings.ContainsAny(a.Address, "\r\n") || !portal.DomainAllowed(a.Address, p.RegisterDomains) {
			return "", now, errors.New("That email address cannot register here.")
		}
		code := s.portals.pending.New(addr, a.Address, now)
		if err := sendPortalCode(p, a.Address, code); err != nil {
			log.Printf("portal %s: mail: %v", p.Name, err)
			return "", now, errors.New("The code could not be sent. Ask the staff.")
		}
		v.Confirm, v.Email = true, a.Address
		return "", now, nil
	case "/portal/confirm":
		if !allowed("register") {
			break
		}
		email, ok := s.portals.pending.Take(addr, r.FormValue("code"), now)
		if !ok {
			v.Confirm = true
			return "", now, errors.New("That code does not work. Ask for a new one.")
		}
		return strings.ToLower(email), now.Add(portalDuration(p)), nil
	}
	return "", now, errors.New("That way of signing in is not offered here.")
}

// sendPortalCode mails a registration code: STARTTLS when the server
// offers it, a login only over TLS.
func sendPortalCode(p *model.CaptivePortal, to, code string) error {
	c, err := mailer.Open(p.SMTPServer, p.SMTPUser, p.SMTPPassword)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Mail(p.SMTPFrom); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	title := p.Title
	if title == "" {
		title = "Guest network"
	}
	fmt.Fprintf(wc, "From: %s\r\nTo: %s\r\nSubject: Your code for %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nYour code is %s. It is good for 15 minutes.\r\n",
		p.SMTPFrom, to, strings.NewReplacer("\r", " ", "\n", " ").Replace(title), code)
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}
