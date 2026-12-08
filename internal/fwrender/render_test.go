package fwrender

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/testutil/golden"
)

func id(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

func meta(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }

type fixture struct {
	t     *testing.T
	store *confstore.Store
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return &fixture{t, s}
}

func (f *fixture) add(objs ...model.Entity) {
	f.t.Helper()
	for _, e := range objs {
		if _, err := f.store.Create(context.Background(), "test", e); err != nil {
			f.t.Fatalf("create %s %q: %v", e.Kind(), e.GetMeta().Name, err)
		}
	}
}

func (f *fixture) render(opt Options) string {
	f.t.Helper()
	out, err := Render(f.store.Current(), opt)
	if err != nil {
		f.t.Fatal(err)
	}
	return string(out)
}

const (
	site, node, node2 = 1, 2, 3
	lan, wan, vpn     = 10, 11, 12
)

func zone(n int) model.Ref[model.Zone]   { return model.Ref[model.Zone]{ID: id(n)} }
func alias(n int) model.Ref[model.Alias] { return model.Ref[model.Alias]{ID: id(n)} }

// base is a two-zone router with a VPN: the shape of a small site.
func base(t *testing.T) *fixture {
	f := newFixture(t)
	nodeScope := func(n int, name string) model.Meta { m := meta(n, name); m.Scope = model.NodeScope(id(node)); return m }
	f.add(
		&model.Site{Meta: meta(site, "hq")},
		&model.ClusterNode{Meta: meta(node, "fw1"), Site: model.Ref[model.Site]{ID: id(site)}, Hostname: "fw1", Address: "10.0.0.1"},
		&model.ClusterNode{Meta: meta(node2, "fw2"), Site: model.Ref[model.Site]{ID: id(site)}, Hostname: "fw2", Address: "10.0.0.2"},
		&model.Zone{Meta: meta(lan, "lan"), DefaultAction: "drop", IntraZone: true},
		&model.Zone{Meta: meta(wan, "wan"), DefaultAction: "drop", AntiSpoof: true},
		&model.Zone{Meta: meta(vpn, "vpn"), DefaultAction: "reject"},
		&model.Interface{Meta: nodeScope(20, "lan0"), Device: "lan0", Zone: zone(lan), Enabled: true},
		&model.Interface{Meta: nodeScope(21, "lan1"), Device: "lan1", Zone: zone(lan), Enabled: true},
		&model.Interface{Meta: nodeScope(22, "wan0"), Device: "wan0", Zone: zone(wan), Enabled: true},
		&model.Interface{Meta: func() model.Meta { m := meta(23, "other-node"); m.Scope = model.NodeScope(id(node2)); return m }(),
			Device: "eth9", Zone: zone(wan), Enabled: true},
		&model.WGTunnel{Meta: nodeScope(24, "wg0"), Enabled: true, Device: "wg0", Mode: "road_warrior", ListenPort: 51820,
			Addresses: []string{"10.8.0.1/24"}, PublicKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", Zone: zone(vpn)},
		&model.Alias{Meta: meta(30, "web-servers"), Type: "host", Entries: []string{"192.0.2.10", "2001:db8::10"}},
		&model.Alias{Meta: meta(36, "branch-nets"), Type: "network", Entries: []string{"10.20.0.0/16", "2001:db8:20::/48"}},
		&model.Alias{Meta: meta(31, "internal"), Type: "network", Entries: []string{"10.0.0.0/8"}, Members: []model.Ref[model.Alias]{alias(36)}},
		&model.Alias{Meta: meta(32, "web-ports"), Type: "port", Entries: []string{"80", "443", "8000-8099"}},
		&model.Alias{Meta: meta(33, "blocklist"), Type: "url_table", URL: "https://example.net/list.txt", Refresh: "1h"},
		&model.Alias{Meta: meta(34, "v4-only"), Type: "host", Entries: []string{"198.51.100.7"}},
	)
	return f
}

func opts() Options {
	return Options{SiteID: id(site), NodeID: id(node), ProtectedTCPPorts: []int{22, 8080}}
}

// full is the fixture behind the golden file: every feature the renderer has.
func full(t *testing.T) *fixture {
	f := base(t)
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true, DropInvalid: true,
			AllowLoopback: true, AllowICMP: true, AllowTCPPorts: []string{"443"}, AllowUDPPorts: []string{"51820"},
			SynFloodGuard: true, LogDrops: true, TCPEstablished: "2h", UDPTimeout: "90s"},
		&model.FilterRule{Meta: meta(50, "block-listed"), Sequence: 10, Enabled: true, Action: "drop",
			Protocol: "any", FromAddresses: model.RefMatches(alias(33).ID), Log: true},
		&model.FilterRule{Meta: meta(51, "lan-to-web"), Sequence: 20, Enabled: true, Action: "accept", FromZones: []model.Ref[model.Zone]{zone(lan)}, ToZones: []model.Ref[model.Zone]{zone(wan)},
			Protocol:    "tcp",
			ToAddresses: model.RefMatches(alias(30).ID), Services: model.RefMatches(alias(32).ID), States: []string{"new"}},
		&model.FilterRule{Meta: meta(52, "vpn-dns"), Sequence: 30, Enabled: true, Action: "accept", FromZones: []model.Ref[model.Zone]{zone(vpn)},
			Protocol: "any", FromAddresses: model.LiteralMatches("10.8.0.0/24"), ToAddresses: model.LiteralMatches("10.0.0.53"),
			Services: model.LiteralMatches("53"), RateLimit: "100/second"},
		&model.FilterRule{Meta: meta(53, "mixed-families"), Sequence: 40, Enabled: true, Action: "accept",
			Protocol: "tcp", FromAddresses: model.RefMatches(alias(34).ID), ToAddresses: model.RefMatches(alias(31).ID), Services: model.LiteralMatches("22")},
		&model.FilterRule{Meta: meta(54, "mgmt-from-lan"), Sequence: 50, Enabled: true, Action: "accept", FromZones: []model.Ref[model.Zone]{zone(lan)}, ToZones: []model.Ref[model.Zone]{{ID: model.ThisFirewall}},
			Protocol: "tcp", Services: model.LiteralMatches("9090"), Mark: 0x10},
		&model.FilterRule{Meta: meta(55, "no-smtp-out"), Sequence: 60, Enabled: true, Action: "reject", FromZones: []model.Ref[model.Zone]{{ID: model.ThisFirewall}}, ToZones: []model.Ref[model.Zone]{zone(wan)},
			Protocol: "tcp", Services: model.LiteralMatches("25")},
		&model.FilterRule{Meta: meta(56, "disabled"), Sequence: 70, Enabled: false, Action: "accept", Protocol: "any"},
		&model.NATRule{Meta: meta(60, "publish-web"), Enabled: true, Sequence: 10, Type: "dnat", Zone: zone(wan), Protocol: "tcp",
			Destination: "203.0.113.5", Port: "443", TranslateTo: "192.0.2.10", TranslatePort: "8443", Reflection: true},
		&model.NATRule{Meta: meta(61, "publish-v6"), Enabled: true, Sequence: 20, Type: "dnat", Zone: zone(wan), Protocol: "tcp",
			Port: "443", TranslateTo: "2001:db8::10", TranslatePort: "8443"},
		&model.NATRule{Meta: meta(62, "outbound"), Enabled: true, Sequence: 30, Type: "masquerade", Zone: zone(wan), Protocol: "any",
			SourceNets: []string{"10.0.0.0/8", "10.8.0.0/24"}},
		&model.NATRule{Meta: meta(63, "mail-out"), Enabled: true, Sequence: 40, Type: "snat", Zone: zone(wan), Protocol: "tcp",
			SourceNets: []string{"10.0.0.25"}, Port: "25", TranslateTo: "203.0.113.6"},
		&model.NATRule{Meta: meta(64, "one-to-one"), Enabled: true, Sequence: 50, Type: "one_to_one", Zone: zone(wan), Protocol: "any",
			Destination: "203.0.113.7", TranslateTo: "10.0.0.7"},
		// A forward on a line whose address changes (ADR 0035, DD4): no
		// destination, reflection on "an address of this node", the node's
		// own inside address left out.
		&model.NATRule{Meta: meta(965, "publish-home"), Enabled: true, Sequence: 60, Type: "dnat", Zone: zone(wan), Protocol: "tcp",
			Port: "2222", TranslateTo: "192.0.2.20", TranslatePort: "22", Reflection: true},
		&model.Interface{Meta: func() model.Meta { m := meta(966, "mgmt0"); m.Scope = model.NodeScope(id(node)); return m }(),
			Device: "mgmt0", Addresses: []string{"192.168.1.1/24", "fd00::1/64"}, Enabled: true},
		// A rule naming a DNS name (ADR 0035, DD5): a named set filled at
		// run time.
		&model.Alias{Meta: meta(967, "my-phone"), Type: "fqdn", Entries: []string{"phone.example.org"}},
		&model.FilterRule{Meta: meta(968, "ssh-from-phone"), Sequence: 80, Enabled: true, Action: "accept",
			ToZones: []model.Ref[model.Zone]{{ID: model.ThisFirewall}}, Protocol: "tcp", FromAddresses: model.RefMatches(alias(967).ID), Services: model.LiteralMatches("22")},
	)
	return f
}

