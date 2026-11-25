package web

import (
	"context"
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

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/localauth"
	"github.com/noahzmr/testudo/internal/mailer"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/portal"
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
}

type portalServer struct {
	id, version string
	srv         *http.Server
}

const portalSession = 8 * time.Hour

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
		port := p.Port
		if port == 0 {
			port = fwrender.PortalPort
		}
		out[port] = p
	}
	return out
}

func (s *Server) reconcilePortals() {
	st := s.modelState()
	if st == nil {
		return
	}
	want := s.nodePortals(st)
	ps := &s.portals
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.servers == nil {
		ps.servers = map[int]*portalServer{}
	}
	for port, run := range ps.servers {
		if p, ok := want[port]; !ok || p.ID != run.id {
			run.srv.Close()
			delete(ps.servers, port)
		}
	}
	for port, p := range want {
		if _, ok := ps.servers[port]; ok {
			continue
		}
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
		if err != nil {
			log.Printf("portal %s: %v", p.Name, err)
			continue
		}
		srv := &http.Server{Handler: s.portalHandler(p.ID), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second}
		ps.servers[port] = &portalServer{id: p.ID, srv: srv}
		go func() {
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("portal %s: %v", p.Name, err)
			}
		}()
	}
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
	SignedIn                              bool
	User                                  string
	Until                                 string
	// Quarantine is set for a device in network access quarantine: the page
	// says why and what to do, and offers no sign-in.
	Quarantine *portalQuarantine
}

type portalQuarantine struct {
	MAC, Reason, Since, Remediation string
}

