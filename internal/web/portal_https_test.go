package web

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
)

// The captive portal on HTTPS and its sign-ins (docs/decisions/0038-portal-sign-in.md).

func TestPortalPorts(t *testing.T) {
	p := &model.CaptivePortal{}
	if portalHTTPPort(p) != 8008 || portalTLSPort(p) != 8009 {
		t.Errorf("defaults: %d %d", portalHTTPPort(p), portalTLSPort(p))
	}
	p = &model.CaptivePortal{Port: 80, TLSPort: 443, Hostname: "portal.example.com"}
	if got := portalBase(p); got != "https://portal.example.com" {
		t.Errorf("base on 443: %q", got)
	}
	p.TLSPort = 8443
	if got := portalBase(p); got != "https://portal.example.com:8443" {
		t.Errorf("base: %q", got)
	}
	if portalBase(&model.CaptivePortal{}) != "" {
		t.Error("a portal without a name has a base")
	}
	// The API is announced only by a name with a certificate of its own:
	// devices check its certificate.
	if p.APIURL() != "" {
		t.Errorf("API with the local authority's certificate: %q", p.APIURL())
	}
	p.Certificate = model.Ref[model.Certificate]{ID: "c1"}
	if got := p.APIURL(); got != "https://portal.example.com:8443/portal/api" {
		t.Errorf("API: %q", got)
	}
}

// TestPortalRedirectTarget: plain HTTP goes on to the page on HTTPS, at
// the address the device reached (no DNS before signing in), or by name
// when the portal has a certificate of its own for that name.
func TestPortalRedirectTarget(t *testing.T) {
	p := &model.CaptivePortal{Hostname: "portal.example.com"}
	if got := portalRedirectTarget(p, "192.168.60.1:8008"); got != "https://192.168.60.1:8009/" {
		t.Errorf("local CA: %q", got)
	}
	if got := portalRedirectTarget(p, "[fd00::1]:8008"); got != "https://[fd00::1]:8009/" {
		t.Errorf("IPv6: %q", got)
	}
	p.Certificate = model.Ref[model.Certificate]{ID: "c1"}
	if got := portalRedirectTarget(p, "192.168.60.1:8008"); got != "https://portal.example.com:8009/" {
		t.Errorf("own certificate: %q", got)
	}
	if got := portalRedirectTarget(&model.CaptivePortal{}, ""); got != "" {
		t.Errorf("no address: %q", got)
	}
}

func TestPortalRules(t *testing.T) {
	rule := func(p *model.CaptivePortal) []string {
		var out []string
		for _, e := range p.Rules() {
			out = append(out, e.Field)
		}
		return out
	}
	if got := rule(&model.CaptivePortal{Methods: []string{"vouchers"}}); len(got) != 0 {
		t.Errorf("a plain portal: %v", got)
	}
	if got := rule(&model.CaptivePortal{Methods: []string{"sso"}}); !slices.Contains(got, "hostname") {
		t.Errorf("sso without a name: %v", got)
	}
	if got := rule(&model.CaptivePortal{Certificate: model.Ref[model.Certificate]{ID: "c"}}); !slices.Contains(got, "hostname") {
		t.Errorf("a certificate without a name: %v", got)
	}
	if got := rule(&model.CaptivePortal{Port: 8008, TLSPort: 8008}); !slices.Contains(got, "tls_port") {
		t.Errorf("one port twice: %v", got)
	}
	if got := rule(&model.CaptivePortal{TLSPort: 8008}); !slices.Contains(got, "tls_port") {
		t.Errorf("the HTTPS port on the default plain one: %v", got)
	}
}