func TestRenderGolden(t *testing.T) {
	f := full(t)
	out := f.render(opts())
	golden.Assert(t, "site.nft", []byte(out))

	// Things a reviewer should not have to find in the golden file.
	for _, want := range []string{
		"tcp dport { 22, 443, 8080 } counter accept", // protected ports merged with the policy's
		`elements = { "lan0", "lan1" }`,              // zone set from this node's interfaces
		"policy drop;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("ruleset lacks %q", want)
		}
	}
	for _, not := range []string{"eth9", id(56)} { // another node's interface, a disabled rule
		if strings.Contains(out, not) {
			t.Errorf("ruleset contains %q", not)
		}
	}
	// A rule whose source is IPv4-only must not produce an IPv6 variant.
	if n := strings.Count(out, id(53)); n != 1 {
		t.Errorf("mixed-family rule rendered %d times, want 1 (IPv4 only)", n)
	}
	// A rule without address constraints is family-agnostic: one line.
	if n := strings.Count(out, id(54)); n != 1 {
		t.Errorf("unconstrained rule rendered %d times", n)
	}
}

// TestWireGuardListenPortIsOpen: a default-deny input chain must still
// let the tunnels' handshakes in, or a remote-access tunnel is dead until
// someone writes a rule for it.
func TestWireGuardListenPortIsOpen(t *testing.T) {
	out := full(t).render(opts())
	if !strings.Contains(out, `udp dport 51820 counter accept comment "wg_tunnel:`+id(24)+`"`) {
		t.Errorf("the tunnel's listen port is not opened:\n%s", out)
	}
	f := full(t)
	f.add(&model.WGTunnel{Meta: func() model.Meta { m := meta(90, "off"); m.Scope = model.NodeScope(id(node)); return m }(), Enabled: false, Device: "wg9", Mode: "road_warrior", ListenPort: 51999,
		Addresses: []string{"10.9.0.1/24"}, PublicKey: "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=", Zone: zone(vpn)})
	if out := f.render(opts()); strings.Contains(out, "51999") {
		t.Errorf("a disabled tunnel's port is opened:\n%s", out)
	}
}

// Without a firewall policy the table filters nothing, but it has the
// kernel track connections, so sessions opened before the first policy
// (which may turn loose pickup off) are known to it.
func TestNoPolicyRendersATrackOnlyRuleset(t *testing.T) {
	f := base(t)
	got := f.render(opts())
	for _, want := range []string{"delete table inet testudo\n", "policy accept;", `ct state established,related accept comment "defaults:track"`} {
		if !strings.Contains(got, want) {
			t.Errorf("without a firewall policy, %q is missing:\n%s", want, got)
		}
	}
	for _, banned := range []string{"policy drop", " drop", " reject", " queue", "synproxy", "hook forward", "hook prerouting"} {
		if strings.Contains(got, banned) {
			t.Errorf("without a firewall policy the table filters (%q):\n%s", banned, got)
		}
	}
	if gen := Generation(Fragments{}); !strings.Contains(got, "set "+gen+" {") {
		t.Errorf("the table lacks its generation set %s:\n%s", gen, got)
	}
}

func TestProtectedPortsSurviveAnyPolicy(t *testing.T) {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(40, "bare"), DefaultDeny: true})
	out := f.render(opts())
	if !strings.Contains(out, "tcp dport { 22, 8080 } counter accept") {
		t.Errorf("a policy without any baseline dropped the protected ports:\n%s", out)
	}
	if strings.Contains(out, "established") {
		t.Errorf("baseline options are not honoured:\n%s", out)
	}
}

func TestPolicyScopeAndOverrides(t *testing.T) {
	f := base(t)
	global := &model.FirewallPolicy{Meta: meta(40, "global"), DefaultDeny: false, AllowEstablished: true}
	nodePol := &model.FirewallPolicy{Meta: meta(41, "fw1"), DefaultDeny: true, AllowEstablished: true}
	nodePol.Scope = model.NodeScope(id(node))
	a := &model.Alias{Meta: meta(35, "dns"), Type: "host", Entries: []string{"192.0.2.53"}}
	a.Overrides = []model.Override{{Scope: model.NodeScope(id(node2)), Values: map[string]any{"entries": []any{"198.51.100.53"}}}}
	f.add(global, nodePol, a,
		&model.FilterRule{Meta: meta(50, "to-dns"), Enabled: true, Action: "accept", Protocol: "udp",
			ToAddresses: model.RefMatches(alias(35).ID), Services: model.LiteralMatches("53")})

	fw1 := f.render(opts())
	if !strings.Contains(fw1, "hook forward priority filter; policy drop;") || !strings.Contains(fw1, "ip daddr { 192.0.2.53 }") {
		t.Errorf("fw1 should use its node policy and the base alias:\n%s", fw1)
	}
	o2 := opts()
	o2.NodeID = id(node2)
	fw2 := f.render(o2)
	if !strings.Contains(fw2, "hook forward priority filter; policy accept;") || !strings.Contains(fw2, "ip daddr { 198.51.100.53 }") {
		t.Errorf("fw2 should use the global policy and its alias override:\n%s", fw2)
	}
	// Without default deny, a zone's own default action closes the zone.
	if !strings.Contains(fw2, "counter drop") || !strings.Contains(fw2, "counter reject") {
		t.Errorf("zone defaults missing on fw2:\n%s", fw2)
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(40, "p"), DefaultDeny: true, AllowEstablished: true})
	first := f.render(opts())
	for i := 0; i < 20; i++ {
		if f.render(opts()) != first {
			t.Fatal("two renders of the same state differ")
		}
	}
}

