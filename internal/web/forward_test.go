package web

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confapi"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/identity"
	"github.com/noahzmr/testudo/internal/model"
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
	// a member that is not the leader): write on grants and users only.
	sys := forwarded{Identity: confapi.Identity{Name: "system", Permissions: []string{"access:write", "*:write", "firewall:write"}}, System: true}
	p, err = s.verifyForwarded(st, sys, "fw2")
	if err != nil || len(p.Permissions) != 1 || p.Permissions[0] != "access:write" || p.Name != "system" {
		t.Errorf("the system actor: %+v %v", p, err)
	}
	if _, err := s.verifyForwarded(st, forwarded{Identity: confapi.Identity{Name: "system", Permissions: []string{"*:write"}}, System: true}, "fw2"); err == nil {
		t.Error("the system actor got rights beyond grants and users")
	}
	if _, err := s.verifyForwarded(st, forwarded{Identity: confapi.Identity{Name: "carol", Permissions: []string{"access:write"}}, System: true}, "fw2"); err == nil {
		t.Error("a person passed as the system actor")
	}
}
