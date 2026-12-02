package identity

import (
	"context"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// Who needs a second factor: the switch of the sign-in settings or one of
// their roles, and only for the sources Testudo asks (local users when
// there are no settings); never break-glass.
func TestNeedsMFA(t *testing.T) {
	s, ids := fixture(t)
	ctx := context.Background()
	strict, err := s.Create(ctx, "test", &model.Role{Meta: model.Meta{Name: "strict"}, Permissions: []string{"firewall:read"}, RequireMFA: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []*model.User{
		{Meta: model.Meta{Name: "lena"}, Username: "lena", Source: "local", Roles: []model.Ref[model.Role]{{ID: strict.GetMeta().ID}}},
		{Meta: model.Meta{Name: "lars"}, Username: "lars", Source: "local", Roles: []model.Ref[model.Role]{{ID: ids[RoleOperator]}}},
		{Meta: model.Meta{Name: "dirk"}, Username: "dirk", Source: "ldap", Roles: []model.Ref[model.Role]{{ID: strict.GetMeta().ID}}},
		{Meta: model.Meta{Name: "olga"}, Username: "olga", Source: "oidc", Subject: "sub-olga", Roles: []model.Ref[model.Role]{{ID: strict.GetMeta().ID}}},
	} {
		if _, err := s.Create(ctx, "test", u); err != nil {
			t.Fatal(err)
		}
	}
	needs := func(st *confstore.State, in Login) bool {
		t.Helper()
		p, err := Resolve(st, in)
		if err != nil {
			t.Fatalf("resolve %s: %v", in.Username, err)
		}
		return p.NeedsMFA
	}
	lena := Login{Source: SourceLocal, Username: "lena"}
	lars := Login{Source: SourceLocal, Username: "lars"}
	dirk := Login{Source: SourceLDAP, Username: "dirk"}
	olga := Login{Source: SourceOIDC, Username: "olga", Subject: "sub-olga"}
	carol := Login{Source: SourcePAM, Username: "carol"}
	glass := Login{Source: SourcePAM, Username: "root", Groups: []string{BreakGlassGroup}}

	// No settings: a role that requires it, for local users only.
	st := s.Current()
	for in, want := range map[*Login]bool{&lena: true, &lars: false, &dirk: false, &olga: false, &carol: false, &glass: false} {
		if got := needs(st, *in); got != want {
			t.Errorf("no settings: %s needs = %v, want %v", in.Username, got, want)
		}
	}

	// The switch on, asked at local and ldap: everyone there, OIDC not.
	set, err := s.Create(ctx, "test", &model.SignInSettings{Meta: model.Meta{Name: "sign-in"}, RequireMFA: true, MFASources: []string{"local", "ldap"}})
	if err != nil {
		t.Fatal(err)
	}
	st = s.Current()
	for in, want := range map[*Login]bool{&lena: true, &lars: true, &dirk: true, &olga: false, &carol: false, &glass: false} {
		if got := needs(st, *in); got != want {
			t.Errorf("switch on: %s needs = %v, want %v", in.Username, got, want)
		}
	}

	// The switch off, asked at oidc and host: the role decides there.
	u := *set.(*model.SignInSettings)
	u.RequireMFA, u.MFASources = false, []string{"oidc", "host"}
	if _, err := s.Update(ctx, "test", &u, u.Version); err != nil {
		t.Fatal(err)
	}
	st = s.Current()
	for in, want := range map[*Login]bool{&lena: false, &lars: false, &dirk: false, &olga: true, &carol: false, &glass: false} {
		if got := needs(st, *in); got != want {
			t.Errorf("switch off: %s needs = %v, want %v", in.Username, got, want)
		}
	}

	// There is one sign-in settings object.
	if _, err := s.Create(ctx, "test", &model.SignInSettings{Meta: model.Meta{Name: "another"}}); err == nil {
		t.Error("a second sign-in settings object was accepted")
	}
}
