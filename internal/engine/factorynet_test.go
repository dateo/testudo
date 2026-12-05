package engine

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/svcrender"
)

func factory(t *testing.T) *config.FactoryNetwork {
	t.Helper()
	f, err := config.ParseFactoryNetwork("wan=port1,lan=port2,lan-address=192.168.1.1/24")
	if err != nil {
		t.Fatal(err)
	}
	f.Node = "testudo"
	return f
}

func seedFactory(t *testing.T, store *confstore.Store, f *config.FactoryNetwork) int {
	t.Helper()
	fresh, _ := store.OnlyBy("system")
	ops, err := defaultOps(store.Current(), "none", "r1", fresh, f)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) == 0 {
		return 0
	}
	// The commit validates every object and its references.
	if _, err := store.Commit(context.Background(), "system", "system defaults", ops); err != nil {
		t.Fatal(err)
	}
	return len(ops)
}

func factoryEntry(l *model.DataDefaults) *model.DefaultOffer {
	for i := range l.Offered {
		if l.Offered[i].Name == factoryNetworkKey {
			return &l.Offered[i]
		}
	}
	return nil
}

// The first start of a fresh model makes the factory network, made with
// the ledger; it renders into the firewall; the next start makes nothing.
func TestFactoryNetworkFirstStart(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	seedFactory(t, e.conf.store, factory(t))
	st := e.conf.store.Current()
	l := ledger(st)
	if fe := factoryEntry(l); fe == nil || !fe.Made {
		t.Fatalf("ledger: %+v", l.Offered)
	}
	node := st.List(model.KindClusterNode)[0].(*model.ClusterNode)
	if node.Hostname != "testudo" || node.Address != "192.168.1.1" || node.Site.IsZero() {
		t.Fatalf("node: %+v", node)
	}
	want := map[model.Kind]int{model.KindSite: 1, model.KindClusterNode: 1, model.KindZone: 2, model.KindInterface: 2, model.KindFilterRule: 1, model.KindNATRule: 1,
		model.KindDHCPScope: 1, model.KindDNSResolver: 1, model.KindFirewallPolicy: 1}
	for k, n := range want {
		objs := st.List(k)
		if len(objs) != n {
			t.Fatalf("%s: %d objects, want %d", k, len(objs), n)
		}
		for _, o := range objs {
			m := o.GetMeta()
			if m.MadeWith == nil || m.MadeWith.ID != l.ID || m.Labels["default"] != factoryNetworkKey {
				t.Fatalf("%s %s: %+v", k, m.Name, m)
			}
			// The node's own objects are scoped to it, the rest global.
			onNode := k == model.KindInterface || k == model.KindDHCPScope || k == model.KindDNSResolver
			if want := model.NodeScope(node.ID); onNode && m.Scope != want || !onNode && m.Scope != model.ScopeGlobal {
				t.Fatalf("%s %s: scope %s", k, m.Name, m.Scope)
			}
		}
	}
	for _, o := range st.List(model.KindInterface) {
		i := o.(*model.Interface)
		switch i.Device {
		case "port1":
			if !i.DHCP || len(i.Addresses) != 0 {
				t.Fatalf("wan: %+v", i)
			}
		case "port2":
			if i.DHCP || len(i.Addresses) != 1 || i.Addresses[0] != "192.168.1.1/24" {
				t.Fatalf("lan: %+v", i)
			}
		default:
			t.Fatalf("device %s", i.Device)
		}
	}
	d := st.List(model.KindDHCPScope)[0].(*model.DHCPScope)
	if d.Subnet != "192.168.1.0/24" || d.Pools[0] != "192.168.1.100-192.168.1.199" || d.Router != "192.168.1.1" {
		t.Fatalf("dhcp: %+v", d)
	}
	lanZone := ""
	for _, o := range st.List(model.KindZone) {
		if o.GetMeta().Name == "lan" {
			lanZone = o.GetMeta().ID
		}
	}
	if p := st.List(model.KindFirewallPolicy)[0].(*model.FirewallPolicy); !p.DefaultDeny || !p.AllowEstablished ||
		len(p.ManagementZones) != 1 || p.ManagementZones[0].ID != lanZone {
		t.Fatalf("policy: %+v", p)
	}
	rs, err := fwrender.Render(st, fwrender.Options{})
	if err != nil {
		t.Fatal(err)
	}
	// Default-deny, the LAN out through the uplink, and the masquerade
	// (the zones' sets hold the devices once rendered for the node).
	rule := st.List(model.KindFilterRule)[0].GetMeta().ID
	nat := st.List(model.KindNATRule)[0].GetMeta().ID
	for _, s := range []string{"hook forward priority filter; policy drop;", "counter accept comment \"" + rule + "\"",
		"counter masquerade comment \"" + nat + "\""} {
		if !strings.Contains(string(rs), s) {
			t.Errorf("the ruleset has no %s:\n%s", s, rs)
		}
	}
	// Rendered as this node, the zones hold its ports.
	rs, err = fwrender.Render(st, fwrender.Options{SiteID: node.Site.ID, NodeID: node.ID, ProtectedTCPPorts: []int{22, 8443}})
	if err != nil {
		t.Fatal(err)
	}
	// SSH and the console from the LAN's set only.
	for _, s := range []string{`"port1"`, `"port2"`, `tcp dport { 22, 8443 } counter accept comment "defaults:management"`} {
		if !strings.Contains(string(rs), s) {
			t.Errorf("rendered for the node, the ruleset has no %s:\n%s", s, rs)
		}
	}
	for _, l := range strings.Split(string(rs), "\n") {
		if strings.Contains(l, "defaults:management") && !strings.Contains(l, "iifname @z_lan_") {
			t.Errorf("management open beyond the LAN: %s", l)
		}
	}
	// And the node serves DHCP and DNS on the LAN port.
	sv, err := svcrender.Render(st, svcrender.Options{SiteID: node.Site.ID, NodeID: node.ID, Dir: t.TempDir(), RunDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(sv.Daemons, "kea-dhcp4") || !slices.Contains(sv.Daemons, "unbound") {
		t.Fatalf("daemons: %v", sv.Daemons)
	}
	if n := seedFactory(t, e.conf.store, factory(t)); n != 0 {
		t.Fatalf("the second start did %d ops", n)
	}
}

// A deleted factory object stays deleted: the ledger has the network.
func TestFactoryNetworkDeletedStaysDeleted(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	seedFactory(t, e.conf.store, factory(t))
	r := e.conf.store.Current().List(model.KindNATRule)[0]
	if _, err := e.conf.store.Commit(context.Background(), "admin", "no nat",
		[]confstore.Op{{Type: confstore.OpDelete, Kind: model.KindNATRule, ID: r.GetMeta().ID, IfMatch: r.GetMeta().Version}}); err != nil {
		t.Fatal(err)
	}
	if n := seedFactory(t, e.conf.store, factory(t)); n != 0 || len(e.conf.store.Current().List(model.KindNATRule)) != 0 {
		t.Fatalf("the masquerade came back (%d ops)", n)
	}
}

// Never on a model someone has used: an installation in use, or one that
// has a network of its own, gets no factory network, and the ledger says
// so. The option on an ordinary installation (nil) changes nothing.
func TestFactoryNetworkNotOnAModelInUse(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	z := &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f1", Name: "inside"}, DefaultAction: "accept"}
	if _, err := e.conf.store.Create(context.Background(), "admin", z); err != nil {
		t.Fatal(err)
	}
	seedFactory(t, e.conf.store, factory(t))
	st := e.conf.store.Current()
	if fe := factoryEntry(ledger(st)); fe == nil || fe.Made {
		t.Fatalf("ledger: %+v", ledger(st).Offered)
	}
	if len(st.List(model.KindZone)) != 1 || len(st.List(model.KindInterface)) != 0 {
		t.Fatal("the factory network was made on a model in use")
	}

	// A fresh model whose system-made objects already hold a network.
	e2 := credEngine(t)
	defer e2.conf.store.Close()
	if _, err := e2.conf.store.Create(context.Background(), "system", z); err != nil {
		t.Fatal(err)
	}
	seedFactory(t, e2.conf.store, factory(t))
	if fe := factoryEntry(ledger(e2.conf.store.Current())); fe == nil || fe.Made || len(e2.conf.store.Current().List(model.KindInterface)) != 0 {
		t.Fatal("made over an existing network")
	}

	e3 := credEngine(t)
	defer e3.conf.store.Close()
	seedFactory(t, e3.conf.store, nil)
	if factoryEntry(ledger(e3.conf.store.Current())) != nil || len(e3.conf.store.Current().List(model.KindZone)) != 0 {
		t.Fatal("no factory network option, yet something was made or recorded")
	}
}

// With a Wi-Fi card the factory network has the zone wifi: its address,
// DHCP and the resolver there, out through the uplink only. Wi-Fi to the
// LAN stays dropped and SSH and the console do not answer from Wi-Fi
// (need-to-know). Without the card there is no zone for it.
func TestFactoryNetworkWiFi(t *testing.T) {
	withWiFi := func(present bool) *config.FactoryNetwork {
		f, err := config.ParseFactoryNetwork("wan=port1,lan=port2,lan-address=192.168.1.1/24,wifi=wifi0")
		if err != nil {
			t.Fatal(err)
		}
		f.Node, f.WiFiPresent = "testudo", present
		return f
	}

	e := credEngine(t)
	defer e.conf.store.Close()
	seedFactory(t, e.conf.store, withWiFi(false))
	if st := e.conf.store.Current(); len(st.List(model.KindZone)) != 2 || len(st.List(model.KindDHCPScope)) != 1 {
		t.Fatalf("no card: %d zones, %d scopes", len(st.List(model.KindZone)), len(st.List(model.KindDHCPScope)))
	}

	e = credEngine(t)
	defer e.conf.store.Close()
	seedFactory(t, e.conf.store, withWiFi(true))
	st := e.conf.store.Current()
	node := st.List(model.KindClusterNode)[0].(*model.ClusterNode)
	ids := map[string]string{}
	for _, k := range []model.Kind{model.KindZone, model.KindInterface, model.KindFilterRule, model.KindDHCPScope} {
		for _, o := range st.List(k) {
			ids[string(k)+"/"+o.GetMeta().Name] = o.GetMeta().ID
		}
	}
	if len(st.List(model.KindZone)) != 3 || len(st.List(model.KindFilterRule)) != 2 || len(st.List(model.KindDHCPScope)) != 2 {
		t.Fatalf("objects: %v", ids)
	}
	get := func(k model.Kind, name string) model.Entity {
		o, ok := st.Get(k, ids[string(k)+"/"+name])
		if !ok {
			t.Fatalf("no %s %s: %v", k, name, ids)
		}
		return o
	}
	wi := get(model.KindInterface, "wifi").(*model.Interface)
	if wi.Device != "wifi0" || len(wi.Addresses) != 1 || wi.Addresses[0] != "192.168.50.1/24" || wi.Zone.ID != ids["zone/wifi"] ||
		wi.Scope != model.NodeScope(node.ID) {
		t.Fatalf("wifi interface: %+v", wi)
	}
	d := get(model.KindDHCPScope, "wifi-dhcp").(*model.DHCPScope)
	if d.Subnet != "192.168.50.0/24" || d.Pools[0] != "192.168.50.100-192.168.50.199" || d.Router != "192.168.50.1" ||
		d.Interface.ID != wi.ID {
		t.Fatalf("wifi dhcp: %+v", d)
	}
	r := st.List(model.KindDNSResolver)[0].(*model.DNSResolver)
	if len(r.Interfaces) != 2 || r.Interfaces[1].ID != wi.ID {
		t.Fatalf("resolver: %+v", r.Interfaces)
	}
	rule := get(model.KindFilterRule, "wifi-to-wan").(*model.FilterRule)
	if len(rule.FromZones) != 1 || rule.FromZones[0].ID != ids["zone/wifi"] || len(rule.ToZones) != 1 || rule.ToZones[0].ID != ids["zone/wan"] {
		t.Fatalf("wifi rule: %+v", rule)
	}
	for _, o := range st.List(model.KindFilterRule) {
		for _, z := range o.(*model.FilterRule).ToZones {
			if z.ID == ids["zone/lan"] {
				t.Fatalf("a rule into the LAN: %s", o.GetMeta().Name)
			}
		}
	}
	rs, err := fwrender.Render(st, fwrender.Options{SiteID: node.Site.ID, NodeID: node.ID, ProtectedTCPPorts: []int{22, 8443}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rs), `"wifi0"`) || !strings.Contains(string(rs), `comment "`+rule.ID+`"`) {
		t.Fatalf("the ruleset lacks the Wi-Fi zone or its rule:\n%s", rs)
	}
	// DHCP and DNS answer on the Wi-Fi port, as on the LAN's.
	for _, s := range []string{`iifname { "port2", "wifi0" } udp dport 67 counter accept comment "service: dhcp"`,
		`iifname { "port2", "wifi0" } meta l4proto { tcp, udp } th dport 53 counter accept comment "service: dns"`} {
		if !strings.Contains(string(rs), s) {
			t.Errorf("the ruleset has no %s", s)
		}
	}
	for _, l := range strings.Split(string(rs), "\n") {
		if strings.Contains(l, "defaults:management") && !strings.Contains(l, "iifname @z_lan_") {
			t.Errorf("management open beyond the LAN: %s", l)
		}
	}
	sv, err := svcrender.Render(st, svcrender.Options{SiteID: node.Site.ID, NodeID: node.ID, Dir: t.TempDir(), RunDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(sv.Daemons, "kea-dhcp4") || !slices.Contains(sv.Daemons, "unbound") {
		t.Fatalf("daemons: %v", sv.Daemons)
	}
}