func TestAccessPoliciesFollowIdentity(t *testing.T) {
	f := base(t)
	user := func(n int) model.Ref[model.User] { return model.Ref[model.User]{ID: id(n)} }
	group := func(n int) model.Ref[model.Group] { return model.Ref[model.Group]{ID: id(n)} }
	tun := model.Ref[model.WGTunnel]{ID: id(24)}
	key := func(c string) string { return strings.Repeat(c, 42) + "A=" }
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.Group{Meta: meta(70, "engineers")},
		&model.User{Meta: meta(71, "alice"), Username: "alice", Source: "host"},
		&model.User{Meta: meta(72, "bob"), Username: "bob", Source: "host", Groups: []model.Ref[model.Group]{group(70)}},
		&model.User{Meta: meta(73, "carol"), Username: "carol", Source: "host", Disabled: true},
		&model.WGPeer{Meta: meta(80, "alice-laptop"), Enabled: true, Tunnel: tun, PublicKey: key("A"), AllowedIPs: []string{"10.8.0.2/32", "fd08::2/128"}, User: user(71)},
		&model.WGPeer{Meta: meta(81, "bob-phone"), Enabled: true, Tunnel: tun, PublicKey: key("B"), AllowedIPs: []string{"10.8.0.3/32"}, User: user(72)},
		&model.WGPeer{Meta: meta(82, "carol-pc"), Enabled: true, Tunnel: tun, PublicKey: key("C"), AllowedIPs: []string{"10.8.0.4/32"}, User: user(73)},
		&model.WGPeer{Meta: meta(83, "kiosk"), Enabled: true, Tunnel: tun, PublicKey: key("D"), AllowedIPs: []string{"10.8.0.5/32"}},
		&model.WGPeer{Meta: meta(84, "revoked"), Enabled: false, Tunnel: tun, PublicKey: key("E"), AllowedIPs: []string{"10.8.0.6/32"}, User: user(71)},
		&model.AccessResource{Meta: meta(90, "git"), Type: "network", Target: "10.50.0.10", Protocol: "tcp", Ports: "22"},
		&model.AccessResource{Meta: meta(91, "wiki"), Type: "network", Target: "10.50.0.0/24", Protocol: "any"},
		&model.AccessResource{Meta: meta(92, "vault"), Type: "ssh", Target: "10.50.0.99", Protocol: "tcp", Ports: "22"},
		&model.AccessResource{Meta: meta(93, "v6-app"), Type: "network", Target: "2001:db8::10", Protocol: "tcp", Ports: "443"},
		&model.AccessPolicy{Meta: meta(95, "git-for-alice"), Resource: model.Ref[model.AccessResource]{ID: id(90)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{user(71)}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		&model.AccessPolicy{Meta: meta(96, "wiki-for-engineers"), Resource: model.Ref[model.AccessResource]{ID: id(91)}, Steps: []model.AccessStep{{Type: model.StepWho, Groups: []model.Ref[model.Group]{group(70)}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		&model.AccessPolicy{Meta: meta(97, "vault-needs-approval"), Resource: model.Ref[model.AccessResource]{ID: id(92)}, Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepApproval}, {Type: model.StepGrant, MaxDuration: "1h"}}},
		&model.AccessPolicy{Meta: meta(98, "v6-for-everyone"), Resource: model.Ref[model.AccessResource]{ID: id(93)}, Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		// Reached by name (ADR 0036): a virtual address translated for the
		// allowed peers, to an address or a host's names; https through
		// the proxy.
		&model.Host{Meta: meta(87, "db-host"), FQDNs: []string{"db2.corp.example"}},
		&model.AccessResource{Meta: meta(85, "db-by-name"), Type: "network", Target: "10.50.0.20", Names: []string{"db.corp.example"}, VirtualAddresses: []string{"100.70.0.1"}, Protocol: "tcp", Ports: "5432"},
		&model.AccessResource{Meta: meta(86, "host-target"), Type: "network", TargetHost: model.Ref[model.Host]{ID: id(87)}, Reach: model.ReachVirtual,
			VirtualAddresses: []string{"100.70.0.3"}, Protocol: "any"},
		&model.LBService{Meta: meta(106, "web-in"), Enabled: true, Zone: zone(wan), Port: 443, Protocol: "https", Mode: "proxy"},
		&model.Certificate{Meta: meta(107, "corp"), Source: "internal_ca", Domains: []string{"*.corp.example"},
			ChainPEM: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n", KeyRef: "cert-corp"},
		&model.AccessResource{Meta: meta(88, "wiki-web"), Type: "https", Target: "10.50.0.30", Names: []string{"wiki.corp.example"}, Protocol: "tcp", Ports: "8080",
			Listeners: []model.Ref[model.LBService]{{ID: id(106)}}, Certificate: model.Ref[model.Certificate]{ID: id(107)}},
		&model.AccessPolicy{Meta: meta(100, "db-by-name-for-all"), Resource: model.Ref[model.AccessResource]{ID: id(85)}, Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		&model.AccessPolicy{Meta: meta(101, "host-target-for-all"), Resource: model.Ref[model.AccessResource]{ID: id(86)}, Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		&model.AccessPolicy{Meta: meta(102, "wiki-web-for-all"), Resource: model.Ref[model.AccessResource]{ID: id(88)}, Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		&model.Host{Meta: meta(103, "dyn-host"), FQDNs: []string{"pg.corp.example"}},
		&model.AccessResource{Meta: meta(104, "pg-by-name"), Type: "network", TargetHost: model.Ref[model.Host]{ID: id(103)}, Names: []string{"pg.corp.example"},
			VirtualAddresses: []string{"100.70.0.2", "fd70::2"}, Protocol: "tcp", Ports: "5432"},
		&model.AccessPolicy{Meta: meta(105, "pg-for-bob"), Resource: model.Ref[model.AccessResource]{ID: id(104)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{user(72)}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		// An earlier grant of bob's, to git: grants combine (ADR 0045), so
		// it is in force beside the vault grant.
		&model.AccessGrant{Meta: meta(108, "git-bob"), Resource: model.Ref[model.AccessResource]{ID: id(90)}, User: user(72),
			Ends: func() *time.Time { t := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC); return &t }(), ApprovedBy: "dave"},
		// bob's request for the vault was approved: a grant for him alone.
		&model.AccessGrant{Meta: meta(99, "vault-bob"), Resource: model.Ref[model.AccessResource]{ID: id(92)}, User: user(72),
			Ends: func() *time.Time { t := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC); return &t }(), ApprovedBy: "dave"},
	)
	out := f.render(opts())
	line := func(policy int) string {
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, id(policy)) {
				return strings.TrimSpace(l)
			}
		}
		return ""
	}
	want := map[int]string{
		// named user: only alice's enabled device
		95: `iifname "wg0" ip saddr { 10.8.0.2 } ip daddr 10.50.0.10 meta l4proto tcp th dport { 22 } counter accept comment "` + id(95) + `"`,
		// group through the user: bob
		96: `iifname "wg0" ip saddr { 10.8.0.3 } ip daddr 10.50.0.0/24 counter accept comment "` + id(96) + `"`,
		// the grant: bob's device only, to the resource that otherwise needs approval
		99: `iifname "wg0" ip saddr { 10.8.0.3 } ip daddr 10.50.0.99 meta l4proto tcp th dport { 22 } counter accept comment "` + id(99) + `"`,
		// everyone means everyone with an identity, and an IPv6 resource
		// matches IPv6 tunnel addresses only: alice has one
		98: `iifname "wg0" ip6 saddr { fd08::2 } ip6 daddr 2001:db8::10 meta l4proto tcp th dport { 443 } counter accept comment "` + id(98) + `"`,
	}
	for policy, w := range want {
		if got := line(policy); got != w {
			t.Errorf("policy %d:\n got %s\nwant %s", policy, got, w)
		}
	}
	if got, w := line(108), `iifname "wg0" ip saddr { 10.8.0.3 } ip daddr 10.50.0.10 meta l4proto tcp th dport { 22 } counter accept comment "`+id(108)+`"`; got != w {
		t.Errorf("bob's second grant:\n got %s\nwant %s", got, w)
	}
	for policy, w := range map[int]string{
		100: `iifname "wg0" ip saddr { 10.8.0.2, 10.8.0.3 } ip daddr 100.70.0.1 meta l4proto tcp th dport { 5432 } counter dnat ip to 10.50.0.20 comment "` + id(100) + `"`,
		101: `iifname "wg0" ip saddr { 10.8.0.2, 10.8.0.3 } ip daddr 100.70.0.3 counter dnat ip to ip daddr map @am4_host_target_000000 comment "` + id(101) + `"`,
		102: "",
	} {
		if got := line(policy); got != w {
			t.Errorf("policy %d:\n got %s\nwant %s", policy, got, w)
		}
	}
	// A target that follows DNS names: the map, filled at run time.
	for _, w := range []string{
		`iifname "wg0" ip saddr { 10.8.0.3 } ip daddr 100.70.0.2 meta l4proto tcp th dport { 5432 } counter dnat ip to ip daddr map @am4_pg_by_name_000000 comment "` + id(105) + `"`,
		"map am4_pg_by_name_000000 {\n\t\ttype ipv4_addr : ipv4_addr\n\t}",
		`ip daddr 100.70.0.0/16 counter drop comment "access:virtual-pool"`,
	} {
		if !strings.Contains(out, w) {
			t.Errorf("missing %s", w)
		}
	}
	// The translated rule sits in prerouting, the pool drop ahead of the
	// rules of the forward chain.
	if pre := out[strings.Index(out, "chain prerouting"):]; !strings.Contains(pre, "dnat ip to 10.50.0.20") {
		t.Errorf("the translation is not in prerouting")
	}
	// A policy that needs approval grants nothing by itself.
	if l := line(97); l != "" {
		t.Errorf("approval-gated policy rendered a standing rule: %s", l)
	}
	// Nobody without an identity, no disabled user, no revoked device.
	for _, addr := range []string{"10.8.0.4", "10.8.0.5", "10.8.0.6"} {
		if strings.Contains(out, addr) {
			t.Errorf("address %s got access", addr)
		}
	}
}

func TestKernelModeBalancing(t *testing.T) {
	f := base(t)
	f.add(
		&model.FirewallPolicy{Meta: meta(699, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.LBBackendPool{Meta: meta(700, "web"), Algorithm: "weighted_round_robin", HealthCheck: model.LBHealthCheck{Type: "tcp"},
			Backends: []model.LBBackend{{Address: "10.0.0.2:8080", Weight: 2}, {Address: "10.0.0.3:8080"}, {Address: "10.0.0.4:8080", Drain: true},
				{Address: "10.0.0.5:8080"}, {Address: "[fd00::2]:8080"}}},
		&model.LBBackendPool{Meta: meta(701, "dns"), Algorithm: "weighted_round_robin", Sticky: true, HealthCheck: model.LBHealthCheck{Type: "none"},
			Backends: []model.LBBackend{{Address: "10.0.0.2:53"}, {Address: "10.0.0.3:53"}}},
		&model.LBService{Meta: meta(710, "web"), Enabled: true, Zone: zone(wan), Port: 443, Protocol: "tcp", Mode: "kernel",
			DefaultPool: model.Ref[model.LBBackendPool]{ID: id(700)}},
		&model.LBService{Meta: meta(711, "dns"), Enabled: true, Zone: zone(wan), Address: "192.0.2.1", Port: 53, Protocol: "udp", Mode: "kernel",
			DefaultPool: model.Ref[model.LBBackendPool]{ID: id(701)}},
		// Proxy-mode services are not the packet filter's business.
		&model.LBService{Meta: meta(712, "proxied"), Enabled: true, Zone: zone(wan), Port: 80, Protocol: "http", Mode: "proxy"},
	)
	o := opts()
	o.BackendDown = map[string]bool{"10.0.0.5:8080": true}
	out := f.render(o)
	for _, want := range []string{
		// Weights 2 and 1; the draining and the failed backend are left out.
		`meta nfproto ipv4 tcp dport 443 counter dnat ip addr . port to numgen inc mod 3 map { 0-1 : 10.0.0.2 . 8080, 2 : 10.0.0.3 . 8080 } comment "` + id(710) + `"`,
		`meta nfproto ipv6 tcp dport 443 counter dnat ip6 addr . port to numgen inc mod 1 map { 0 : fd00::2 . 8080 } comment "` + id(710) + `"`,
		// A listen address fixes the family; sticky hashes the client.
		`ip daddr 192.0.2.1 udp dport 53 counter dnat ip addr . port to jhash ip saddr mod 2 map { 0 : 10.0.0.2 . 53, 1 : 10.0.0.3 . 53 } comment "` + id(711) + `"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "dport 80 ") {
		t.Error("a proxy-mode service was rendered into the packet filter")
	}
	if len(KernelBackends(f.store.Current(), o)) != 2 {
		t.Errorf("pools to health-check: %v", KernelBackends(f.store.Current(), o))
	}
}

// TestHAPairOpensVRRPAndSync: a pair member lets the partner's VRRP adverts
// and state sync in ahead of any policy; a node outside the pair does not.
func TestHAPairOpensVRRPAndSync(t *testing.T) {
	f := newFixture(t)
	pair := &model.HAPair{Meta: meta(40, "edge"), Enabled: true, SyncInterface: model.Ref[model.Interface]{ID: "sync0"},
		Nodes:     []model.Ref[model.ClusterNode]{{ID: id(node)}, {ID: id(node2)}},
		Instances: []model.VRRPInstance{{Interface: model.Ref[model.Interface]{ID: "lan0"}, VRID: 7, VirtualIPs: []string{"10.0.0.254/24"}}, {Interface: model.Ref[model.Interface]{ID: "wan0"}, VRID: 8, VirtualIPs: []string{"192.0.2.1/24"}}}}
	pair.Scope = model.SiteScope(id(site))
	f.add(
		&model.Site{Meta: meta(site, "hq")},
		&model.ClusterNode{Meta: meta(node, "fw1"), Site: model.Ref[model.Site]{ID: id(site)}, Hostname: "fw1", Address: "10.0.0.1", SyncAddress: "10.9.9.1"},
		&model.ClusterNode{Meta: meta(node2, "fw2"), Site: model.Ref[model.Site]{ID: id(site)}, Hostname: "fw2", Address: "10.0.0.2", SyncAddress: "10.9.9.2"},
		&model.ClusterNode{Meta: meta(4, "fw3"), Site: model.Ref[model.Site]{ID: id(site)}, Hostname: "fw3", Address: "10.0.0.3"},
		&model.FirewallPolicy{Meta: meta(41, "deny"), DefaultDeny: true},
		pair,
	)
	out := f.render(Options{SiteID: id(site), NodeID: id(node)})
	for _, want := range []string{
		`iifname { "lan0", "wan0" } meta l4proto 112 counter accept comment "ha_pair: vrrp"`,
		`iifname "sync0" ip saddr 10.9.9.2 udp dport 3780 counter accept comment "ha_pair: state sync"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if out := f.render(Options{SiteID: id(site), NodeID: id(4)}); strings.Contains(out, "ha: ") {
		t.Errorf("a node outside the pair opens HA traffic:\n%s", out)
	}
}

// TestRoutingOpensItsNeighborsAndAreas: under default-deny the node still
// hears the BGP neighbors (and their BFD) and the OSPF areas the model
// configures for it, and nothing for neighbors that are off or elsewhere.
// Found in the scan lab: an OSPF neighbor stuck in Init, BGP and BFD down.
func TestRoutingOpensItsNeighborsAndAreas(t *testing.T) {
	f := newFixture(t)
	bgp := &model.BGPNeighbor{Meta: siteMeta(50, "rtr"), Enabled: true, LocalAS: 65080, RemoteAS: 65021, Address: "10.66.1.21", BFD: true}
	bgp6 := &model.BGPNeighbor{Meta: siteMeta(51, "rtr6"), Enabled: true, LocalAS: 65080, RemoteAS: 65021, Address: "2001:db8::21"}
	off := &model.BGPNeighbor{Meta: siteMeta(52, "old"), LocalAS: 65080, RemoteAS: 65022, Address: "10.66.1.22"}
	elsewhere := &model.BGPNeighbor{Meta: meta(53, "far"), Enabled: true, LocalAS: 65080, RemoteAS: 65023, Address: "10.66.1.23"}
	elsewhere.Scope = model.NodeScope(id(4))
	area := &model.OSPFArea{Meta: siteMeta(54, "backbone"), Enabled: true, Area: "0.0.0.0",
		Interfaces: []model.Ref[model.Interface]{{ID: "wan0"}, {ID: "lan0"}}}
	area6 := &model.OSPFArea{Meta: siteMeta(55, "backbone6"), Enabled: true, Area: "0", IPv6: true,
		Interfaces: []model.Ref[model.Interface]{{ID: "wan0"}}}
	f.add(
		&model.Site{Meta: meta(site, "hq")},
		&model.ClusterNode{Meta: meta(node, "fw1"), Site: model.Ref[model.Site]{ID: id(site)}, Hostname: "fw1", Address: "10.0.0.1"},
		&model.ClusterNode{Meta: meta(4, "fw3"), Site: model.Ref[model.Site]{ID: id(site)}, Hostname: "fw3", Address: "10.0.0.3"},
		&model.FirewallPolicy{Meta: meta(41, "deny"), DefaultDeny: true},
		bgp, bgp6, off, elsewhere, area, area6,
	)
	out := f.render(Options{SiteID: id(site), NodeID: id(node)})
	for _, want := range []string{
		`ip saddr 10.66.1.21 tcp dport 179 counter accept comment "bgp_neighbor:` + id(50) + `:session"`,
		`ip saddr 10.66.1.21 udp dport { 3784, 3785, 4784 } counter accept comment "bgp_neighbor:` + id(50) + `:bfd"`,
		`ip6 saddr 2001:db8::21 tcp dport 179 counter accept comment "bgp_neighbor:` + id(51) + `:session"`,
		`iifname { "wan0", "lan0" } meta nfproto ipv4 meta l4proto 89 counter accept comment "ospf_area:` + id(54) + `:protocol"`,
		`iifname { "wan0" } meta nfproto ipv6 meta l4proto 89 counter accept comment "ospf_area:` + id(55) + `:protocol"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	for _, not := range []string{"2001:db8::21 udp", "10.66.1.22", "10.66.1.23"} {
		if strings.Contains(out, not) {
			t.Errorf("opened for %s, which is off, without BFD or on another node:\n%s", not, out)
		}
	}
}

func siteMeta(n int, name string) model.Meta {
	m := meta(n, name)
	m.Scope = model.SiteScope(id(site))
	return m
}

// TestServicesOpenTheirInterfacesOnly: each service's port is let in on
// the interfaces it serves, and from the networks it names, ahead of any
// policy.
func TestServicesOpenTheirInterfacesOnly(t *testing.T) {
	f := base(t)
	f.add(
		&model.FirewallPolicy{Meta: meta(41, "deny"), DefaultDeny: true},
		&model.DHCPScope{Meta: siteMeta(60, "lan4"), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan0"}, Subnet: "192.168.1.0/24", Router: "192.168.1.1"},
		&model.DHCPScope{Meta: siteMeta(61, "lan6"), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan1"}, Subnet: "2001:db8:1::/64"},
		&model.RouterAdvert{Meta: siteMeta(62, "ra"), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan1"}, Mode: "stateless", Prefixes: []string{"2001:db8:1::/64"}},
		&model.DNSResolver{Meta: meta(63, "dns"), Enabled: true, Interfaces: model.IfaceNames("lan0", "lan1"), Mode: "recursive",
			AllowFrom: []string{"10.8.0.0/24", "fd00:8::/64"}},
		&model.NTPService{Meta: meta(64, "ntp"), Enabled: true, Interfaces: model.IfaceNames("lan0"), Pools: []string{"pool.ntp.org"},
			AllowFrom: []string{"10.8.0.0/24"}},
	)
	out := f.render(opts())
	for _, want := range []string{
		`iifname { "lan0" } udp dport 67 counter accept comment "service: dhcp"`,
		`iifname { "lan1" } udp dport 547 counter accept comment "service: dhcpv6"`,
		`iifname { "lan1" } icmpv6 type { nd-router-solicit, nd-neighbor-solicit, nd-neighbor-advert } counter accept`,
		`iifname { "lan0", "lan1" } meta l4proto { tcp, udp } th dport 53 counter accept comment "service: dns"`,
		`ip saddr { 10.8.0.0/24 } meta l4proto { tcp, udp } th dport 53 counter accept`,
		`ip6 saddr { fd00:8::/64 } meta l4proto { tcp, udp } th dport 53 counter accept`,
		`iifname { "lan0" } udp dport 123 counter accept comment "service: ntp"`,
		`ip saddr { 10.8.0.0/24 } udp dport 123 counter accept comment "service: ntp"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(out, `"wan0" } meta l4proto { tcp, udp } th dport 53`) || strings.Contains(out, "dhcp failover") {
		t.Errorf("a service is open where it does not run:\n%s", out)
	}
	if t.Failed() {
		t.Log(out)
	}
}

// An identity alias is a named set the run-time content fills: the
// addresses its users are behind now, which change without a model change.
// The content follows the table in the same transaction and is not part
// of its generation.
func TestIdentityAlias(t *testing.T) {
	f := base(t)
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.Alias{Meta: meta(37, "admins"), Type: "identity", Entries: []string{"alice", "group:ops"}},
		&model.FilterRule{Meta: meta(57, "admins-to-wan"), Sequence: 10, Enabled: true, Action: "accept",
			Protocol: "tcp", FromAddresses: model.RefMatches(alias(37).ID), Services: model.LiteralMatches("22")},
	)
	o := opts()
	o.Elements = map[string][]string{id(37): {"10.0.0.5", "2001:db8::5"}}
	out := f.render(o)
	for _, want := range []string{"add element inet testudo a4_admins_", "{ 10.0.0.5 }\n", "{ 2001:db8::5 }\n", "ip saddr @a4_"} {
		if !strings.Contains(out, want) {
			t.Errorf("ruleset lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "alice") {
		t.Error("a user name reached the ruleset")
	}
	frags, _ := Build(f.store.Current(), o)
	empty := o
	empty.Elements = nil
	frags2, _ := Build(f.store.Current(), empty)
	if Generation(frags) != Generation(frags2) {
		t.Error("the set's content changed the table's generation")
	}
	// Nobody behind it yet: the rule still renders and matches nothing.
	if out := f.render(opts()); !strings.Contains(out, id(57)) {
		t.Error("the rule went with the set's content")
	}
}

// An intel alias is a named set too; a selector that does not parse stops
// the apply with the alias's name.
func TestIntelAlias(t *testing.T) {
	f := base(t)
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.Alias{Meta: meta(38, "bad-guys"), Type: "intel", Entries: []string{"category:c2", "country:KP"}},
		&model.FilterRule{Meta: meta(58, "drop-bad"), Sequence: 5, Enabled: true, Action: "drop",
			Protocol: "any", ToAddresses: model.RefMatches(alias(38).ID)},
	)
	o := opts()
	o.Elements = map[string][]string{id(38): {"175.45.176.0/22", "192.0.2.66"}}
	out := f.render(o)
	if !strings.Contains(out, "{ 175.45.176.0/22, 192.0.2.66 }\n") || !strings.Contains(out, "ip daddr @a4_") {
		t.Errorf("ruleset:\n%s", out)
	}
	f.add(&model.Alias{Meta: meta(39, "broken"), Type: "intel", Entries: []string{"colour:red"}})
	if _, err := Render(f.store.Current(), opts()); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("a bad selector: %v", err)
	}
}

// TestIPSQueue: inline prevention queues what the filter accepted, in a
// later chain; detection and a disabled policy queue nothing.
func TestIPSQueue(t *testing.T) {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.IPSPolicy{Meta: meta(60, "ips"), Enabled: true, Mode: "ips", Zones: []model.Ref[model.Zone]{zone(lan)}, Threads: 2, Queue: 3})
	out := f.render(opts())
	for _, want := range []string{"chain ips {\n\t\ttype filter hook forward priority filter + 10; policy accept;",
		"iifname @z_lan_", "queue flags bypass,fanout to 3-4"} {
		if !strings.Contains(out, want) {
			t.Errorf("ruleset lacks %q:\n%s", want, out)
		}
	}
	g := base(t)
	g.add(&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true},
		&model.IPSPolicy{Meta: meta(60, "ips"), Enabled: true, Mode: "ids", Zones: []model.Ref[model.Zone]{zone(lan)}})
	if out := g.render(opts()); strings.Contains(out, "queue") {
		t.Errorf("detection queues:\n%s", out)
	}
	h := base(t)
	h.add(&model.FirewallPolicy{Meta: meta(40, "default")},
		&model.IPSPolicy{Meta: meta(60, "ips"), Enabled: true, Mode: "ips", FailClosed: true, Zones: []model.Ref[model.Zone]{zone(lan)}})
	if out := h.render(opts()); !strings.Contains(out, "queue to 0 comment \"ips_policy:"+id(60)+"\"\n") || strings.Contains(out, "bypass") {
		t.Errorf("fail closed:\n%s", out)
	}
}

// TestFlowOffload: established flows between the node's devices take the
// fast path; the IPS's zones and devices that are not there stay out.
func TestFlowOffload(t *testing.T) {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true, FlowOffload: true})
	o := opts()
	o.Present = func(dev string) bool { return dev != "wg0" }
	out := f.render(o)
	for _, want := range []string{"flowtable fastpath {\n\t\thook ingress priority filter\n\t\tdevices = { \"lan0\", \"lan1\", \"wan0\" }\n\t\tcounter\n\t}",
		"meta l4proto { tcp, udp } ct state established flow add @fastpath comment \"defaults:offload\"\n\t\tct state established,related counter accept"} {
		if !strings.Contains(out, want) {
			t.Errorf("ruleset lacks %q:\n%s", want, out)
		}
	}
	f.add(&model.IPSPolicy{Meta: meta(60, "ips"), Enabled: true, Mode: "ips", Zones: []model.Ref[model.Zone]{zone(lan)}})
	if out := f.render(o); strings.Contains(out, "flowtable") || strings.Contains(out, "flow add") {
		// lan0 and lan1 are inspected: one device is left, nothing to offload.
		t.Errorf("offload with the LAN inspected:\n%s", out)
	}
	g := base(t)
	g.add(&model.FirewallPolicy{Meta: meta(40, "default"), FlowOffload: true, HardwareOffload: true})
	if out := g.render(opts()); !strings.Contains(out, "flags offload") {
		t.Errorf("hardware offload:\n%s", out)
	}
}

// TestSynProxy: a rule with the SYN proxy leaves its connection attempts
// untracked before routing (no outgoing zone there) and sends them and the
// handshakes' last packets to the proxy ahead of the stateful lines; rules
// it cannot serve are refused.
func TestSynProxy(t *testing.T) {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(95, "default"), AllowEstablished: true})
	f.add(&model.FilterRule{Meta: meta(90, "web"), Enabled: true, Action: "accept", FromZones: []model.Ref[model.Zone]{zone(wan)}, ToZones: []model.Ref[model.Zone]{zone(lan)},
		Protocol: "tcp", Services: model.LiteralMatches("443"), ToAddresses: model.LiteralMatches("192.0.2.10", "2001:db8::10"), SynProxy: true})
	frags, err := Build(f.store.Current(), opts())
	if err != nil {
		t.Fatal(err)
	}
	if !frags.SynProxy() || len(frags.Raw) != 2 || strings.Contains(frags.Raw[0], "oifname") ||
		!strings.Contains(frags.Raw[0], "ip daddr { 192.0.2.10 } tcp dport { 443 } tcp flags & (fin | syn | rst | ack) == syn notrack") {
		t.Errorf("raw: %q", frags.Raw)
	}
	proxy := frags.Chains["forward"].Proxy
	if len(proxy) != 2 || !strings.Contains(proxy[0], "oifname @") || !strings.Contains(proxy[0], "synproxy mss 1460") ||
		!strings.Contains(proxy[1], "ip6 daddr { 2001:db8::10 }") || !strings.Contains(proxy[1], "synproxy mss 1440") {
		t.Errorf("proxy: %q", proxy)
	}
	text := Assemble(frags, nil)
	fwd := text[strings.Index(text, "chain forward"):]
	if p, s := strings.Index(fwd, "synproxy mss"), strings.Index(fwd, "ct state established,related counter accept"); p < 0 || s < 0 || p > s {
		t.Errorf("the proxy does not come before the stateful lines:\n%s", fwd)
	}
	if !strings.Contains(text, "chain untracked {\n\t\ttype filter hook prerouting priority raw;") {
		t.Errorf("no raw chain:\n%s", text)
	}

	for name, r := range map[string]*model.FilterRule{
		"drop":            {Action: "drop", Protocol: "tcp", Services: model.LiteralMatches("443"), ToAddresses: model.LiteralMatches("192.0.2.10")},
		"udp":             {Action: "accept", Protocol: "udp", Services: model.LiteralMatches("443"), ToAddresses: model.LiteralMatches("192.0.2.10")},
		"no ports":        {Action: "accept", Protocol: "tcp", ToAddresses: model.LiteralMatches("192.0.2.10")},
		"no destinations": {Action: "accept", Protocol: "tcp", Services: model.LiteralMatches("443")},
	} {
		g := base(t)
		r.Meta, r.Enabled, r.SynProxy = meta(91, "bad"), true, true
		g.add(r)
		if _, err := Build(g.store.Current(), opts()); err == nil || !strings.Contains(err.Error(), "SYN proxy") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestCaptivePortal: the devices of a portal's zones reach DHCP, DNS and
// the portal, the walled garden after established connections and nothing
// else until they are in its set; their web requests go to the portal.
func TestCaptivePortal(t *testing.T) {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(95, "default"), AllowEstablished: true},
		&model.Alias{Meta: meta(96, "garden"), Type: "network", Entries: []string{"198.51.100.0/24"}},
		&model.CaptivePortal{Meta: meta(97, "guests"), Enabled: true, Zones: []model.Ref[model.Zone]{zone(lan)},
			Methods: []string{"vouchers"}, Garden: []model.ObjRef{model.ObjRef{ID: alias(96).ID}}})
	opt := opts()
	opt.Elements = map[string][]string{id(97): {"10.0.0.5", "2001:db8::5"}}
	frags, err := Build(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	text := Assemble(frags, nil)
	for _, want := range []string{
		"tcp dport { 53, 8008, 8009 } counter accept",
		"ip daddr { 198.51.100.0/24 } counter accept comment \"captive_portal:" + id(97) + ":garden\"",
		"ip saddr != @pt4_guests_000000 counter reject with icmpx admin-prohibited",
		"ip6 saddr != @pt6_guests_000000 counter reject",
		"ip saddr != @pt4_guests_000000 tcp dport 80 counter redirect to :8008",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
	if d := frags.Dynamic["pt4_guests_000000"]; len(d) != 1 || d[0] != "10.0.0.5" || frags.Dynamic["pt6_guests_000000"][0] != "2001:db8::5" {
		t.Errorf("signed-in devices: %v", frags.Dynamic)
	}
	fwd := text[strings.Index(text, "chain forward"):]
	if a, b := strings.Index(fwd, "ct state established"), strings.Index(fwd, "captive_portal:"+id(97)+"\""); a < 0 || b < 0 || a > b {
		t.Errorf("the portal's guard is not after established connections:\n%s", fwd)
	}
	// Sign-in by the terms needs the terms.
	g := base(t)
	g.add(&model.FirewallPolicy{Meta: meta(95, "default")}, &model.CaptivePortal{Meta: meta(97, "guests"), Enabled: true,
		Zones: []model.Ref[model.Zone]{zone(lan)}, Methods: []string{"terms"}})
	if _, err := Build(g.store.Current(), opts()); err == nil || !strings.Contains(err.Error(), "needs the terms") {
		t.Errorf("terms without terms: %v", err)
	}
}

// TestNATRuleOnAnInterface: a NAT rule that names an interface matches its
// device, besides its zone.
func TestNATRuleOnAnInterface(t *testing.T) {
	f := full(t)
	f.add(&model.NATRule{Meta: meta(65, "out-wan0"), Enabled: true, Sequence: 60, Type: "masquerade", Zone: zone(wan),
		Interface: model.Ref[model.Interface]{ID: "wan0"}, Protocol: "any", SourceNets: []string{"10.9.0.0/24"}})
	out := f.render(opts())
	if !strings.Contains(out, `oifname @z_wan_000000 oifname "wan0" ip saddr { 10.9.0.0/24 } counter masquerade`) {
		t.Errorf("the masquerade does not match wan0:\n%s", out)
	}
}

// TestHostsAndServicesInRules: a rule over hosts and services renders a
// line per protocol of its services, a host with a DNS name is a named set
// filled at run time, and a service bound to hosts adds them as the
// destination.
func TestHostsAndServicesInRules(t *testing.T) {
	frags, err := objectsFixture(t)
	if err != nil {
		t.Fatal(err)
	}
	out := Assemble(frags, nil)
	rule := id(126)
	for _, want := range []string{
		`ip daddr { 10.0.0.10, 10.0.0.20-10.0.0.21 } tcp dport { 445, 53 } counter accept comment "` + rule + `"`,
		`ip daddr { 10.0.0.10, 10.0.0.20-10.0.0.21 } udp dport { 53 } counter accept comment "` + rule + `"`,
		`ip daddr @h4_mirror_000000 tcp dport { 445, 53 }`,
		`ip6 daddr @h6_mirror_000000 udp dport { 53 }`,
		`ip daddr { 10.0.0.10, 10.0.0.20-10.0.0.21 } tcp dport { 8443 } counter accept comment "` + id(127) + `"`,
		"set h4_mirror_000000",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if d := frags.Dynamic["h4_mirror_000000"]; len(d) != 1 || d[0] != "198.51.100.7" {
		t.Errorf("the name's addresses: %v", frags.Dynamic)
	}
	// The bound service has no IPv6 address: no IPv6 line.
	if strings.Contains(out, `ip6 daddr { } tcp dport { 8443 }`) || strings.Count(out, `"`+id(127)+`"`) != 1 {
		t.Errorf("the bound service's lines:\n%s", out)
	}
}

// objectsFixture is the golden site with hosts, services and their groups
// in two rules, and the addresses its DNS-named host resolves to.
func objectsFixture(t *testing.T) (Fragments, error) {
	f := full(t)
	g := func(n int, name string) model.Meta { return meta(n, name) }
	f.add(
		&model.Host{Meta: g(120, "nas"), Addresses: []string{"10.0.0.10", "10.0.0.20-10.0.0.21"}},
		&model.Host{Meta: g(121, "mirror"), FQDNs: []string{"mirror.example.org"}},
		&model.HostGroup{Meta: g(122, "servers"), Members: []model.ObjRef{{ID: id(120)}, {ID: id(121)}}},
		&model.Service{Meta: g(123, "smb"), Protocol: "tcp", Ports: []string{"445"}},
		&model.Service{Meta: g(124, "web-on-nas"), Protocol: "tcp", Ports: []string{"8443"}, Hosts: []model.ObjRef{{ID: id(120)}}},
		&model.ServiceGroup{Meta: g(125, "files"), Members: []model.ObjRef{{ID: id(123)}}, Catalog: []string{"DNS"}},
		&model.FilterRule{Meta: g(126, "to-servers"), Enabled: true, Sequence: 90, Action: "accept", Protocol: "any",
			ToAddresses: model.RefMatches(id(122)), Services: model.RefMatches(id(125))},
		&model.FilterRule{Meta: g(127, "web-on-nas"), Enabled: true, Sequence: 91, Action: "accept", Protocol: "any",
			Services: model.RefMatches(id(124))},
	)
	opt := opts()
	opt.Elements = map[string][]string{id(121): {"198.51.100.7", "2001:db8::7"}}
	return Build(f.store.Current(), opt)
}

func TestRangePrefixes(t *testing.T) {
	for in, want := range map[string]string{
		"10.0.0.0-10.0.0.255":       "[10.0.0.0/24]",
		"10.0.0.10-10.0.0.20":       "[10.0.0.10/31 10.0.0.12/30 10.0.0.16/30 10.0.0.20/32]",
		"10.0.0.5":                  "[10.0.0.5]",
		"2001:db8::-2001:db8::ffff": "[2001:db8::/112]",
		"10.0.0.255-10.0.1.0":       "[10.0.0.255/32 10.0.1.0/32]",
	} {
		if got := fmt.Sprint(RangePrefixes(in)); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

// TestGoldenSiteAfterTheAliasMigration: the golden site's aliases of
// addresses and ports move into hosts and services; every rule still
// renders, and still to the addresses and ports it had.
func TestGoldenSiteAfterTheAliasMigration(t *testing.T) {
	f := full(t)
	before := f.render(opts())
	if _, err := f.store.MigrateAddressAliases(context.Background()); err != nil {
		t.Fatal(err)
	}
	after := f.render(opts())
	for _, l := range ParseListing(before).Lines {
		if uuidLike(l.Comment) && !strings.Contains(after, `"`+l.Comment+`"`) {
			t.Errorf("rule %s no longer renders", l.Comment)
		}
	}
	for _, want := range []string{"192.0.2.10", "2001:db8::10", "10.20.0.0/16", "8443"} {
		if strings.Contains(before, want) != strings.Contains(after, want) {
			t.Errorf("%s: before %v, after %v", want, strings.Contains(before, want), strings.Contains(after, want))
		}
	}
}

func uuidLike(s string) bool { return len(s) == 36 && s[8] == '-' }

// TestNegatedMatches: a "not" entry is a condition on every line of its
// family; a line without an address term of its own is pinned to its
// family so it cannot let the other family past; a negated object
// expands to its addresses.
func TestNegatedMatches(t *testing.T) {
	text := negationFixture(t)
	lines := func(id string) []string {
		var out []string
		for _, l := range strings.Split(text, "\n") {
			if strings.Contains(l, `comment "`+id+`"`) {
				out = append(out, strings.TrimSpace(l))
			}
		}
		return out
	}
	notLab := lines(id(81))
	if len(notLab) != 2 || !strings.Contains(notLab[0], "ip saddr != { 10.9.0.0/16 }") || !strings.Contains(notLab[1], "meta nfproto ipv6") ||
		strings.Contains(notLab[1], "saddr") {
		t.Errorf("only a not entry: one IPv4 line with the condition, one IPv6 line pinned to its family:\n%s", strings.Join(notLab, "\n"))
	}
	lan := lines(id(82))
	if len(lan) != 1 || !strings.Contains(lan[0], "ip saddr { 10.0.0.0/16 }") || !strings.Contains(lan[0], "ip saddr != { 10.0.9.0/24 }") ||
		!strings.Contains(lan[0], "ip daddr != { 192.0.2.10 }") {
		t.Errorf("a network but not a part of it nor a destination:\n%s", strings.Join(lan, "\n"))
	}
}

// negationFixture renders rules with "not" entries (TestNegatedMatches,
// TestNegatedRulesLoadIntoAKernel).
func negationFixture(t *testing.T) string {
	t.Helper()
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(79, "default"), AllowEstablished: true},
		&model.Alias{Meta: meta(80, "printers"), Type: "network", Entries: []string{"10.0.9.0/24", "2001:db8:9::/48"}},
		// Only a "not" entry: everything but 10.9.0.0/16.
		&model.FilterRule{Meta: meta(81, "not-lab"), Enabled: true, Action: "accept", Protocol: "tcp",
			FromAddresses: []model.Match{{Literal: "10.9.0.0/16", Negate: true}}, Services: model.LiteralMatches("443")},
		// A network but not a part of it, and not an object.
		&model.FilterRule{Meta: meta(82, "lan-not-printers"), Enabled: true, Action: "drop", Protocol: "any",
			FromAddresses: append(model.LiteralMatches("10.0.0.0/16"), model.Match{Ref: alias(80).ID, Negate: true}),
			ToAddresses:   []model.Match{{Literal: "192.0.2.10", Negate: true}}})
	frags, err := Build(f.store.Current(), opts())
	if err != nil {
		t.Fatal(err)
	}
	return Assemble(frags, nil)
}

// A temporary rule stops matching at its end (ADR O7): rendered before,
// left out after; a rule without an end is always rendered.
func TestTemporaryRuleEnds(t *testing.T) {
	end := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(90, "default"), AllowEstablished: true},
		&model.FilterRule{Meta: meta(91, "vendor-access"), Enabled: true, Action: "accept", Protocol: "tcp",
			Services: model.LiteralMatches("22"), EndsAt: &end},
		&model.FilterRule{Meta: meta(92, "always"), Enabled: true, Action: "accept", Protocol: "tcp",
			Services: model.LiteralMatches("443")})
	render := func(now time.Time) string {
		o := opts()
		o.Now = now
		frags, err := Build(f.store.Current(), o)
		if err != nil {
			t.Fatal(err)
		}
		return Assemble(frags, nil)
	}
	before, after := render(end.Add(-time.Minute)), render(end)
	if !strings.Contains(before, `comment "`+id(91)+`"`) || !strings.Contains(before, `comment "`+id(92)+`"`) {
		t.Fatal("before its end the temporary rule is rendered")
	}
	if strings.Contains(after, `comment "`+id(91)+`"`) || !strings.Contains(after, `comment "`+id(92)+`"`) {
		t.Fatal("at its end the temporary rule is left out, the other stays")
	}
}

// TestReflectionLeavesOutTheVirtualAddresses: on an HA pair a reflection
// without a destination leaves out the pair's virtual addresses inside
// (ADR 0035, DD4), but not one on the forward's own line.
func TestReflectionLeavesOutTheVirtualAddresses(t *testing.T) {
	f := base(t)
	f.add(&model.Interface{Meta: func() model.Meta { m := meta(969, "lan9"); m.Scope = model.NodeScope(id(node)); return m }(),
		Device: "lan9", Zone: zone(lan), Addresses: []string{"10.66.80.2/24"}, Enabled: true})
	r := &renderer{st: f.store.Current(), opt: opts(), vips: []string{"10.66.80.1/24", "203.0.113.1/24", "fd66::1/64"}}
	n := &model.NATRule{Zone: zone(wan), TranslateTo: "10.66.81.11"}
	if got := r.ownInsideAddrs(n); got != "ip daddr != { 10.66.80.1, 10.66.80.2, 203.0.113.1 }" {
		t.Fatalf("%q", got)
	}
	// A virtual address in the network of the forward's own interface is
	// its own address and stays.
	f.add(&model.Interface{Meta: func() model.Meta { m := meta(970, "wan9"); m.Scope = model.NodeScope(id(node)); return m }(),
		Device: "wan9", Zone: zone(wan), Addresses: []string{"203.0.113.2/24"}, Enabled: true})
	r.st = f.store.Current()
	if got := r.ownInsideAddrs(n); got != "ip daddr != { 10.66.80.1, 10.66.80.2 }" {
		t.Fatalf("%q", got)
	}
}

// A network resource with more targets (ADR 0041): hosts, a host group,
// an alias and typed networks open together, for the peers allowed; a
// target that follows DNS names stays its run-time set.
func TestAccessResourceTargets(t *testing.T) {
	f := base(t)
	user := model.Ref[model.User]{ID: id(71)}
	tun := model.Ref[model.WGTunnel]{ID: id(24)}
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.User{Meta: meta(71, "alice"), Username: "alice", Source: "host"},
		&model.WGPeer{Meta: meta(80, "alice-laptop"), Enabled: true, Tunnel: tun, PublicKey: strings.Repeat("A", 42) + "A=", AllowedIPs: []string{"10.8.0.2/32", "fd08::2/128"}, User: user},
		&model.Host{Meta: meta(60, "db1"), Addresses: []string{"10.60.0.5"}},
		&model.Host{Meta: meta(61, "db2"), Addresses: []string{"10.60.0.6", "2001:db8:60::6"}},
		&model.HostGroup{Meta: meta(62, "dbs"), Members: []model.ObjRef{{ID: id(61)}}},
		&model.Alias{Meta: meta(63, "backup-nets"), Type: "network", Entries: []string{"10.62.0.0/24"}},
		&model.Host{Meta: meta(64, "dyn"), FQDNs: []string{"pg.corp.example"}},
		&model.AccessResource{Meta: meta(90, "data-tier"), Type: "network", Protocol: "tcp", Ports: "5432",
			Targets: []model.Match{{Ref: id(60)}, {Ref: id(62)}, {Ref: id(63)}, {Ref: id(64)}, {Literal: "10.61.0.0/24"}}},
		&model.AccessPolicy{Meta: meta(95, "data-for-alice"), Resource: model.Ref[model.AccessResource]{ID: id(90)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{user}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
	)
	out := f.render(opts())
	var got []string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, `comment "`+id(95)+`"`) {
			got = append(got, strings.TrimSpace(l))
		}
	}
	c := ` meta l4proto tcp th dport { 5432 } counter accept comment "` + id(95) + `"`
	want := []string{
		`iifname "wg0" ip saddr { 10.8.0.2 } ip daddr @h4_dyn_000000` + c,
		`iifname "wg0" ip saddr { 10.8.0.2 } ip daddr { 10.60.0.5, 10.60.0.6, 10.61.0.0/24, 10.62.0.0/24 }` + c,
		`iifname "wg0" ip6 saddr { fd08::2 } ip6 daddr @h6_dyn_000000` + c,
		`iifname "wg0" ip6 saddr { fd08::2 } ip6 daddr { 2001:db8:60::6 }` + c,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rules:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Access used from zones (ADR 0041): the devices tied to the people now
// (their identity set) arriving from the policy's zones, in place of
// their WireGuard peers; a grant uses its policy's zones; a policy without
// zones stays VPN only. The engine fills the sets.
func TestAccessUsedFromZones(t *testing.T) {
	f := base(t)
	user := func(n int) model.Ref[model.User] { return model.Ref[model.User]{ID: id(n)} }
	tun := model.Ref[model.WGTunnel]{ID: id(24)}
	ends := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.Group{Meta: meta(70, "dba")},
		&model.User{Meta: meta(71, "alice"), Username: "alice", Source: "host"},
		&model.User{Meta: meta(72, "bob"), Username: "bob", Source: "host"},
		&model.WGPeer{Meta: meta(80, "alice-laptop"), Enabled: true, Tunnel: tun, PublicKey: strings.Repeat("A", 42) + "A=", AllowedIPs: []string{"10.8.0.2/32"}, User: user(71)},
		&model.AccessResource{Meta: meta(90, "db"), Type: "network", Target: "10.50.0.10", Protocol: "tcp", Ports: "5432"},
		&model.AccessResource{Meta: meta(91, "vault"), Type: "ssh", Target: "10.50.0.99", Protocol: "tcp", Ports: "22"},
		&model.AccessPolicy{Meta: meta(95, "db-from-lan"), Resource: model.Ref[model.AccessResource]{ID: id(90)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{user(71)}, Groups: []model.Ref[model.Group]{{ID: id(70)}}}, {Type: model.StepFrom, Zones: []model.Ref[model.Zone]{zone(lan)}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		&model.AccessPolicy{Meta: meta(96, "vault-approved"), Resource: model.Ref[model.AccessResource]{ID: id(91)}, Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepFrom, Zones: []model.Ref[model.Zone]{zone(lan), zone(vpn)}}, {Type: model.StepApproval}, {Type: model.StepGrant, MaxDuration: "1h"}}},
		&model.AccessGrant{Meta: meta(99, "vault-bob"), Resource: model.Ref[model.AccessResource]{ID: id(91)}, User: user(72), Policy: model.Ref[model.AccessPolicy]{ID: id(96)},
			Ends: &ends, ApprovedBy: "dave"},
	)
	out := f.render(opts())
	lines := func(n int) []string {
		var got []string
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, `comment "`+id(n)+`"`) {
				got = append(got, strings.TrimSpace(l))
			}
		}
		return got
	}
	p4, p6 := idNames(identityKey([]model.ObjRef{{ID: id(71)}, {ID: id(70)}}))
	want95 := []string{
		`iifname @` + ident("z", &model.Meta{ID: id(lan), Name: "lan"}) + ` ip saddr @` + p4 + ` ip daddr 10.50.0.10 meta l4proto tcp th dport { 5432 } counter accept comment "` + id(95) + `"`,
	}
	_ = p6 // an IPv4 target: no IPv6 rule
	if got := lines(95); strings.Join(got, "\n") != strings.Join(want95, "\n") {
		t.Errorf("policy from lan:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want95, "\n"))
	}
	b4, _ := idNames(identityKey([]model.ObjRef{{ID: id(72)}}))
	want99 := `iifname { "lan0", "lan1", "wg0" } ip saddr @` + b4 + ` ip daddr 10.50.0.99 meta l4proto tcp th dport { 22 } counter accept comment "` + id(99) + `"`
	if got := lines(99); len(got) != 1 || got[0] != want99 {
		t.Errorf("grant from its policy's zones:\n%s\nwant\n%s", strings.Join(got, "\n"), want99)
	}
	// The sets are declared, and the engine is told what fills them.
	for _, n := range []string{p4, b4} {
		if !strings.Contains(out, "set "+n+" {") {
			t.Errorf("set %s is not declared", n)
		}
	}
	sels := IdentitySelections(f.store.Current(), id(site), id(node))
	if s := sels[identityKey([]model.ObjRef{{ID: id(72)}})]; len(s.Users) != 1 || s.Users[0] != id(72) {
		t.Errorf("the grant's selection: %+v", s)
	}
	if s := sels[identityKey([]model.ObjRef{{ID: id(71)}, {ID: id(70)}})]; len(s.Users) != 1 || len(s.Groups) != 1 {
		t.Errorf("the policy's selection: %+v", s)
	}
}

// A bridge whose ports the filter sees (ADR 0041): neighbour and router
// discovery between its hosts passes, ahead of the rules; a bridge without
// it adds nothing.
func TestBridgeFilterPorts(t *testing.T) {
	f := base(t)
	nodeScope := func(n int, name string) model.Meta { m := meta(n, name); m.Scope = model.NodeScope(id(node)); return m }
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.Bridge{Meta: nodeScope(60, "br-lan"), Enabled: true, Device: "br-lan", FilterPorts: true},
		&model.Bridge{Meta: nodeScope(61, "br-lab"), Enabled: true, Device: "br-lab"},
	)
	out := f.render(opts())
	fwd := out[strings.Index(out, "chain forward"):]
	want := `iifname "br-lan" oifname "br-lan" icmpv6 type { nd-router-solicit, nd-router-advert, nd-neighbor-solicit, nd-neighbor-advert } counter accept comment "bridge:` + id(60) + `:neighbour-discovery"`
	if !strings.Contains(fwd, want) {
		t.Errorf("missing in forward: %s", want)
	}
	if strings.Contains(out, "br-lab") {
		t.Errorf("a bridge without filtering renders a rule")
	}
}

// TCP of a connected local socket that tracking does not know (a session
// older than the first policy, or one conntrackd flushed) is accepted on
// the input chain just before invalid packets are dropped; forwarded
// traffic gets no such exception.
func TestUntrackedLocalSessionsAreAccepted(t *testing.T) {
	out := full(t).render(opts())
	input := out[strings.Index(out, "chain input {"):]
	input = input[:strings.Index(input, "\n\t}")]
	local := strings.Index(input, localSessionLine)
	invalid := strings.Index(input, `"defaults:invalid"`)
	if local < 0 || invalid < 0 || local > invalid {
		t.Errorf("input chain: the local-session accept must come right before the invalid drop:\n%s", input)
	}
	forward := out[strings.Index(out, "chain forward {"):]
	forward = forward[:strings.Index(forward, "\n\t}")]
	if strings.Contains(forward, "socket wildcard") {
		t.Errorf("forward chain accepts by local socket:\n%s", forward)
	}
}
