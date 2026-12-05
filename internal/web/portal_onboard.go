package web

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/wifiprofile"
)

// Device onboarding at the captive portal
// (docs/decisions/0037-wifi-access-point.md W14). A sign-in with an account
// (a password with its second factor, the host's PAM, single sign-on; not a
// voucher, the terms or a registration) gives the page a set-up grant: a
// token only that page holds, for that device and portal, for ten minutes.
// With it the device gets a certificate for the portal's Enterprise
// network, inside an Apple profile or as a PKCS#12 file for Android. The
// session's address alone is not enough: an address can be taken over on
// a guest network, a page served over HTTPS cannot.

const (
	onboardGrantTTL  = 10 * time.Minute
	onboardGrantUses = 3
	onboardFileTTL   = 5 * time.Minute
)

type onboardGrant struct {
	addr, portal, user string
	expires            time.Time
	uses               int
}

type onboardFile struct {
	addr, portal string
	name, ctype  string
	data         []byte
	expires      time.Time
}

type portalOnboard struct {
	mu     sync.Mutex
	grants map[string]*onboardGrant
	files  map[string]*onboardFile
}

func onboardToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (po *portalOnboard) grant(g onboardGrant, now time.Time) string {
	po.mu.Lock()
	defer po.mu.Unlock()
	if po.grants == nil {
		po.grants = map[string]*onboardGrant{}
	}
	for k, v := range po.grants {
		if now.After(v.expires) {
			delete(po.grants, k)
		}
	}
	g.expires = now.Add(onboardGrantTTL)
	tok := onboardToken()
	po.grants[tok] = &g
	return tok
}

// use counts one issue on the grant of tok, for the device and portal it
// was given to.
func (po *portalOnboard) use(tok, addr, portal string, now time.Time) (onboardGrant, bool) {
	po.mu.Lock()
	defer po.mu.Unlock()
	g, ok := po.grants[tok]
	if !ok || g.addr != addr || g.portal != portal || now.After(g.expires) || g.uses >= onboardGrantUses {
		return onboardGrant{}, false
	}
	g.uses++
	return *g, true
}

func (po *portalOnboard) putFile(f onboardFile, now time.Time) string {
	po.mu.Lock()
	defer po.mu.Unlock()
	if po.files == nil {
		po.files = map[string]*onboardFile{}
	}
	for k, v := range po.files {
		if now.After(v.expires) {
			delete(po.files, k)
		}
	}
	f.expires = now.Add(onboardFileTTL)
	tok := onboardToken()
	po.files[tok] = &f
	return tok
}

// takeFile hands a file out once, to the device it was made for.
func (po *portalOnboard) takeFile(tok, addr, portal string, now time.Time) (onboardFile, bool) {
	po.mu.Lock()
	defer po.mu.Unlock()
	f, ok := po.files[tok]
	delete(po.files, tok)
	if !ok || f.addr != addr || f.portal != portal || now.After(f.expires) {
		return onboardFile{}, false
	}
	return *f, true
}

// portalOnboardView offers the set-up after an account signed in.
type portalOnboardView struct {
	Token, SSID string
	Apple       bool // the device looks like an iPhone, iPad or Mac
	Android     bool
	Page        string // the portal's address, to open in the browser
}

// portalAndroidView is the Android set-up: the certificate file once, its
// password, and what to enter.
type portalAndroidView struct {
	SSID, File, Password, Domain, Identity string
}

// accountMethod says whether a sign-in method proves an account.
func accountMethod(method string) bool {
	switch method {
	case "login", "code", "oidc", "saml":
		return true
	}
	return false
}

func platformOf(ua string) string {
	switch {
	case strings.Contains(ua, "Android"):
		return "android"
	case strings.Contains(ua, "iPhone"), strings.Contains(ua, "iPad"), strings.Contains(ua, "Macintosh"):
		return "apple"
	}
	return ""
}

// portalOnboardOffer gives the page of a fresh account sign-in its set-up
// grant, when the portal sets devices up.
func (s *Server) portalOnboardOffer(p *model.CaptivePortal, addr, user string, v *portalView) {
	if p.Onboard.IsZero() {
		return
	}
	st := s.modelState()
	if st == nil {
		return
	}
	ne, ok := st.Get(model.KindWiFiNetwork, p.Onboard.ID)
	if !ok {
		return
	}
	o := &portalOnboardView{Token: s.portals.onboard.grant(onboardGrant{addr: addr, portal: p.ID, user: user}, time.Now()),
		SSID: ne.(*model.WiFiNetwork).SSID, Page: portalPageURL(p, addr)}
	switch v.Platform {
	case "apple":
		o.Apple = true
	case "android":
		o.Android = true
	default:
		o.Apple, o.Android = true, true
	}
	v.Onboard = o
}

// portalPageURL is where the person opens the portal in the browser: a
// phone's sign-in sheet does not install profiles or save files.
func portalPageURL(p *model.CaptivePortal, local string) string {
	return portalRedirectTarget(p, local)
}

