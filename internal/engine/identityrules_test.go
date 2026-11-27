package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/model"
)

// TestIdentityRuleFollowsBindings (ADR I3, I4 in docs/development/design-system/identity): a
// rule for a group holds a member's peer address; it lets go when the
// peer is removed or the user leaves the group (at the next sign-in's
// mapping); a peer without a user never matches; Any signed-in user holds
// every bound address.
func TestIdentityRuleFollowsBindings(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	e.conf.feed = &aliasfeed.Feed{}
	st := e.conf.store
	ctx := context.Background()
	mk := func(x model.Entity) model.Entity {
		got, err := st.Create(ctx, "test", x)
		if err != nil {
			t.Fatalf("%s: %v", x.GetMeta().Name, err)
		}
		return got
	}
	update := func(x model.Entity) {
		raw, _ := json.Marshal(x)
		if _, err := st.Commit(ctx, "test", "update", []confstore.Op{{Type: confstore.OpUpdate, Kind: x.Kind(), ID: x.GetMeta().ID, Object: raw, IfMatch: x.GetMeta().Version}}); err != nil {
			t.Fatal(err)
		}
	}
	fin := mk(&model.Group{Meta: model.Meta{Name: "finance"}, Mappings: []model.GroupMapping{{Value: "Finance"}}}).(*model.Group)
	jane := mk(&model.User{Meta: model.Meta{Name: "jane"}, Username: "jane", Source: "oidc", Remote: true, MappedGroups: []model.Ref[model.Group]{{ID: fin.ID}}}).(*model.User)
	site := mk(&model.Site{Meta: model.Meta{Name: "hq"}})
	zone := mk(&model.Zone{Meta: model.Meta{Name: "vpn"}, DefaultAction: "drop"})
	tun := mk(&model.WGTunnel{Meta: model.Meta{Name: "wg0", Scope: model.SiteScope(site.GetMeta().ID)}, Enabled: true, Device: "wg0", Mode: "road_warrior", ListenPort: 51820,
		Addresses: []string{"10.200.0.1/24"}, PublicKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", Zone: model.Ref[model.Zone]{ID: zone.GetMeta().ID}})
	peer := mk(&model.WGPeer{Meta: model.Meta{Name: "LT-0391"}, Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: tun.GetMeta().ID},
		PublicKey: "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=", AllowedIPs: []string{"10.200.0.14/32"}, User: model.Ref[model.User]{ID: jane.ID}}).(*model.WGPeer)
	mk(&model.WGPeer{Meta: model.Meta{Name: "old-laptop"}, Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: tun.GetMeta().ID},
		PublicKey: "CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC=", AllowedIPs: []string{"10.200.0.61/32"}})
	group := mk(&model.FilterRule{Meta: model.Meta{Name: "finance-systems"}, Enabled: true, Action: "accept", Protocol: "tcp",
		FromIdentities: []model.ObjRef{{ID: fin.ID}}, Services: model.LiteralMatches("443")}).(*model.FilterRule)
	mk(&model.FilterRule{Meta: model.Meta{Name: "anyone"}, Enabled: true, Action: "accept", Protocol: "tcp",
		FromIdentities: []model.ObjRef{{ID: model.AnySignedIn}}, Services: model.LiteralMatches("80")})
	key := func(r *model.FilterRule) string {
		for k, sel := range fwrender.IdentitySelections(st.Current(), "", "") {
			if len(sel.Groups) == 1 && sel.Groups[0] == fin.ID && r != nil {
				return k
			}
		}
		return ""
	}
	elems := func() map[string][]string { return e.runtimeElements(st.Current()) }
	gk := key(group)
	if got := strings.Join(elems()[gk], ","); got != "10.200.0.14" {
		t.Fatalf("the group's set: %q (key %q)", got, gk)
	}
	if got := strings.Join(elems()["id:"+model.AnySignedIn], ","); got != "10.200.0.14" {
		t.Errorf("any signed-in user: %q (a peer without a user is in no set)", got)
	}
	// Jane leaves Finance at the provider: the next sign-in maps nothing.
	cur, _ := st.Current().Get(model.KindUser, jane.ID)
	left := *cur.(*model.User)
	left.MappedGroups = nil
	update(&left)
	if got := elems()[gk]; len(got) != 0 {
		t.Errorf("after leaving the group: %v", got)
	}
	// Back in Finance, then the peer is removed.
	cur, _ = st.Current().Get(model.KindUser, jane.ID)
	back := *cur.(*model.User)
	back.MappedGroups = []model.Ref[model.Group]{{ID: fin.ID}}
	update(&back)
	if got := elems()[gk]; len(got) != 1 {
		t.Fatalf("back in the group: %v", got)
	}
	p, _ := st.Current().Get(model.KindWGPeer, peer.ID)
	if _, err := st.Commit(ctx, "test", "remove", []confstore.Op{{Type: confstore.OpDelete, Kind: model.KindWGPeer, ID: peer.ID, IfMatch: p.GetMeta().Version}}); err != nil {
		t.Fatal(err)
	}
	if got := elems()[gk]; len(got) != 0 {
		t.Errorf("after the peer was removed: %v", got)
	}
}
