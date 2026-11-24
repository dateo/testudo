package identity

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// TestNestedGroups (ADR I2): a member of a group is a member of the groups
// it is in, however deep; a loop is refused when it is saved; mapped and
// model groups count alike.
func TestNestedGroups(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	mk := func(name string, parents ...*model.Group) *model.Group {
		g := &model.Group{Meta: model.Meta{Name: name}}
		for _, p := range parents {
			g.MemberOf = append(g.MemberOf, model.Ref[model.Group]{ID: p.ID})
		}
		got, err := st.Create(ctx, "test", g)
		if err != nil {
			t.Fatal(err)
		}
		return got.(*model.Group)
	}
	all := mk("all-staff")
	fin := mk("finance", all)
	mgr := mk("finance-managers", fin)
	u := &model.User{Meta: model.Meta{Name: "a"}, Username: "a", Source: "oidc", MappedGroups: []model.Ref[model.Group]{{ID: mgr.ID}}}
	got := UserGroups(st.Current(), u)
	if strings.Join(got, ",") != strings.Join(sorted(all.ID, fin.ID, mgr.ID), ",") {
		t.Errorf("flattened: %v", got)
	}
	// all-staff in finance-managers would close a loop: refused.
	loop := *all
	loop.MemberOf = []model.Ref[model.Group]{{ID: mgr.ID}}
	raw, _ := json.Marshal(&loop)
	if _, err := st.Commit(ctx, "test", "loop", []confstore.Op{{Type: confstore.OpUpdate, Kind: model.KindGroup, ID: all.ID, Object: raw, IfMatch: all.Version}}); err == nil || !strings.Contains(err.Error(), "lead back") {
		t.Errorf("a loop was saved: %v", err)
	}
	// A group of schema 4 reads its claim as a mapping from any provider.
	var old model.Group
	if err := json.Unmarshal([]byte(`{"name":"ops","claim":"CN=Ops"}`), &old); err != nil || !old.Maps("ldap", "cn=ops") || !old.Maps("oidc", "CN=Ops") {
		t.Errorf("legacy claim: %+v %v", old, err)
	}
}

func sorted(s ...string) []string {
	out := append([]string(nil), s...)
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}
