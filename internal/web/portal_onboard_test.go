package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestPortalOnboardGrant: a set-up grant belongs to the device and the
// portal it was given to, allows three issues and ends after ten minutes.
func TestPortalOnboardGrant(t *testing.T) {
	var po portalOnboard
	now := time.Now()
	tok := po.grant(onboardGrant{addr: "10.0.60.5", portal: "p1", user: "ana"}, now)
	if _, ok := po.use(tok, "10.0.60.6", "p1", now); ok {
		t.Error("another device used the grant")
	}
	if _, ok := po.use(tok, "10.0.60.5", "p2", now); ok {
		t.Error("another portal took the grant")
	}
	if _, ok := po.use("nope", "10.0.60.5", "p1", now); ok {
		t.Error("an unknown token was taken")
	}
	for i := 0; i < onboardGrantUses; i++ {
		g, ok := po.use(tok, "10.0.60.5", "p1", now)
		if !ok || g.user != "ana" {
			t.Fatalf("issue %d refused: %+v", i+1, g)
		}
	}
	if _, ok := po.use(tok, "10.0.60.5", "p1", now); ok {
		t.Error("the grant allowed more than three issues")
	}
	old := po.grant(onboardGrant{addr: "10.0.60.5", portal: "p1", user: "ana"}, now)
	if _, ok := po.use(old, "10.0.60.5", "p1", now.Add(onboardGrantTTL+time.Second)); ok {
		t.Error("an expired grant was used")
	}
	po.grant(onboardGrant{addr: "10.0.60.7", portal: "p1"}, now.Add(onboardGrantTTL+time.Second))
	if _, ok := po.grants[old]; ok {
		t.Error("expired grants are kept")
	}
}

// TestPortalOnboardFile: the Android certificate file goes out once, to
// the device it was made for, within five minutes.
func TestPortalOnboardFile(t *testing.T) {
	var po portalOnboard
	now := time.Now()
	f := onboardFile{addr: "10.0.60.5", portal: "p1", name: "ana.p12", ctype: "application/x-pkcs12", data: []byte("p12")}
	tok := po.putFile(f, now)
	if _, ok := po.takeFile(tok, "10.0.60.6", "p1", now); ok {
		t.Error("another device took the file")
	}
	// A wrong device spends the token: the file is gone for everyone.
	if _, ok := po.takeFile(tok, "10.0.60.5", "p1", now); ok {
		t.Error("the file survived a take from another device")
	}
	tok = po.putFile(f, now)
	got, ok := po.takeFile(tok, "10.0.60.5", "p1", now)
	if !ok || string(got.data) != "p12" {
		t.Fatal("the device's own file was refused")
	}
	if _, ok := po.takeFile(tok, "10.0.60.5", "p1", now); ok {
		t.Error("the file went out twice")
	}
	tok = po.putFile(f, now)
	if _, ok := po.takeFile(tok, "10.0.60.5", "p1", now.Add(onboardFileTTL+time.Second)); ok {
		t.Error("an expired file went out")
	}
}

func TestPortalOnboardMethods(t *testing.T) {
	for m, want := range map[string]bool{"login": true, "code": true, "oidc": true, "saml": true,
		"voucher": false, "accept": false, "register": false, "": false} {
		if accountMethod(m) != want {
			t.Errorf("accountMethod(%q) = %v", m, !want)
		}
	}
	for ua, want := range map[string]string{
		"Mozilla/5.0 (iPhone; CPU iPhone OS 27_2 like Mac OS X)":  "apple",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 15_0)":            "apple",
		"Mozilla/5.0 (Linux; Android 16; Pixel 9) Chrome/140":     "android",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) Firefox/140.0": "",
	} {
		if got := platformOf(ua); got != want {
			t.Errorf("platformOf(%q) = %q, want %q", ua, got, want)
		}
	}
	if fileName("../ana smith") != "ana-smith" || fileName("///") != "device" {
		t.Error("fileName lets path characters through")
	}
}

// TestPortalOnboardPage: the signed-in page offers the set-up with its
// grant, the Android page shows the file once with its password, and an
// account session without a grant is told how to get one.
func TestPortalOnboardPage(t *testing.T) {
	page := renderPortal(t, portalView{Title: "Lobby", Directory: true, SignedIn: true, User: "ana",
		Onboard: &portalOnboardView{Token: "tok123", SSID: "testudo-corp", Apple: true, Page: "https://portal.example/"}})
	for _, want := range []string{`action="/portal/onboard"`, `name="token" value="tok123"`, `value="apple"`, "testudo-corp"} {
		if !strings.Contains(page, want) {
			t.Errorf("the set-up lacks %q", want)
		}
	}
	if strings.Contains(page, `value="android"`) {
		t.Error("an Apple device is offered the Android set-up")
	}
	page = renderPortal(t, portalView{Title: "Lobby", Directory: true, Platform: "android",
		Android: &portalAndroidView{SSID: "testudo-corp", File: "/portal/onboard/file/f1", Password: "s3cret", Domain: "radius.example", Identity: "ana"}})
	for _, want := range []string{"/portal/onboard/file/f1", "s3cret", "radius.example", "/portal/onboard/server.crt"} {
		if !strings.Contains(page, want) {
			t.Errorf("the Android page lacks %q", want)
		}
	}
	page = renderPortal(t, portalView{Title: "Lobby", Vouchers: true, SignedIn: true, User: "ana", SetupSSID: "testudo-corp"})
	if strings.Contains(page, `action="/portal/onboard"`) || !strings.Contains(page, "sign in again with your account") {
		t.Error("a session without a grant is offered the set-up, or not told how")
	}
}

// TestPortalOnboardRoutesClosed: without its portal the set-up hands out
// nothing.
func TestPortalOnboardRoutesClosed(t *testing.T) {
	s := &Server{}
	mux := http.NewServeMux()
	s.portalOnboardRoutes(mux, "p1")
	for _, c := range []struct {
		method, path string
		want         int
	}{
		{http.MethodPost, "/portal/onboard", http.StatusServiceUnavailable},
		{http.MethodGet, "/portal/onboard/file/abc", http.StatusServiceUnavailable},
		{http.MethodGet, "/portal/onboard/server.crt", http.StatusNotFound},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader("token=x&platform=apple")))
		if w.Code != c.want {
			t.Errorf("%s %s: %d, want %d", c.method, c.path, w.Code, c.want)
		}
	}
}

// TestPortalPreviews: the guides' portal pictures render, and the set-up
// page offers both devices.
func TestPortalPreviews(t *testing.T) {
	s := &Server{}
	for name := range portalPreviews {
		w := httptest.NewRecorder()
		s.handleTestPortalPreview(w, httptest.NewRequest(http.MethodGet, "/api/test/portal-preview?page="+name, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Brightwater") {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	w := httptest.NewRecorder()
	s.handleTestPortalPreview(w, httptest.NewRequest(http.MethodGet, "/api/test/portal-preview?page=set-up", nil))
	if !strings.Contains(w.Body.String(), `value="apple"`) || !strings.Contains(w.Body.String(), `value="android"`) {
		t.Error("the set-up preview lacks a device")
	}
	w = httptest.NewRecorder()
	s.handleTestPortalPreview(w, httptest.NewRequest(http.MethodGet, "/api/test/portal-preview?page=nope", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("an unknown page: %d", w.Code)
	}
}
