package lanid

import (
	"context"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// TestBindings (ADR I1): a peer's address is its user's, exactly; a
// RADIUS or portal session holds for the session; the higher confidence
// wins an address and the other claim is a conflict; a peer without a user
// is listed and matches nobody; groups come from the model, the mapping of
// what the session reported, the peer and the groups those are in; a
// disabled user matches nothing.
func TestBindings(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	mk := func(e model.Entity) model.Entity {
		got, err := st.Create(ctx, "test", e)
		if err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
		return got
	}
	all := mk(&model.Group{Meta: model.Meta{Name: "all-staff"}}).(*model.Group)
	fin := mk(&model.Group{Meta: model.Meta{Name: "finance"}, MemberOf: []model.Ref[model.Group]{{ID: all.ID}},
		Mappings: []model.GroupMapping{{Value: "CN=Finance"}}}).(*model.Group)
	laptops := mk(&model.Group{Meta: model.Meta{Name: "laptops"}}).(*model.Group)
	jane := mk(&model.User{Meta: model.Meta{Name: "jane"}, Username: "jane", Source: "oidc", MappedGroups: []model.Ref[model.Group]{{ID: fin.ID}}}).(*model.User)
	mk(&model.User{Meta: model.Meta{Name: "old"}, Username: "old", Source: "local", Disabled: true})
	site := mk(&model.Site{Meta: model.Meta{Name: "hq"}})
	tun := mk(&model.WGTunnel{Meta: model.Meta{Name: "wg0", Scope: model.SiteScope(site.GetMeta().ID)}, Enabled: true, Device: "wg0", Mode: "road_warrior", ListenPort: 51820,
		Addresses: []string{"10.200.0.1/24"}, PublicKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", Zone: model.Ref[model.Zone]{ID: mk(&model.Zone{Meta: model.Meta{Name: "vpn"}, DefaultAction: "drop"}).GetMeta().ID}})
	if tun == nil {
		t.Skip("no tunnel")
	}
	peer := mk(&model.WGPeer{Meta: model.Meta{Name: "LT-0391"}, Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: tun.GetMeta().ID},
		PublicKey: "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=", AllowedIPs: []string{"10.200.0.14/32"},
		User: model.Ref[model.User]{ID: jane.ID}, Groups: []model.Ref[model.Group]{{ID: laptops.ID}}}).(*model.WGPeer)
	mk(&model.WGPeer{Meta: model.Meta{Name: "old-laptop"}, Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: tun.GetMeta().ID},
		PublicKey: "CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC=", AllowedIPs: []string{"10.200.0.61/32"}})
	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	entries := []Entry{
		// RADIUS claims the peer's address for someone else: the peer keeps it.
		{Address: "10.200.0.14", User: "mallory", Source: SourceRADIUS, NAS: "sw1", Updated: now},
		// A RADIUS session with a group the mapping knows.
		{Address: "10.20.0.40", User: "CORP\\bob", Groups: []string{"CN=Finance"}, Source: SourceRADIUS, NAS: "sw1", Updated: now, Expires: now.Add(time.Hour)},
		// A portal guest; a disabled user's session.
		{Address: "10.99.1.23", User: "guest-447", Source: SourcePortal, NAS: "portal-1", Updated: now},
		{Address: "10.20.0.50", User: "old", Source: SourceRADIUS, Updated: now},
	}
	v := Build(st.Current(), entries)
	by := map[string]Binding{}
	for _, b := range v.Bindings {
		by[b.Address] = b
	}
	if b := by["10.200.0.14"]; b.User != "jane" || b.Confidence != ConfidenceExact || b.DeviceID != peer.ID || !has(b.Groups, fin.ID, all.ID, laptops.ID) {
		t.Errorf("peer binding: %+v", b)
	}
	if len(v.Conflicts) != 1 || v.Conflicts[0].Lost.User != "mallory" || v.Conflicts[0].Kept.User != "jane" {
		t.Errorf("conflicts: %+v", v.Conflicts)
	}
	if b := by["10.20.0.40"]; b.Confidence != ConfidenceSession || !has(b.Groups, fin.ID, all.ID) || !b.Until.Equal(now.Add(time.Hour)) || b.UserID != "" {
		t.Errorf("radius binding: %+v", b)
	}
	if len(v.UnboundPeers) != 1 || v.UnboundPeers[0].Name != "old-laptop" {
		t.Errorf("unbound peers: %+v", v.UnboundPeers)
	}
	if _, ok := by["10.200.0.61"]; ok {
		t.Error("a peer without a user is bound")
	}
	// Matching a rule's identities (ADR I3).
	set := func(ids ...string) map[string]bool {
		m := map[string]bool{}
		for _, i := range ids {
			m[i] = true
		}
		return m
	}
	for _, c := range []struct {
		addr                 string
		users, groups, peers map[string]bool
		anyone, want         bool
	}{
		{"10.200.0.14", set(jane.ID), nil, nil, false, true},
		{"10.200.0.14", nil, set(all.ID), nil, false, true},  // through finance, mapped, nested
		{"10.200.0.14", nil, nil, set(peer.ID), false, true}, // the device
		{"10.20.0.40", nil, set(fin.ID), nil, false, true},   // RADIUS group mapping
		{"10.20.0.40", set(jane.ID), nil, nil, false, false}, // somebody else
		{"10.99.1.23", nil, nil, nil, true, true},            // any signed-in user
		{"10.20.0.50", nil, nil, nil, true, false},           // disabled
	} {
		if got := by[c.addr].Matches(c.users, c.groups, c.peers, c.anyone); got != c.want {
			t.Errorf("%s matches %v, want %v (%+v)", c.addr, got, c.want, by[c.addr])
		}
	}
}

func has(l []string, want ...string) bool {
	m := map[string]bool{}
	for _, x := range l {
		m[x] = true
	}
	for _, w := range want {
		if !m[w] {
			return false
		}
	}
	return true
}