func TestPortalNames(t *testing.T) {
	guest, lan := "z-guest", "z-lan"
	p := &model.CaptivePortal{Hostname: "Portal.Example.com", Zones: []model.Ref[model.Zone]{{ID: guest}}}
	ifaces := []*model.Interface{
		{Enabled: true, Zone: model.Ref[model.Zone]{ID: guest}, Addresses: []string{"192.168.60.1/24", "fd60::1/64"}},
		{Enabled: true, Zone: model.Ref[model.Zone]{ID: lan}, Addresses: []string{"192.168.1.1/24"}},
		{Enabled: false, Zone: model.Ref[model.Zone]{ID: guest}, Addresses: []string{"192.168.61.1/24"}},
	}
	got := portalNamesOf(p, ifaces, nil)
	want := []string{"portal.example.com", "192.168.60.1", "fd60::1"}
	if !slices.Equal(got, want) {
		t.Errorf("names %v, want %v (the LAN's and a disabled interface's addresses stay out)", got, want)
	}
	if got := portalNamesOf(&model.CaptivePortal{}, nil, nil); !slices.Equal(got, []string{"testudo-portal"}) {
		t.Errorf("nothing to name: %v", got)
	}
}

// TestPortalSSOFlow: a provider's answer counts once, for the device and
// the portal that started the sign-in, while it is fresh.
func TestPortalSSOFlow(t *testing.T) {
	var ps portalSSO
	ps.put("s1", portalSSOFlow{portal: "p1", addr: "10.0.0.2", created: time.Now()})
	if _, ok := ps.take("s1", "p1", "10.0.0.3"); ok {
		t.Error("another device finished the sign-in")
	}
	ps.put("s2", portalSSOFlow{portal: "p1", addr: "10.0.0.2", created: time.Now()})
	if _, ok := ps.take("s2", "p2", "10.0.0.2"); ok {
		t.Error("another portal finished the sign-in")
	}
	ps.put("s3", portalSSOFlow{portal: "p1", addr: "10.0.0.2", created: time.Now()})
	if _, ok := ps.take("s3", "p1", "10.0.0.2"); !ok {
		t.Fatal("the device's own answer was refused")
	}
	if _, ok := ps.take("s3", "p1", "10.0.0.2"); ok {
		t.Error("an answer counted twice")
	}
	ps.put("s4", portalSSOFlow{portal: "p1", addr: "10.0.0.2", created: time.Now().Add(-oidcFlowTTL - time.Second)})
	if _, ok := ps.take("s4", "p1", "10.0.0.2"); ok {
		t.Error("an old sign-in was finished")
	}
}

func renderPortal(t *testing.T, v portalView) string {
	t.Helper()
	var b strings.Builder
	if err := portalTmpl.Execute(&b, v); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// TestPortalPageSteps: the page in the design system's LoginPage, with
// each way in, the code step and the host's code field.
func TestPortalPageSteps(t *testing.T) {
	page := renderPortal(t, portalView{Title: "Lobby Wi-Fi", Terms: "Be nice.", Vouchers: true, Directory: true, OIDC: "Entra ID"})
	for _, want := range []string{"Lobby Wi-Fi", `href="/static/tokens.css"`, "testudo-horizontal-by-dateo-reversed.svg",
		`action="/portal/voucher"`, `action="/portal/login"`, `action="/portal/sso"`, `value="oidc"`, "Continue with Entra ID", "I accept the terms of use"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(page, `value="saml"`) || strings.Contains(page, "<script") {
		t.Error("the page offers SAML without a provider, or needs a script")
	}
	page = renderPortal(t, portalView{Title: "Lobby", Directory: true, Username: "ana", PAMCode: true})
	if !strings.Contains(page, `id="pamcode" name="code"`) || !strings.Contains(page, `value="ana"`) {
		t.Error("the host's code field is missing beside the password")
	}
	page = renderPortal(t, portalView{Title: "Lobby", Directory: true, Vouchers: true, Username: "ana", CodeToken: "tok123"})
	if !strings.Contains(page, `action="/portal/code"`) || !strings.Contains(page, `name="step" value="tok123"`) {
		t.Error("the code step is missing")
	}
	if strings.Contains(page, `action="/portal/voucher"`) || strings.Contains(page, `name="password"`) {
		t.Error("the code step shows the other ways in")
	}
	page = renderPortal(t, portalView{Title: "Lobby", Vouchers: true, SignedIn: true, User: "ana", Until: "Sat 18:00"})
	if !strings.Contains(page, "You are online as") || !strings.Contains(page, `action="/portal/logout"`) {
		t.Error("the signed-in page")
	}
}

// TestPortalStatic: a guest network gets the page's styles, fonts and
// logo, and nothing else of the console.
func TestPortalStatic(t *testing.T) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatal(err)
	}
	set, err := newStaticSet(sub)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{static: set}
	for name := range portalAssets {
		if _, ok := set.files[name]; !ok {
			t.Errorf("the portal names %s, which is not an asset", name)
		}
	}
	get := func(path string) int {
		w := httptest.NewRecorder()
		s.portalStatic(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w.Code
	}
	for _, ok := range []string{"/static/tokens.css", "/static/portal.css", "/static/fonts/ibm-plex-sans-latin-wght-normal.woff2"} {
		if c := get(ok); c != http.StatusOK {
			t.Errorf("%s: %d", ok, c)
		}
	}
	for _, no := range []string{"/static/app.js", "/static/index.html", "/static/login.js", "/static/../tokens.css", "/static/brand/dateo-symbol.svg"} {
		if c := get(no); c != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", no, c)
		}
	}
	// Every file the portal's styles reference is served too.
	for _, css := range []string{"tokens.css", "components.css", "login.css", "portal.css"} {
		for _, m := range staticRef.FindAllStringSubmatch(string(set.files[css].body), -1) {
			if !portalAssets[m[1]] {
				t.Errorf("%s references %s, which the portal does not serve", css, m[1])
			}
		}
	}
}

