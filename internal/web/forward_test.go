package web

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confapi"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/secrets"
	"github.com/dateo/testudo/internal/signins"
)

// A member passes a request on to the leader with who asks; the leader
// works out what they may do from its own model, whatever the member
// claims (ADR Z1).
func TestTheLeaderDecidesWhoAForwardedRequestIs(t *testing.T) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	role, _ := store.Create(ctx, "test", &model.Role{Meta: model.Meta{Name: "fw"}, Permissions: []string{"firewall:write"}})
	u := &model.User{Meta: model.Meta{Name: "carol"}, Username: "carol", Source: "local"}
	u.Roles = []model.Ref[model.Role]{{ID: role.GetMeta().ID}}
	if _, err := store.Create(ctx, "test", u); err != nil {
		t.Fatal(err)
	}
	store.Create(ctx, "test", &model.APIToken{Meta: model.Meta{Name: "ci"}, Owner: "carol", Permissions: []string{"firewall:read"}, Hash: strings.Repeat("a", 64)})
	st := store.Current()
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

	// The member names the session; the leader finds it and gives what the
	// model gives, whatever the member claims (ADR 0051).
	sid := newSessionID()
	carol := &sessionRecord{user: "carol", login: &identity.Login{Source: identity.SourceLocal, Username: "carol"}, expiresAt: time.Now().Add(time.Hour)}
	if err := s.newSession(sid, carol); err != nil {
		t.Fatal(err)
	}
	fw := forwarded{Identity: confapi.Identity{Name: "carol", Permissions: []string{"*:write"}}, Session: signins.Key(sid)}
	p, err := verify(fw, "fw2")
	if err != nil || slices.Contains(p.Permissions, "*:write") || !slices.Contains(p.Permissions, "firewall:write") {
		t.Errorf("a session: %+v %v", p, err)
	}
	// A session the leader does not have, or a login stated without one.
	if _, err := verify(forwarded{Identity: confapi.Identity{Name: "carol"}, Session: signins.Key(newSessionID())}, "fw2"); err == nil {
		t.Error("an unknown session was accepted")
	}
	if _, err := verify(forwarded{Identity: confapi.Identity{Name: "carol", Permissions: []string{"*:write"}}}, "fw2"); err == nil {
		t.Error("a stated login without a session was accepted")
	}
	// A session of the forwarding member reaches that member's node only;
	// another member cannot use it.
	no := false
	fw2 := in(member(s.shared.sec.(secrets.Store).Dir), "fw2", &no)
	fw2.clusterState = s.clusterState
	sid2 := newSessionID()
	if err := fw2.newSession(sid2, &sessionRecord{user: "carol", login: carol.login, expiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if p, err := verify(forwarded{Identity: confapi.Identity{Name: "carol"}, Session: signins.Key(sid2)}, "fw2"); err != nil ||
		!slices.Equal(p.Permissions, []string{"firewall:write@node:fw2"}) {
		t.Errorf("fw2's own session: %+v %v", p, err)
	}
	if _, err := verify(forwarded{Identity: confapi.Identity{Name: "carol"}, Session: signins.Key(sid2)}, "fw3"); err == nil {
		t.Error("fw3 used fw2's session")
	}
	tok := forwarded{Identity: confapi.Identity{Name: "carol/ci", Permissions: []string{"*:write"}, Token: true}, TokenOwner: "carol", TokenName: "ci"}
	if p, err := verify(tok, "fw2"); err != nil || len(p.Permissions) != 1 || p.Permissions[0] != "firewall:read" {
		t.Errorf("a token: %+v %v", p, err)
	}
	tok.TokenName = "gone"
	if _, err := verify(tok, "fw2"); err == nil {
		t.Error("a token the leader does not know was accepted")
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