// portalOnboardRoutes adds the set-up to a portal's mux.
func (s *Server) portalOnboardRoutes(mux *http.ServeMux, id string) {
	mux.HandleFunc("POST /portal/onboard", s.portalOnboardIssue(id))
	mux.HandleFunc("GET /portal/onboard/file/{tok}", s.portalOnboardFile(id))
	mux.HandleFunc("GET /portal/onboard/server.crt", s.portalOnboardServerCert(id))
}

func (s *Server) portalOnboardIssue(id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, st := s.portalOf(id)
		if p == nil || !p.Enabled {
			http.Error(w, "this portal is closed", http.StatusServiceUnavailable)
			return
		}
		addr := clientIP(r)
		v := s.portalBaseView(p)
		if o := r.Header.Get("Origin"); o != "" && o != "null" && !strings.HasSuffix(o, "://"+r.Host) {
			http.Error(w, "cross-origin request rejected", http.StatusForbidden)
			return
		}
		if _, q := s.Engine.NACQuarantineOf(addr); q {
			v.Error = "This device is in quarantine: it cannot be set up here."
			s.portalShow(w, p, addr, &v, http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<14)
		_ = r.ParseForm()
		g, ok := s.portals.onboard.use(r.FormValue("token"), addr, p.ID, time.Now())
		if !ok {
			v.Error = "The set-up has expired. Sign in again with your account to set up this device."
			s.portalShow(w, p, addr, &v, http.StatusForbidden)
			return
		}
		platform := r.FormValue("platform")
		if platform != "apple" && platform != "android" {
			http.Error(w, "unknown platform", http.StatusBadRequest)
			return
		}
		device := map[string]string{"apple": "Apple device", "android": "Android device"}[platform]
		if ua := r.UserAgent(); strings.Contains(ua, "iPhone") {
			device = "iPhone"
		} else if strings.Contains(ua, "iPad") {
			device = "iPad"
		} else if strings.Contains(ua, "Macintosh") {
			device = "Mac"
		}
		ident, network, err := s.Engine.OnboardDevice(r.Context(), p.ID, g.user, device)
		if err != nil {
			var refusal engine.ErrOnboard
			if errors.As(err, &refusal) {
				v.Error = refusal.Msg
			} else {
				log.Printf("portal %s: onboarding %s: %v", p.Name, g.user, err)
				v.Error = "The device could not be set up. Try again in a moment."
			}
			s.portalShow(w, p, addr, &v, http.StatusConflict)
			return
		}
		if platform == "apple" {
			prof, err := wifiprofile.AppleTLS(st, network.ID, ident)
			if err != nil {
				log.Printf("portal %s: onboarding %s: %v", p.Name, g.user, err)
				v.Error = "The device could not be set up. Try again in a moment."
				s.portalShow(w, p, addr, &v, http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", wifiprofile.ContentType)
			w.Header().Set("Content-Disposition", `attachment; filename="`+prof.Name+`"`)
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(prof.Data)
			return
		}
		data, pass, err := wifiprofile.PKCS12(ident)
		srv, serr := wifiprofile.ServerOf(st, network.ID)
		if err != nil || serr != nil {
			log.Printf("portal %s: onboarding %s: %v %v", p.Name, g.user, err, serr)
			v.Error = "The device could not be set up. Try again in a moment."
			s.portalShow(w, p, addr, &v, http.StatusInternalServerError)
			return
		}
		tok := s.portals.onboard.putFile(onboardFile{addr: addr, portal: p.ID, name: fileName(ident.Username) + ".p12",
			ctype: "application/x-pkcs12", data: data}, time.Now())
		domain := ""
		if len(srv.Names) > 0 {
			domain = srv.Names[0]
		}
		v.Android = &portalAndroidView{SSID: network.SSID, File: "/portal/onboard/file/" + tok, Password: pass, Domain: domain, Identity: ident.Username}
		s.portalShow(w, p, addr, &v, http.StatusOK)
	}
}

// portalOnboardFile hands an Android device its certificate file once.
func (s *Server) portalOnboardFile(id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := s.portalOf(id)
		if p == nil || !p.Enabled {
			http.Error(w, "this portal is closed", http.StatusServiceUnavailable)
			return
		}
		f, ok := s.portals.onboard.takeFile(r.PathValue("tok"), clientIP(r), p.ID, time.Now())
		if !ok {
			http.Error(w, "this file was handed out already or has expired: set the device up again", http.StatusGone)
			return
		}
		w.Header().Set("Content-Type", f.ctype)
		w.Header().Set("Content-Disposition", `attachment; filename="`+f.name+`"`)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(f.data)
	}
}

// portalOnboardServerCert is the certificate an Android device checks the
// network's RADIUS server against. It is public; only a portal that sets
// devices up serves it.
func (s *Server) portalOnboardServerCert(id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, st := s.portalOf(id)
		if p == nil || !p.Enabled || p.Onboard.IsZero() {
			http.NotFound(w, r)
			return
		}
		srv, err := wifiprofile.ServerOf(st, p.Onboard.ID)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.crt"`, fileName(srv.Name)))
		_, _ = w.Write(srv.Anchor)
	}
}

func fileName(s string) string {
	out := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, s)
	if out = strings.Trim(out, "-."); out == "" {
		out = "device"
	}
	return out
}
