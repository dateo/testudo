package web

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func pkce() (verifier, challenge string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}

func signInURL(challenge string) string {
	q := url.Values{"redirect_uri": {mobileSignInRedirect}, "code_challenge": {challenge},
		"code_challenge_method": {"S256"}, "state": {"st-1"}}
	return mobileSignInPath + "?" + q.Encode()
}

// TestMobileSignIn: the app signs in without a QR code (#105). Without a
// session the browser goes to the console's sign-in and comes back; signed
// in, it gets a code for the app's redirect, bound to the PKCE challenge,
// and its console session ends. Only the verifier claims the code.
func TestMobileSignIn(t *testing.T) {
	s, _ := mobileServer(t)
	verifier, challenge := pkce()

	// Not signed in: to the sign-in page, which returns here afterwards.
	w := httptest.NewRecorder()
	s.mux.ServeHTTP(w, httptest.NewRequest("GET", signInURL(challenge), nil))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Fatalf("no session: %d %q", w.Code, w.Header().Get("Location"))
	}
	var next *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == nextCookie {
			next = c
		}
	}
	if next == nil {
		t.Fatal("no way back after the sign-in")
	}
	back := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(next)
	if got := s.afterLogin(back, r); got != signInURL(challenge) {
		t.Fatalf("after the sign-in: %q", got)
	}

	// A bad request names what the app must send.
	for _, bad := range []string{
		mobileSignInPath + "?redirect_uri=https%3A%2F%2Fevil.example&code_challenge=" + challenge + "&code_challenge_method=S256&state=x",
		mobileSignInPath + "?redirect_uri=testudo%3A%2F%2Fsignin&code_challenge=short&code_challenge_method=S256&state=x",
		mobileSignInPath + "?redirect_uri=testudo%3A%2F%2Fsignin&code_challenge=" + challenge + "&code_challenge_method=plain&state=x",
	} {
		if c := do(t, s, aliceSession(t, s, "GET", bad, nil), nil); c != http.StatusBadRequest {
			t.Fatalf("%s: %d", bad, c)
		}
	}

	// Signed in: a code for the app, and the browser's session is over.
	r = aliceSession(t, s, "GET", signInURL(challenge), nil)
	w = httptest.NewRecorder()
	s.mux.ServeHTTP(w, r)
	loc, err := url.Parse(w.Header().Get("Location"))
	if w.Code != http.StatusSeeOther || err != nil || loc.Scheme+"://"+loc.Host != mobileSignInRedirect {
		t.Fatalf("signed in: %d %q", w.Code, w.Header().Get("Location"))
	}
	q := loc.Query()
	if q.Get("state") != "st-1" || q.Get("code") == "" || !strings.HasPrefix(q.Get("server"), "https://") || len(q["pin"]) == 0 {
		t.Fatalf("redirect: %v", q)
	}
	c, _ := r.Cookie(sessionCookieName)
	if s.loadSession(c.Value) != nil {
		t.Fatal("the browser's console session is still alive")
	}

	// Only the app with the verifier claims the code.
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ph := &phone{key: key}
	claim := map[string]any{"code": q.Get("code"), "platform": "ios", "public_key": ph.pub(t)}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", claim), nil); c != 404 {
		t.Fatalf("without the verifier: %d", c)
	}
	other, _ := pkce()
	claim["code_verifier"] = other
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", claim), nil); c != 404 {
		t.Fatalf("another verifier: %d", c)
	}
	claim["code_verifier"] = verifier
	var paired struct {
		DeviceID string `json:"device_id"`
		User     string
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", claim), &paired); c != 201 || paired.User != "alice" || paired.DeviceID == "" {
		t.Fatalf("with the verifier: %d %+v", c, paired)
	}
}