var portalTmpl = template.Must(template.New("portal").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}}</title><link rel="stylesheet" href="/portal/style.css"></head>
<body><main>
<h1>{{.Title}}</h1>
{{if .Error}}<p class="error" role="alert">{{.Error}}</p>{{end}}
{{if .Notice}}<p class="notice" role="status">{{.Notice}}</p>{{end}}
{{with .Quarantine}}<section class="quarantine"><h2>This device is in quarantine</h2>
<p>It cannot go online until the IT team lets it out.</p>
<dl><dt>Why</dt><dd>{{if .Reason}}{{.Reason}}{{else}}No reason was given.{{end}}</dd>
{{if .Since}}<dt>Since</dt><dd>{{.Since}}</dd>{{end}}
<dt>Device</dt><dd><code>{{.MAC}}</code></dd></dl>
{{if .Remediation}}<h2>What to do</h2><pre>{{.Remediation}}</pre>{{end}}
</section>
<form method="post" action="/portal/check"><p>Done what was asked? The IT team can check this device again.</p><button>Ask for a check</button></form>
{{else}}{{if .SignedIn}}
<p>You are online{{if .User}} as {{.User}}{{end}} until {{.Until}}.</p>
<form method="post" action="/portal/logout"><button>Sign out</button></form>
{{else}}
{{if .Terms}}<section class="terms"><h2>Terms of use</h2><pre>{{.Terms}}</pre></section>{{end}}
{{if .Vouchers}}<form method="post" action="/portal/voucher"><h2>Voucher</h2>
<label>Code <input name="code" autocomplete="off" autocapitalize="characters" required></label>
{{if .Terms}}<label class="check"><input type="checkbox" name="accept" value="1" required> I accept the terms of use</label>{{end}}
<button>Go online</button></form>{{end}}
{{if .Directory}}<form method="post" action="/portal/login"><h2>Account</h2>
<label>User <input name="username" autocomplete="username" required></label>
<label>Password <input type="password" name="password" autocomplete="current-password" required></label>
{{if .Terms}}<label class="check"><input type="checkbox" name="accept" value="1" required> I accept the terms of use</label>{{end}}
<button>Sign in</button></form>{{end}}
{{if .Register}}{{if .Confirm}}<form method="post" action="/portal/confirm"><h2>Code from your email</h2>
<p>We sent a code to {{.Email}}.</p>
<label>Code <input name="code" inputmode="numeric" autocomplete="one-time-code" required></label>
<button>Go online</button></form>{{else}}<form method="post" action="/portal/register"><h2>Register</h2>
<label>Email <input type="email" name="email" autocomplete="email" required></label>
{{if .Terms}}<label class="check"><input type="checkbox" name="accept" value="1" required> I accept the terms of use</label>{{end}}
<button>Send me a code</button></form>{{end}}{{end}}
{{if .Accept}}<form method="post" action="/portal/accept">
<label class="check"><input type="checkbox" name="accept" value="1" required> I accept the terms of use</label>
<button>Go online</button></form>{{end}}
{{end}}{{end}}
</main></body></html>
`))

const portalCSS = `:root{color-scheme:light dark;--fg:#1b1f24;--bg:#f6f7f9;--card:#fff;--line:#d5d9df;--accent:#0b6bcb;--err:#b42318}
@media (prefers-color-scheme:dark){:root{--fg:#e6e8eb;--bg:#111417;--card:#1b1f24;--line:#30363d;--accent:#4c9bf0;--err:#f97066}}
body{margin:0;background:var(--bg);color:var(--fg);font:16px/1.5 system-ui,sans-serif}
main{max-width:30rem;margin:2rem auto;padding:0 1rem}
h1{font-size:1.5rem}h2{font-size:1.1rem;margin:0 0 .5rem}
form,.terms{background:var(--card);border:1px solid var(--line);border-radius:8px;padding:1rem;margin:1rem 0}
label{display:block;margin:.5rem 0}input:not([type=checkbox]){display:block;width:100%;box-sizing:border-box;padding:.5rem;margin-top:.25rem;border:1px solid var(--line);border-radius:6px;background:var(--bg);color:var(--fg);font:inherit}
.check input{margin-right:.5rem}button{margin-top:.5rem;padding:.6rem 1.2rem;border:0;border-radius:6px;background:var(--accent);color:#fff;font:inherit;cursor:pointer}
button:focus-visible,input:focus-visible{outline:3px solid var(--accent);outline-offset:2px}
pre{white-space:pre-wrap;font:inherit;max-height:12rem;overflow:auto}.error{color:var(--err)}
.quarantine{background:var(--card);border:1px solid var(--err);border-radius:8px;padding:1rem;margin:1rem 0}
dl{display:grid;grid-template-columns:auto 1fr;gap:.25rem 1rem;margin:.5rem 0}dt{font-weight:600}dd{margin:0;overflow-wrap:anywhere}`

// portalHandler serves one portal's page and sign-ins.
func (s *Server) portalHandler(id string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/portal/style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte(portalCSS))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; form-action 'self'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		p, st := s.portalOf(id)
		if p == nil || !p.Enabled {
			http.Error(w, "this portal is closed", http.StatusServiceUnavailable)
			return
		}
		// A request that was sent here from elsewhere goes to the portal's
		// own address, which the browser then shows.
		if local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok && r.Method == http.MethodGet && !strings.HasPrefix(r.URL.Path, "/portal") && r.Host != "" && r.Host != local.String() {
			http.Redirect(w, r, "http://"+local.String()+"/", http.StatusFound)
			return
		}
		addr := clientIP(r)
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
			}
		}
		q, quarantined := s.Engine.NACQuarantineOf(addr)
		if quarantined {
			v.Quarantine = &portalQuarantine{MAC: q.MAC, Reason: q.Reason, Remediation: p.Remediation}
			if !q.Since.IsZero() {
				v.Quarantine.Since = q.Since.Local().Format("Mon 2 Jan 15:04")
			}
		}
		show := func(status int) {
			if en, ok := s.Engine.PortalSession(p.ID, addr); ok && !quarantined {
				v.SignedIn, v.Until = true, en.Expires.Local().Format("Mon 15:04")
				if !strings.HasPrefix(en.User, "voucher:") && !strings.HasPrefix(en.User, "guest:") {
					v.User = en.User
				}
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(status)
			_ = portalTmpl.Execute(w, v)
		}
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
		if p.Terms != "" && r.URL.Path != "/portal/confirm" && r.FormValue("accept") != "1" {
			v.Error = "Accept the terms of use to go online."
			show(http.StatusBadRequest)
			return
		}
		user, until, err := s.portalSignIn(r.Context(), p, st, r, addr, &v)
		if err != nil {
			v.Error = err.Error()
			show(http.StatusForbidden)
			return
		}
		if user == "" { // a step of registration
			show(http.StatusOK)
			return
		}
		if err := s.Engine.PortalSignIn(p.ID, addr, user, nil, time.Until(until)); err != nil {
			v.Error = "The sign-in could not be recorded. Ask the staff."
			show(http.StatusInternalServerError)
			return
		}
		s.Engine.Audit(user, "portal.signin", fmt.Sprintf(`{"portal":%q,"from":%q,"method":%q}`, p.Name, addr, strings.TrimPrefix(r.URL.Path, "/portal/")), nil)
		v.Notice = "You are online in a moment."
		show(http.StatusOK)
	})
	return mux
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
		user := strings.TrimSpace(r.FormValue("username"))
		if err := s.portalAccount(ctx, p, st, user, r.FormValue("password")); err != nil {
			return "", now, errors.New("That account cannot sign in here.")
		}
		return user, now.Add(portalDuration(p)), nil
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

// portalAccount checks an account of the console's users or directories
// and the portal's groups.
func (s *Server) portalAccount(ctx context.Context, p *model.CaptivePortal, st *confstore.State, user, pass string) error {
	if user == "" || pass == "" {
		return errors.New("no account")
	}
	var names []string // the account's groups, by name and claim
	if u := localauth.Find(st, user); u != nil {
		if _, err := localauth.Authenticate(st, s.Engine.LocalSecrets(), user, pass, "", time.Now()); err != nil {
			return err
		}
		for _, g := range u.Groups {
			names = append(names, g.ID)
		}
	} else {
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		ok := false
		for _, d := range s.directories(st) {
			groups, err := d.auth(cctx, user, pass)
			if err == nil {
				names, ok = groups, true
				break
			}
		}
		if !ok {
			return errors.New("not accepted")
		}
	}
	if len(p.DirectoryGroups) == 0 {
		return nil
	}
	for _, ref := range p.DirectoryGroups {
		o, ok := st.Get(model.KindGroup, ref.ID)
		if !ok {
			continue
		}
		g := o.(*model.Group)
		for _, n := range names {
			if n == g.ID || strings.EqualFold(n, g.Name) || g.Maps("portal", n) {
				return nil
			}
		}
	}
	return errors.New("not in the portal's groups")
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
