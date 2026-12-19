package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confapi"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/oidcauth"
	"github.com/dateo/testudo/internal/secrets"
	"github.com/dateo/testudo/internal/signins"
)

// ciToken is the API token carol/ci of carolModel.
const ciToken = confapi.TokenPrefix + "0123456789abcdef0123456789abcdef"

// carolModel is a model with the local user carol (firewall:write) and
// her API token ci (firewall:read).
func carolModel(t *testing.T) *confstore.State {
	t.Helper()
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	ctx := context.Background()
	role, _ := store.Create(ctx, "test", &model.Role{Meta: model.Meta{Name: "fw"}, Permissions: []string{"firewall:write"}})
	u := &model.User{Meta: model.Meta{Name: "carol"}, Username: "carol", Source: "local"}
	u.Roles = []model.Ref[model.Role]{{ID: role.GetMeta().ID}}
	if _, err := store.Create(ctx, "test", u); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, "test", &model.APIToken{Meta: model.Meta{Name: "ci"}, Owner: "carol", Permissions: []string{"firewall:read"}, Hash: confapi.HashToken(ciToken)}); err != nil {
		t.Fatal(err)
	}
	return store.Current()
}

var carolLogin = &identity.Login{Source: identity.SourceLocal, Username: "carol"}

// A member passes a request on to the leader with the request's own
// credential; the leader works out who it is and what they may do from
// its own store and model, whatever the member claims (ADR Z1, ADR 0051).
func TestTheLeaderDecidesWhoAForwardedRequestIs(t *testing.T) {
	st := carolModel(t)
	yes := true
	s := in(member(t.TempDir()), "fw0", &yes)
	s.clusterState = func() *confstore.State { return st }
	verify := func(fw forwarded, via string) (identity.Principal, error) {
		rec, err := s.verifyForwarded(st, fw, via)
		if err != nil {
			return identity.Principal{}, err
		}
		return rec.principal, nil
	}

	// The session's token: the leader finds the session and gives what
	// the model gives, whatever the member claims.
	sid := newSessionID()
	carol := &sessionRecord{user: "carol", login: carolLogin, expiresAt: time.Now().Add(time.Hour)}
	if err := s.newSession(sid, carol); err != nil {
		t.Fatal(err)
	}
	claim := confapi.Identity{Name: "carol", Permissions: []string{"*:write"}}
	p, err := verify(forwarded{Identity: claim, Token: sid}, "fw2")
	if err != nil || slices.Contains(p.Permissions, "*:write") || !slices.Contains(p.Permissions, "firewall:write") {
		t.Errorf("a session: %+v %v", p, err)
	}
	// What every member can list proves nothing: the entry's name or key.
	for _, name := range []string{carol.key, signins.Name(sessionEntry, "", carol.key), newSessionID()} {
		if _, err := verify(forwarded{Identity: claim, Token: name}, "fw2"); err == nil {
			t.Errorf("the leader took %q for a session", name)
		}
	}
	// A login stated without a credential, as the builds before stated it.
	if _, err := verify(forwarded{Identity: claim, Login: carolLogin}, "fw2"); err == nil {
		t.Error("a stated login was accepted")
	}

	// A session of the forwarding member reaches that member's node only;
	// another member cannot use it.
	no := false
	fw2 := in(member(s.shared.sec.(secrets.Store).Dir), "fw2", &no)
	fw2.clusterState = s.clusterState
	sid2 := newSessionID()
	if err := fw2.newSession(sid2, &sessionRecord{user: "carol", login: carolLogin, expiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if p, err := verify(forwarded{Identity: claim, Token: sid2}, "fw2"); err != nil ||
		!slices.Equal(p.Permissions, []string{"firewall:write@node:fw2"}) {
		t.Errorf("fw2's own session: %+v %v", p, err)
	}
	if _, err := verify(forwarded{Identity: claim, Token: sid2}, "fw3"); err == nil {
		t.Error("fw3 used fw2's session")
	}

	// An API token is checked itself, against its hash: its owner and
	// name, which the model shows every member, are not enough.
	tok := forwarded{Identity: confapi.Identity{Name: "carol/ci", Permissions: []string{"*:write"}, Token: true}, TokenOwner: "carol", TokenName: "ci", Token: ciToken}
	if p, err := verify(tok, "fw2"); err != nil || p.Name != "carol/ci" || !slices.Equal(p.Permissions, []string{"firewall:read"}) {
		t.Errorf("a token: %+v %v", p, err)
	}
	for _, bad := range []string{"", confapi.TokenPrefix + strings.Repeat("0", 32), sid} {
		tok.Token = bad
		if _, err := verify(tok, "fw2"); err == nil {
			t.Errorf("the token carol/ci by %q", bad)
		}
	}

	// The member's engine as the system actor (a grant an approval makes on
	// a member that is not the leader): write on the areas of the kinds it
	// writes, whatever it claims, and only their endpoints
	// (GHSA-cmf6-w93v-4r68).
	for _, claim := range [][]string{{"access:write"}, {"*:write", "firewall:write"}, nil} {
		sys := forwarded{Identity: confapi.Identity{Name: "system", Permissions: claim}, System: true}
		p, err = verify(sys, "fw2")
		if err != nil || p.Name != "system" || !slices.Equal(p.Permissions, []string{"access:write", "nac:write", "system:write"}) {
			t.Errorf("the system actor claiming %v: %+v %v", claim, p, err)
		}
	}
	if _, err := verify(forwarded{Identity: confapi.Identity{Name: "carol", Permissions: []string{"access:write"}}, System: true}, "fw2"); err == nil {
		t.Error("a person passed as the system actor")
	}
	for path, ok := range map[string]bool{"/api/v1/access-grants": true, "/api/v1/access-grants/g1": true, "/api/v1/users/u1": true,
		"/api/v1/nac-endpoints": true, "/api/v1/device-certificates/d1": true, "/api/v1/apply/confirm": true,
		"/api/v1/roles": false, "/api/v1/api-tokens": false, "/api/v1/users/u1/password": false, "/api/v1/cluster/token": false,
		"/api/v1/filter-rules": false, "/cluster/v1/forward/api/v1/users": false} {
		if systemPath(path) != ok {
			t.Errorf("systemPath(%s) = %v", path, !ok)
		}
	}

	// A member's break-glass login reaches its own node only, and names it.
	bg := forwarded{Identity: confapi.Identity{Name: "admin", Permissions: []string{"*:write", "firewall:read@site:s1"}, BreakGlass: true}}
	p, err = verify(bg, "fw2")
	if err != nil || !p.BreakGlass || !slices.Equal(p.Permissions, []string{"*:write@node:fw2", "firewall:read@node:fw2"}) {
		t.Errorf("break-glass: %+v %v", p, err)
	}
	if _, err := verify(bg, ""); err == nil {
		t.Error("a break-glass login without its member was accepted")
	}
}

// A member that knows a session only by the name it is stored by (every
// member can list them) gets nothing from the leader for it: no request
// passed on, no ticket, no renewal, no phone pairing, no second factor.
func TestAnEntryNameGetsNothingFromTheLeader(t *testing.T) {
	st := carolModel(t)
	yes := true
	s := in(member(t.TempDir()), "fw0", &yes)
	s.clusterState = func() *confstore.State { return st }
	sid := newSessionID()
	carol := &sessionRecord{user: "carol", login: carolLogin, expiresAt: time.Now().Add(time.Hour),
		oidc: &oidcSession{tokens: oidcauth.Tokens{Expiry: time.Now().Add(time.Hour)}}}
	if err := s.newSession(sid, carol); err != nil {
		t.Fatal(err)
	}
	served := ""
	s.mux = http.NewServeMux()
	for pattern := range leaderRoutes {
		s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			served = r.URL.Path
			writeOK(w)
		})
	}
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { served = "api " + r.URL.Path })
	pass := func(method, path, token string) int {
		served = ""
		id, _ := json.Marshal(forwarded{Identity: confapi.Identity{Name: "carol", Permissions: []string{"*:write"}}, Token: token})
		r := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		r.Header.Set("X-Testudo-Via", "fw2")
		w := httptest.NewRecorder()
		s.serveMember(w, r, string(id), api)
		return w.Code
	}
	name := signins.Name(sessionEntry, "", carol.key)
	for _, route := range [][2]string{{"POST", "/api/v1/me/devices/pair"}, {"POST", "/api/me/totp/enroll"},
		{"POST", "/api/me/totp/confirm"}, {"POST", "/api/me/passwd"}, {"POST", "/api/v1/filter-rules"}} {
		for _, guess := range []string{carol.key, name} {
			if code := pass(route[0], route[1], guess); code != http.StatusForbidden || served != "" {
				t.Errorf("%s %s by the entry name %q: %d, served %q", route[0], route[1], guess, code, served)
			}
		}
		if code := pass(route[0], route[1], sid); code >= 300 || served == "" {
			t.Errorf("%s %s by the session's token: %d, served %q", route[0], route[1], code, served)
		}
	}

	ask := func(op string, body any) error {
		b, _ := json.Marshal(body)
		_, err := s.answerMember("fw2", op, b)
		return err
	}
	for _, guess := range []string{carol.key, name} {
		if err := ask(opOIDCRefresh, guess); err == nil {
			t.Errorf("a renewal by %q", guess)
		}
		if err := ask(opTicket, ticketAsk{Session: guess, Ticket: signins.Key(newSessionID()), Host: "app.example.com"}); err == nil || strings.Contains(err.Error(), "unknown service") {
			t.Errorf("a ticket by %q: %v", guess, err)
		}
	}
	if err := ask(opOIDCRefresh, sid); err != nil {
		t.Errorf("a renewal by the token: %v", err)
	}
	// By the token the session is found; this model publishes no service.
	if err := ask(opTicket, ticketAsk{Session: sid, Ticket: signins.Key(newSessionID()), Host: "app.example.com"}); err == nil || !strings.Contains(err.Error(), "unknown service") {
		t.Errorf("a ticket by the token: %v", err)
	}
}

