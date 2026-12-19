package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/cluster"
	"github.com/dateo/testudo/internal/oidcauth"
)

// On the leader, a sign-in a member passed on carries the browser's
// address and how it came; one that is not the leader's to check goes
// back to the member (ADR 0051).
func TestASignInAMemberPassedOn(t *testing.T) {
	s := &Server{}
	plain := httptest.NewRequest("POST", "/login", nil)
	plain.RemoteAddr = "192.0.2.7:4000"
	if clientIP(plain) != "192.0.2.7" || requestTLS(plain) {
		t.Fatalf("a request of the leader's own: %s %v", clientIP(plain), requestTLS(plain))
	}
	w := httptest.NewRecorder()
	if s.passBack(w, plain) {
		t.Fatal("the leader passed back its own sign-in")
	}
	fwd := plain.WithContext(context.WithValue(plain.Context(), signInKey, signInVia{member: "fw2", client: "198.51.100.9", tls: true}))
	if clientIP(fwd) != "198.51.100.9" || !requestTLS(fwd) {
		t.Errorf("a passed-on sign-in: %s %v", clientIP(fwd), requestTLS(fwd))
	}
	w = httptest.NewRecorder()
	if !s.passBack(w, fwd) || w.Code != http.StatusMisdirectedRequest || w.Header().Get(cluster.HereHeader) == "" {
		t.Errorf("a host account's sign-in: %d %v", w.Code, w.Header())
	}
}

// A step a member began itself stays with it.
func TestAMembersOwnStepStaysThere(t *testing.T) {
	s := &Server{}
	r := httptest.NewRequest("POST", "/login", nil)
	if s.ownFlow(r) {
		t.Fatal("no step, and yet one")
	}
	tok := s.steps.start("olga", "192.0.2.1", time.Now())
	r.AddCookie(&http.Cookie{Name: loginStepCookie, Value: tok})
	if !s.ownFlow(r) {
		t.Error("the member's own code step went to the leader")
	}
	s.oidc.flows = map[string]oidcauth.Flow{"st": {State: "st"}}
	if !s.ownFlow(httptest.NewRequest("GET", "/auth/oidc/callback?state=st&code=c", nil)) ||
		s.ownFlow(httptest.NewRequest("GET", "/auth/oidc/callback?state=other&code=c", nil)) {
		t.Error("an identity provider's answer to the member's own flow")
	}
}