// TestPortalCodeStep: the code step belongs to the device and the portal
// that proved the password, and allows a few tries in a few minutes.
func TestPortalCodeStep(t *testing.T) {
	var ps portalSteps
	now := time.Now()
	tok := ps.start(portalStep{addr: "10.0.0.2", portal: "p1"}, now)
	if _, ok := ps.take(tok, "10.0.0.3", "p1", now); ok {
		t.Error("another device used the step")
	}
	tok = ps.start(portalStep{addr: "10.0.0.2", portal: "p1"}, now)
	for i := 0; i < portalStepTries; i++ {
		if _, ok := ps.take(tok, "10.0.0.2", "p1", now); !ok {
			t.Fatalf("try %d refused", i+1)
		}
	}
	if _, ok := ps.take(tok, "10.0.0.2", "p1", now); ok {
		t.Error("more tries than allowed")
	}
	tok = ps.start(portalStep{addr: "10.0.0.2", portal: "p1"}, now)
	if _, ok := ps.take(tok, "10.0.0.2", "p1", now.Add(portalStepTTL+time.Second)); ok {
		t.Error("a late step was taken")
	}
	tok = ps.start(portalStep{addr: "10.0.0.2", portal: "p1"}, now)
	ps.end(tok)
	if _, ok := ps.take(tok, "10.0.0.2", "p1", now); ok {
		t.Error("an ended step was taken")
	}
}

// A guest of an HA pair reaches the portal on the zone's virtual address
// (the scan lab's tdo1 and tdo2: 10.66.82.1), and the portal sends the
// browser on to HTTPS on that address: the certificate must name it.
func TestPortalNamesHAPair(t *testing.T) {
	guest := "z-guest"
	p := &model.CaptivePortal{Zones: []model.Ref[model.Zone]{{ID: guest}}}
	gi := &model.Interface{Enabled: true, Zone: model.Ref[model.Zone]{ID: guest}, Addresses: []string{"10.66.82.2/24"}}
	gi.ID = "if-guest"
	li := &model.Interface{Enabled: true, Zone: model.Ref[model.Zone]{ID: "z-lan"}, Addresses: []string{"10.66.80.2/24"}}
	li.ID = "if-lan"
	pair := &model.HAPair{Instances: []model.VRRPInstance{
		{Interface: model.Ref[model.Interface]{ID: "if-guest"}, VRID: 82, VirtualIPs: []string{"10.66.82.1/24"}},
		{Interface: model.Ref[model.Interface]{ID: "if-lan"}, VRID: 80, VirtualIPs: []string{"10.66.80.1/24"}},
	}}
	got := portalNamesOf(p, []*model.Interface{gi, li}, []*model.HAPair{pair})
	if want := []string{"10.66.82.1", "10.66.82.2"}; !slices.Equal(got, want) {
		t.Errorf("names %v, want %v (the guest zone's virtual address, not the LAN's)", got, want)
	}
}
