package web

import (
	"github.com/dateo/testudo/internal/signins"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/secrets"
)

// A session that has to set up its second factor reaches the page, who it
// is and the set-up, nothing else; and stays so on another member.
func TestSetupSessionReachesOnlyTheSetup(t *testing.T) {
	s := &Server{sessions: map[string]*sessionRecord{}, shared: &shared{sec: secrets.Store{Dir: t.TempDir()}}}
	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }
	mux := http.NewServeMux()
	for _, p := range []string{"/", "/api/me", "/api/me/totp/enroll", "/api/me/totp/confirm", "/api/me/passwd", "/api/settings", "/api/probe"} {
		mux.HandleFunc(p, s.protect(ok))
	}
	login := &identity.Login{Source: identity.SourceLDAP, Username: "dirk"}
	p := identity.Principal{Name: "dirk", Source: identity.SourceLDAP, Permissions: []string{"*:write"}, NeedsMFA: true}
	w := httptest.NewRecorder()
	s.beginSession(w, &sessionRecord{user: "dirk", role: p.LegacyRole(), principal: p, login: login, enroll: true, expiresAt: time.Now().Add(time.Hour)})
	cookies := w.Result().Cookies()
	call := func(method, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader("{}"))
		r.Header.Set("Origin", "http://example.com")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	for _, c := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/", 204}, {"GET", "/api/me", 204}, {"POST", "/api/me/totp/enroll", 204}, {"POST", "/api/me/totp/confirm", 204},
		{"POST", "/api/me/passwd", 403}, {"POST", "/api/settings", 403}, {"POST", "/api/probe", 403},
	} {
		if got := call(c.method, c.path); got.Code != c.want {
			t.Errorf("%s %s: %d, want %d (%s)", c.method, c.path, got.Code, c.want, strings.TrimSpace(got.Body.String()))
		}
	}
	if s.fullSession(httptest.NewRequest("GET", "/api/live", nil)) != nil {
		t.Error("a request without the cookie has a session")
	}
	// Another member reads the session from the store: still set-up only.
	var sid string
	for _, c := range cookies {
		if c.Name == sessionCookieName {
			sid = c.Value
		}
	}
	var d sessionDoc
	if !s.shared.get(signins.Name(sessionEntry, "", signins.Key(sid)), &d) || !d.Enroll {
		t.Fatal("the stored session lost that it may only set up its second factor")
	}
}

// The code step of a sign-in that is not a local password keeps the
// session it will begin, bound to the address, and gives it up when used.
func TestPendingCodeStep(t *testing.T) {
	var l loginSteps
	now := time.Now()
	rec := &sessionRecord{user: "olga"}
	tok := l.startPending(rec, "/next", "192.0.2.10", now)
	if u, ok := l.user(tok, "192.0.2.10", now); !ok || u != "olga" {
		t.Fatalf("user = %q %v", u, ok)
	}
	if got, next := l.pending(tok); got != rec || next != "/next" {
		t.Fatalf("pending = %v %q", got, next)
	}
	l.end(tok)
	if got, _ := l.pending(tok); got != nil {
		t.Fatal("an ended step still holds its session")
	}
	if got, _ := l.pending(l.start("lena", "192.0.2.10", now)); got != nil {
		t.Fatal("a local password's step holds no session")
	}
}

// What the set-up makes is only a secret the session keeps until a code
// confirms it; that code is checked against it.
func TestSetupTOTPKeepsTheSecretWithTheSession(t *testing.T) {
	s := &Server{sessions: map[string]*sessionRecord{}}
	rec := &sessionRecord{user: "dirk", enroll: true}
	w := httptest.NewRecorder()
	s.setupTOTP(w, rec)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "otpauth://totp/") || rec.pendingTOTP == "" {
		t.Fatalf("setup: %d %s", w.Code, w.Body.String())
	}
	code, err := auth.TOTPCode(rec.pendingTOTP, time.Now())
	if err != nil || !auth.ValidateTOTP(rec.pendingTOTP, code, time.Now()) {
		t.Fatalf("the pending secret does not check its own code: %v", err)
	}
}
