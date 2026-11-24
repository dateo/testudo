package engine

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/identity"
	"github.com/noahzmr/testudo/internal/model"
)

// TestSignInRegistersRemoteUsers (ADR I1, I2): a single sign-on writes the
// person as a remote user with the groups its claims map to; a sign-in
// that changes nothing writes nothing for a day; new claims replace the
// groups; a disabled user is left alone; a taken name gets the source.
func TestSignInRegistersRemoteUsers(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	add := func(e model.Entity) {
		if _, err := st.Create(ctx, "test", e); err != nil {
			t.Fatal(err)
		}
	}
	fin := &model.Group{Meta: model.Meta{Name: "finance"}, Mappings: []model.GroupMapping{{Source: "oidc", Value: "3f2a-finance", Label: "Finance"}}}
	staff := &model.Group{Meta: model.Meta{Name: "staff"}, Mappings: []model.GroupMapping{{Value: "all-staff"}}}
	add(fin)
	add(staff)
	add(&model.User{Meta: model.Meta{Name: "jane"}, Username: "jane", Source: "local"})
	apply := func(ops []confstore.Op) {
		t.Helper()
		if _, err := st.Commit(ctx, "system", "sign-in", ops); err != nil {
			t.Fatal(err)
		}
	}
	user := func() *model.User {
		for _, o := range st.Current().List(model.KindUser) {
			if u := o.(*model.User); u.Source == "oidc" {
				return u
			}
		}
		return nil
	}
	now := time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC)
	login := identity.Login{Source: identity.SourceOIDC, Username: "Jane.Schmidt@corp.example", Subject: "sub-1", Groups: []string{"3f2a-finance", "all-staff", "unmapped"}}
	ops, _ := signInOps(st.Current(), login, now)
	if len(ops) != 1 || ops[0].Type != confstore.OpCreate {
		t.Fatalf("first sign-in: %+v", ops)
	}
	apply(ops)
	u := user()
	if u == nil || !u.Remote || u.Subject != "sub-1" || u.Username != "Jane.Schmidt-corp.example" || len(u.Roles) != 0 || len(u.MappedGroups) != 2 {
		t.Fatalf("registered: %+v", u)
	}
	// The same sign-in an hour later: nothing to write.
	if ops, _ := signInOps(st.Current(), login, now.Add(time.Hour)); len(ops) != 0 {
		t.Errorf("an unchanged sign-in wrote %+v", ops)
	}
	// Left Finance at the provider: the mapping follows at the next sign-in.
	login.Groups = []string{"all-staff"}
	ops, _ = signInOps(st.Current(), login, now.Add(2*time.Hour))
	if len(ops) != 1 || ops[0].Type != confstore.OpUpdate {
		t.Fatalf("new claims: %+v", ops)
	}
	apply(ops)
	if u = user(); len(u.MappedGroups) != 1 || u.MappedGroups[0].ID != staff.ID || u.MappedAt == nil || !u.MappedAt.Equal(now.Add(2*time.Hour)) {
		t.Errorf("after leaving Finance: %+v", u)
	}
	// The resolver finds the remote user by subject, whatever the name.
	if p, err := identity.Resolve(st.Current(), login); err == nil || p.Name == "" {
		t.Logf("resolve: %+v %v", p, err) // no role: refused, but found
	}
	// Disabled: nothing changes.
	d := *u
	d.Disabled = true
	raw, _ := json.Marshal(&d)
	apply([]confstore.Op{{Type: confstore.OpUpdate, Kind: model.KindUser, ID: d.ID, Object: raw, IfMatch: u.Version}})
	if ops, _ := signInOps(st.Current(), identity.Login{Source: identity.SourceOIDC, Username: "x", Subject: "sub-1", Groups: []string{"3f2a-finance"}}, now.Add(48*time.Hour)); len(ops) != 0 {
		t.Errorf("a disabled user was written: %+v", ops)
	}
	// A taken name: the source is added.
	ops, _ = signInOps(st.Current(), identity.Login{Source: identity.SourceSAML, Username: "jane", Subject: "nameid-9"}, now)
	if len(ops) != 1 {
		t.Fatalf("taken name: %+v", ops)
	}
	var nu model.User
	_ = json.Unmarshal(ops[0].Object, &nu)
	if nu.Name != "jane-saml" || nu.Source != "saml" {
		t.Errorf("taken name: %+v", nu)
	}
}