// A member passes on the credential of the request itself: the session's
// cookie, or the bearer token.
func TestAMemberPassesOnTheRequestsCredential(t *testing.T) {
	no := false
	s := in(member(t.TempDir()), "fw2", &no)
	r := httptest.NewRequest("POST", "/api/v1/filter-rules", nil)
	r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "cookie-token"})
	rec := &sessionRecord{user: "carol", key: signins.Key("cookie-token"), login: carolLogin}
	if fw := s.forwardedIdentity(r, rec); fw.Token != "cookie-token" || fw.Login != nil {
		t.Errorf("a session: %+v", fw)
	}
	r.Header.Set("Authorization", "Bearer "+ciToken)
	tok := &sessionRecord{user: "carol/ci", principal: identity.Principal{Name: "carol/ci", Source: identity.SourceToken}}
	if fw := s.forwardedIdentity(r, tok); fw.Token != ciToken || fw.TokenOwner != "carol" || fw.TokenName != "ci" {
		t.Errorf("a token: %+v", fw)
	}
	// Without a credential of its own (the control socket): none.
	bare := httptest.NewRequest("POST", "/api/v1/filter-rules", nil)
	if fw := s.forwardedIdentity(bare, &sessionRecord{user: "admin"}); fw.Token != "" {
		t.Errorf("break-glass: %+v", fw)
	}
}
