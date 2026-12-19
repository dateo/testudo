package web

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/confapi"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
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
	s := &Server{}

	// The member claims everything; the leader gives what the model gives.
	fw := forwarded{Identity: confapi.Identity{Name: "carol", Permissions: []string{"*:write"}},
		Login: &identity.Login{Source: identity.SourceLocal, Username: "carol"}}
	p, err := s.verifyForwarded(st, fw, "fw2")
	if err != nil || slices.Contains(p.Permissions, "*:write") || !slices.Contains(p.Permissions, "firewall:write") {
		t.Errorf("a login: %+v %v", p, err)
	}
	tok := forwarded{Identity: confapi.Identity{Name: "carol/ci", Permissions: []string{"*:write"}, Token: true}, TokenOwner: "carol", TokenName: "ci"}
	if p, err := s.verifyForwarded(st, tok, "fw2"); err != nil || len(p.Permissions) != 1 || p.Permissions[0] != "firewall:read" {
		t.Errorf("a token: %+v %v", p, err)
	}
	tok.TokenName = "gone"
	if _, err := s.verifyForwarded(st, tok, "fw2"); err == nil {
		t.Error("a token the leader does not know was accepted")
	}
	if _, err := s.verifyForwarded(st, forwarded{Identity: confapi.Identity{Name: "mallory", Permissions: []string{"*:write"}}}, "fw2"); err == nil {
		t.Error("a bare claim was accepted")
	}

	// The member's engine as the system actor (a grant an approval makes on
	// a member that is not the leader): write on the areas of the kinds it
	// writes, whatever it claims, and only their endpoints
	// (GHSA-cmf6-w93v-4r68).
	for _, claim := range [][]string{{"access:write"}, {"*:write", "firewall:write"}, nil} {
		sys := forwarded{Identity: confapi.Identity{Name: "system", Permissions: claim}, System: true}
		p, err = s.verifyForwarded(st, sys, "fw2")
		if err != nil || p.Name != "system" || !slices.Equal(p.Permissions, []string{"access:write", "nac:write", "system:write"}) {
			t.Errorf("the system actor claiming %v: %+v %v", claim, p, err)
		}
	}
	if _, err := s.verifyForwarded(st, forwarded{Identity: confapi.Identity{Name: "carol", Permissions: []string{"access:write"}}, System: true}, "fw2"); err == nil {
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
	p, err = s.verifyForwarded(st, bg, "fw2")
	if err != nil || !p.BreakGlass || !slices.Equal(p.Permissions, []string{"*:write@node:fw2", "firewall:read@node:fw2"}) {
		t.Errorf("break-glass: %+v %v", p, err)
	}
	if _, err := s.verifyForwarded(st, bg, ""); err == nil {
		t.Error("a break-glass login without its member was accepted")
	}
}
