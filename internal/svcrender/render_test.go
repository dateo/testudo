package svcrender

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

func id(n int) string                    { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
func meta(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }

const site, fw1, fw2 = 1, 2, 3

func atSite(m model.Meta) model.Meta { m.Scope = model.SiteScope(id(site)); return m }
func atNode(m model.Meta, n int) model.Meta {
	m.Scope = model.NodeScope(id(n))
	return m
}

// lan is a site with two nodes, each with a LAN interface in the model,
// and every service on the LAN.
func lan(t testing.TB, extra ...model.Entity) *confstore.State {
	t.Helper()
	return lanWith(t, nil, nil, extra...)
}

// lanWith is lan with first created before its objects, and its objects
// changed by change.
func lanWith(t testing.TB, first []model.Entity, change func([]model.Entity), extra ...model.Entity) *confstore.State {
	t.Helper()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	at := model.Ref[model.Site]{ID: id(site)}
	objs := []model.Entity{
		&model.Site{Meta: meta(site, "hq")},
		&model.ClusterNode{Meta: meta(fw1, "fw1"), Site: at, Hostname: "fw1", Address: "10.255.0.1", SyncAddress: "10.9.9.1"},
		&model.ClusterNode{Meta: meta(fw2, "fw2"), Site: at, Hostname: "fw2", Address: "10.255.0.2", SyncAddress: "10.9.9.2"},
		&model.Interface{Meta: atNode(meta(10, "fw1-lan"), fw1), Device: "lan", Enabled: true, Addresses: []string{"192.168.1.2/24", "2001:db8:1::2/64"}},
		&model.Interface{Meta: atNode(meta(11, "fw2-lan"), fw2), Device: "lan", Enabled: true, Addresses: []string{"192.168.1.3/24", "2001:db8:1::3/64"}},
		&model.DNSResolver{Meta: atSite(meta(20, "resolver")), Enabled: true, Interfaces: model.IfaceNames("lan"), Mode: "recursive", DNSSEC: true,
			DomainForwards: []model.DomainForward{{Domain: "corp.example", Servers: []string{"10.20.0.53"}}}},
		&model.NTPService{Meta: atSite(meta(21, "ntp")), Enabled: true, Interfaces: model.IfaceNames("lan"), Pools: []string{"2.debian.pool.ntp.org"}},
		&model.DHCPScope{Meta: atSite(meta(30, "lan4")), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan"}, Subnet: "192.168.1.0/24",
			Pools: []string{"192.168.1.100-192.168.1.199"}, RegisterDNS: true,
			Reservations: []model.DHCPReservation{{MAC: "52:54:00:AA:00:01", Address: "192.168.1.10", Hostname: "nas"}}},
		&model.DHCPScope{Meta: atSite(meta(31, "lan6")), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan"}, Subnet: "2001:db8:1::/64",
			Pools: []string{"2001:db8:1::1000-2001:db8:1::1fff"}},
		&model.RouterAdvert{Meta: atSite(meta(32, "lan-ra")), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan"}, Mode: "stateless"},
		&model.DNSRecord{Meta: meta(40, "printer"), Host: "printer.home.arpa", Type: "A", Value: "192.168.1.40"},
	}
	if change != nil {
		change(objs)
	}
	objs = append(first, objs...)
	for _, e := range append(objs, extra...) {
		if _, err := s.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	return s.Current()
}

// The resolver writes its answers to the dnstap socket when there is one.
func TestUnboundDNSTap(t *testing.T) {
	st := lan(t)
	res, err := Render(st, Options{SiteID: id(site), NodeID: id(fw1), Dir: "/var/lib/testudo/services", RunDir: "/run/testudo-svc", DNSTap: "/run/testudo-svc/dnstap.sock"})
	if err != nil {
		t.Fatal(err)
	}
	contains(t, "unbound.conf", res.Files[UnboundConf], "dnstap:\n  dnstap-enable: yes", `dnstap-socket-path: "/run/testudo-svc/dnstap.sock"`, "dnstap-log-client-response-messages: yes")
	if strings.Contains(render(t, st, fw1).Files[UnboundConf], "dnstap") {
		t.Error("dnstap without a socket")
	}
}

func render(t testing.TB, st *confstore.State, node int) Result {
	t.Helper()
	res, err := Render(st, Options{SiteID: id(site), NodeID: id(node), Dir: "/var/lib/testudo/services", RunDir: "/run/testudo-svc",
		HooksDir: "/usr/lib/x86_64-linux-gnu/kea/hooks"})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func contains(t *testing.T, what, text string, want ...string) {
	t.Helper()
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	for _, w := range want {
		if !strings.Contains(text, w) && !strings.Contains(flat(text), flat(w)) {
			t.Errorf("%s lacks %q:\n%s", what, w, text)
		}
	}
}

func TestEveryServiceOnTheLAN(t *testing.T) {
	res := render(t, lan(t), fw1)
	if got := strings.Join(res.Daemons, ","); got != "unbound,chronyd,kea-dhcp4,kea-dhcp6,radvd" {
		t.Errorf("daemons: %s", got)
	}
	o := res.Open
	if fmt.Sprint(o.DHCP4, o.DHCP6, o.DNS, o.NTP) != "[lan] [lan] [lan] [lan]" || o.HA != nil {
		t.Errorf("openings: %+v", o)
	}

	var kea4 struct{ Dhcp4 map[string]any }
	if err := json.Unmarshal([]byte(res.Files[Kea4Conf]), &kea4); err != nil {
		t.Fatal(err)
	}
	k4 := res.Files[Kea4Conf]
	contains(t, "kea-dhcp4.conf", k4,
		`"pool": "192.168.1.100 - 192.168.1.199"`,
		// Defaults point at this node: gateway, resolver and NTP.
		`"data": "192.168.1.2", "name": "routers"`,
		`"name": "domain-name-servers"`, `"name": "ntp-servers"`, `"data": "home.arpa"`,
		`"hw-address": "52:54:00:aa:00:01"`, `"hostname": "nas.home.arpa"`,
		`"ddns-send-updates": true`, `"ddns-qualifying-suffix": "home.arpa."`, `"enable-updates": true`,
		`"dhcp-socket-type": "raw"`, `libdhcp_lease_cmds.so`, `/var/lib/testudo/services/kea-leases4.csv`, `/run/testudo-svc/kea/kea4.sock`)
	if strings.Contains(k4, "libdhcp_ha.so") {
		t.Error("a single node renders HA")
	}
	contains(t, "kea-dhcp6.conf", res.Files[Kea6Conf], `"pool": "2001:db8:1::1000 - 2001:db8:1::1fff"`, `"name": "dns-servers"`,
		`"data": "2001:db8:1::2"`, `"type": "EN"`, `"preferred-lifetime": 2700`)

	u := res.Files[UnboundConf]
	contains(t, "unbound.conf", u, `interface: 192.168.1.2`, `interface-action: 2001:db8:1::2 allow`,
		// The node's own lookups go to 127.0.0.1 (engine.Resolver).
		`interface: 127.0.0.1`, `interface-action: 127.0.0.1 allow`,
		`module-config: "validator iterator"`, `local-zone: "home.arpa." static`,
		`local-data: 'nas.home.arpa. 3600 IN A 192.168.1.10'`, `local-data: '10.1.168.192.in-addr.arpa. 3600 IN PTR nas.home.arpa.'`,
		`local-data: 'printer.home.arpa. 3600 IN A 192.168.1.40'`,
		`private-domain: "corp.example."`, `domain-insecure: "corp.example."`, `local-zone: "corp.example." transparent`, "forward-zone:\n  name: \"corp.example.\"\n  forward-addr: 10.20.0.53",
		`include: "/run/testudo-svc/dns-leases.conf"`, `control-interface: "/run/testudo-svc/unbound.ctl"`)
	if strings.Contains(u, `name: "."`) {
		t.Error("a recursive resolver forwards everything")
	}

	contains(t, "chrony.conf", res.Files[ChronyConf], "pool 2.debian.pool.ntp.org iburst", "allow 192.168.1.0/24", "allow 2001:db8:1::/64", "rtcsync", "bindcmdaddress /")
	contains(t, "radvd.conf", res.Files[RadvdConf], "interface lan {", "AdvManagedFlag off;", "AdvOtherConfigFlag on;",
		"prefix 2001:db8:1::/64 {", "AdvAutonomous on;", "RDNSS 2001:db8:1::2 {", "DNSSL home.arpa {")
	if got := strings.Join(res.StaticNames, ","); got != "nas.home.arpa,printer.home.arpa" {
		t.Errorf("static names: %s", got)
	}
	if len(res.Scopes) != 2 || !res.Scopes[0].Register || res.Scopes[0].Domain != "home.arpa" || res.Scopes[1].Register {
		t.Errorf("scopes: %+v", res.Scopes)
	}
}

func TestForwardingOverTLS(t *testing.T) {
	st := lan(t)
	// Override the site's resolver on fw1 only.
	r := &model.DNSResolver{Meta: atNode(meta(22, "fw1-resolver"), fw1), Enabled: true, Interfaces: model.IfaceNames("lan"), Mode: "forward", TLS: true,
		Upstreams: []string{"9.9.9.9#dns.quad9.net", "149.112.112.112@853#dns.quad9.net"}}
	st2 := lan(t, r)
	_ = st
	u := render(t, st2, fw1).Files[UnboundConf]
	contains(t, "unbound.conf", u, "forward-zone:\n  name: \".\"", "forward-addr: 9.9.9.9@853#dns.quad9.net",
		"forward-addr: 149.112.112.112@853#dns.quad9.net", "forward-tls-upstream: yes", `module-config: "iterator"`, "tls-cert-bundle")
	// fw2 keeps the site's resolver.
	if strings.Contains(render(t, st2, fw2).Files[UnboundConf], "forward-tls-upstream") {
		t.Error("the node override reached the other node")
	}
}

// TestPairSharesLeases: on an HA pair both Kea servers run hot-standby over
// the sync link, and clients are pointed at the virtual address.
func TestPairSharesLeases(t *testing.T) {
	pair := &model.HAPair{Meta: atSite(meta(50, "edge")), Enabled: true, SyncInterface: model.Ref[model.Interface]{ID: "sync0"},
		Nodes:     []model.Ref[model.ClusterNode]{{ID: id(fw1)}, {ID: id(fw2)}},
		Instances: []model.VRRPInstance{{Interface: model.Ref[model.Interface]{ID: "lan"}, VRID: 7, VirtualIPs: []string{"192.168.1.1/24"}}}}
	st := lan(t, pair)
	a, b := render(t, st, fw1), render(t, st, fw2)
	for name, res := range map[string]Result{"fw1": a, "fw2": b} {
		k4 := res.Files[Kea4Conf]
		contains(t, name+" kea-dhcp4.conf", k4, "libdhcp_ha.so", `"mode": "hot-standby"`, `"this-server-name": "`+name+`"`,
			`"url": "http://10.9.9.1:8000/"`, `"role": "primary"`, `"url": "http://10.9.9.2:8000/"`, `"role": "standby"`,
			`"http-dedicated-listener": true`, `"enable-multi-threading": true`,
			// The gateway and the resolver are the pair's virtual address.
			`"data": "192.168.1.1"`)
		if res.Open.HA == nil || res.Open.HA.Interface != "sync0" || fmt.Sprint(res.Open.HA.Ports) != "[8000 8001]" {
			t.Errorf("%s HA opening: %+v", name, res.Open.HA)
		}
		contains(t, name+" unbound.conf", res.Files[UnboundConf], "interface: 192.168.1.1\n", "ip-freebind: yes")
	}
	if a.Open.HA.Peer != "10.9.9.2" || b.Open.HA.Peer != "10.9.9.1" {
		t.Errorf("peers: %s %s", a.Open.HA.Peer, b.Open.HA.Peer)
	}
	// A scope on one node only cannot be half of a pair.
	solo := &model.DHCPScope{Meta: atNode(meta(33, "solo"), fw1), Enabled: true, Interface: model.Ref[model.Interface]{ID: "guest"}, Subnet: "192.168.9.0/24", Router: "192.168.9.1"}
	_, err := Render(lan(t, pair, solo), Options{SiteID: id(site), NodeID: id(fw1), Dir: "/d", RunDir: "/r", HooksDir: "/h"})
	if err == nil || !strings.Contains(err.Error(), "put the scope at the site") {
		t.Errorf("node-only scope on a pair: %v", err)
	}
}

func TestNothingConfiguredRunsNothing(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	res, err := Render(s.Current(), Options{SiteID: id(site), NodeID: id(fw1)})
	if err != nil || res.Enabled() || len(res.Files) != 0 {
		t.Fatalf("empty model: %+v %v", res, err)
	}
}

func TestReverseNames(t *testing.T) {
	if got := PTRName(net.ParseIP("192.168.1.10")); got != "10.1.168.192.in-addr.arpa." {
		t.Error(got)
	}
	if got := PTRName(net.ParseIP("2001:db8::1")); !strings.HasPrefix(got, "1.0.0.0.") || !strings.HasSuffix(got, "8.b.d.0.1.0.0.2.ip6.arpa.") {
		t.Error(got)
	}
}

// TestRelayToAnotherServer: a relayed interface passes requests from one
// of its own addresses to each server, for the server's family; the
// filter opens DHCP on it and the servers' answers. An interface that a
// scope of the same family serves cannot be relayed, nor one without an
// address of the server's family.
func TestRelayToAnotherServer(t *testing.T) {
	guest := &model.Interface{Meta: atNode(meta(12, "fw1-guest"), fw1), Device: "guest", Enabled: true, Addresses: []string{"10.50.0.1/24"}}
	relay := &model.DHCPRelay{Meta: atSite(meta(50, "to-corp")), Enabled: true, Interfaces: model.IfaceNames("guest"), Servers: []string{"10.20.0.67"}}
	res := render(t, lan(t, guest, relay), fw1)
	conf := res.Files[RelayConf]
	contains(t, "relay", conf, "port=0", "interface=guest", "dhcp-relay=10.50.0.1,10.20.0.67")
	if !strings.Contains(strings.Join(res.Daemons, " "), DaemonRelay) {
		t.Errorf("daemons: %v", res.Daemons)
	}
	if !strings.Contains(strings.Join(res.Open.DHCP4, " "), "guest") || strings.Join(res.Open.RelayFrom, " ") != "10.20.0.67" {
		t.Errorf("openings: %+v", res.Open)
	}

	// The LAN has its own DHCPv4 scope; an IPv6 server for it is fine, an
	// IPv4 one is not. The guest network has no IPv6 address.
	for _, tc := range []struct {
		ifaces, servers []string
		want            string
	}{
		{[]string{"lan"}, []string{"10.20.0.67"}, "served by a DHCP scope"},
		{[]string{"guest"}, []string{"2001:db8:20::67"}, "no address of the family"},
	} {
		bad := &model.DHCPRelay{Meta: atSite(meta(51, "bad")), Enabled: true, Interfaces: model.IfaceNames(tc.ifaces...), Servers: tc.servers}
		_, err := Render(lan(t, guest, bad), Options{SiteID: id(site), NodeID: id(fw1)})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v to %v: %v", tc.ifaces, tc.servers, err)
		}
	}
}

// TestAdvertiseADelegatedPrefix: an interface that gets its prefix from
// the provider has no fixed /64; the router advertisement announces the
// one it has at the time.
func TestAdvertiseADelegatedPrefix(t *testing.T) {
	guest := &model.Interface{Meta: atNode(meta(12, "fw1-guest"), fw1), Device: "guest", Enabled: true, Addresses: []string{"10.50.0.1/24"}}
	pd := &model.DHCPv6Client{Meta: atNode(meta(60, "isp"), fw1), Enabled: true, Interface: model.Ref[model.Interface]{ID: "wan"}, PrefixLength: 56,
		Delegate: []model.PrefixAssignment{{Interface: model.Ref[model.Interface]{ID: "guest"}, SubnetID: 3}}}
	ra := &model.RouterAdvert{Meta: atSite(meta(61, "guest-ra")), Enabled: true, Interface: model.Ref[model.Interface]{ID: "guest"}, Mode: "slaac"}
	res := render(t, lan(t, guest, pd, ra), fw1)
	contains(t, "radvd", res.Files[RadvdConf], "interface guest {", "prefix ::/64 {")
	// Without the delegation the same advertisement has nothing to announce.
	if _, err := Render(lan(t, guest, ra), Options{SiteID: id(site), NodeID: id(fw1)}); err == nil || !strings.Contains(err.Error(), "no /64 prefix on guest") {
		t.Errorf("without a delegation: %v", err)
	}
}

// TestSNMPAgent: SNMPv3 users only, on the interface's address, opened to
// the monitoring networks; a password the parser would misread is refused.
func TestSNMPAgent(t *testing.T) {
	user := &model.SNMPUser{Meta: meta(70, "nms"), Username: "nms", AuthPassword: "auth-secret-1", PrivPassword: "priv-secret-1"}
	agent := &model.SNMPAgent{Meta: atSite(meta(71, "agent")), Enabled: true, Interfaces: model.IfaceNames("lan"), AllowFrom: []string{"192.168.1.0/24"},
		Users: []model.Ref[model.SNMPUser]{{ID: id(70)}}}
	res := render(t, lan(t, user, agent), fw1)
	contains(t, "snmpd", res.Files[SNMPConf], "agentAddress udp:192.168.1.2:161,udp6:[2001:db8:1::2]:161",
		`createUser nms SHA-256 "auth-secret-1" AES "priv-secret-1"`, "rouser nms priv -V all", "exactEngineID 0x80001f8804")
	if strings.Contains(res.Files[SNMPConf], "community") || !Private[SNMPConf] {
		t.Error("a community, or the file is not private")
	}
	if strings.Join(res.Open.SNMP, " ") != "lan" || strings.Join(res.Open.SNMPFrom, " ") != "192.168.1.0/24" {
		t.Errorf("openings: %+v", res.Open)
	}
	contains(t, "snmpd", res.Files[SNMPConf], "[snmp] persistentDir /")
	// On an HA pair each node listens on its own addresses only: the
	// virtual one cannot be bound by the node that does not hold it.
	pair := &model.HAPair{Meta: atSite(meta(50, "edge")), Enabled: true, SyncInterface: model.Ref[model.Interface]{ID: "sync0"},
		Nodes:     []model.Ref[model.ClusterNode]{{ID: id(fw1)}, {ID: id(fw2)}},
		Instances: []model.VRRPInstance{{Interface: model.Ref[model.Interface]{ID: "lan"}, VRID: 7, VirtualIPs: []string{"192.168.1.1/24"}}}}
	for _, node := range []int{fw1, fw2} {
		conf := render(t, lan(t, user, agent, pair), node).Files[SNMPConf]
		if strings.Contains(conf, "192.168.1.1:") || !strings.Contains(conf, "agentAddress udp:192.168.1.") {
			t.Errorf("node %d on a pair: %s", node, strings.SplitN(strings.SplitN(conf, "agentAddress ", 2)[1], "\n", 2)[0])
		}
	}
	bad := &model.SNMPUser{Meta: meta(70, "nms"), Username: "nms", AuthPassword: `auth"secret`, PrivPassword: "priv-secret-1"}
	if _, err := Render(lan(t, bad, agent), Options{SiteID: id(site), NodeID: id(fw1)}); err == nil || !strings.Contains(err.Error(), "quotes") {
		t.Errorf("a password with a quote: %v", err)
	}
}

// TestFiltering: the resolver's filtering is a response policy zone; the
// result names what it blocks, the zone's names are not in it.
func TestFiltering(t *testing.T) {
	r := &model.DNSResolver{Meta: atNode(meta(23, "fw1-resolver"), fw1), Enabled: true, Interfaces: model.IfaceNames("lan"), Mode: "recursive", DNSSEC: true,
		BlockCategories: []string{"malware", "c2", "malware"}, BlockConfidence: 70, AllowDomains: []string{"Good.Example"}}
	res := render(t, lan(t, r), fw1)
	if res.Block == nil || strings.Join(res.Block.Categories, ",") != "c2,malware" || res.Block.Answer != "nxdomain" ||
		res.Block.MinConfidence != 70 || strings.Join(res.Block.Allow, ",") != "good.example" {
		t.Fatalf("block %+v", res.Block)
	}
	u := res.Files[UnboundConf]
	contains(t, "unbound.conf", u, `module-config: "respip validator iterator"`, "rpz:\n  name: \"blocklist.testudo.\"",
		`zonefile: "/run/testudo-svc/blocklist.rpz"`, "rpz-log: yes")
	if strings.Index(u, "rpz:") < strings.Index(u, "include:") || strings.Index(u, "rpz:") > strings.Index(u, "remote-control:") {
		t.Errorf("the rpz clause is not after the server options:\n%s", u)
	}
	// Without categories: no zone, no respip.
	if res := render(t, lan(t), fw1); res.Block != nil || strings.Contains(res.Files[UnboundConf], "rpz") {
		t.Error("filtering without categories")
	}
}

func TestDHCPDefaultsFromNodeSettings(t *testing.T) {
	ns := &model.NodeSettings{Meta: atSite(meta(50, "hq-settings")),
		DNSMode: "custom", DNSServers: []string{"9.9.9.9", "2620:fe::fe"},
		NTPMode: "custom", NTPServers: []string{"nts:time.cloudflare.com", "192.0.2.123"},
		DHCPDefaultDNS: "global", DHCPDefaultNTP: "global", DHCPDefaultDomain: "LAN.example", DHCPDefaultLease: "8h"}
	res := render(t, lan(t, ns), fw1)
	k4, k6 := res.Files[Kea4Conf], res.Files[Kea6Conf]
	contains(t, "kea-dhcp4.conf", k4, `"data": "9.9.9.9", "name": "domain-name-servers"`, `"data": "192.0.2.123", "name": "ntp-servers"`,
		`"data": "lan.example", "name": "domain-name"`, `"valid-lifetime": 28800`, `"hostname": "nas.lan.example"`)
	contains(t, "kea-dhcp6.conf", k6, `"data": "2620:fe::fe", "name": "dns-servers"`, `"valid-lifetime": 28800`)
	// The lease queries Testudo sends every few seconds are no log lines.
	for _, k := range []struct{ fam, conf string }{{"4", k4}, {"6", k6}} {
		var c map[string]map[string]any
		if err := json.Unmarshal([]byte(k.conf), &c); err != nil {
			t.Fatal(err)
		}
		var cmds map[string]any
		for _, l := range c["Dhcp"+k.fam]["loggers"].([]any) {
			if m := l.(map[string]any); m["name"] == "kea-dhcp"+k.fam+".commands" {
				cmds = m
			}
		}
		if cmds == nil || cmds["severity"] != "WARN" {
			t.Errorf("kea-dhcp%s: the commands logger %v", k.fam, cmds)
		}
	}
	if strings.Contains(k6, "sntp-servers") {
		t.Error("a time server without an IPv6 address is handed out over DHCPv6")
	}

	// custom: the list of its own; a scope's own servers still win.
	ns.DHCPDefaultDNS, ns.DHCPDefaultDNSServers, ns.DHCPDefaultLease = "custom", []string{"192.0.2.53"}, ""
	st := lan(t, ns)
	res = render(t, st, fw1)
	contains(t, "kea-dhcp4.conf", res.Files[Kea4Conf], `"data": "192.0.2.53", "name": "domain-name-servers"`, `"valid-lifetime": 3600`)

	// A lease that is no duration fails the render.
	ns.DHCPDefaultLease = "30s"
	if _, err := Render(lan(t, ns), Options{SiteID: id(site), NodeID: id(fw1)}); err == nil || !strings.Contains(err.Error(), "DHCP lease") {
		t.Errorf("a lease of 30s: %v", err)
	}
}

func TestAddressesForDHCP(t *testing.T) {
	in := []string{"127.0.0.53", "192.0.2.1", "192.0.2.1:853", "1.1.1.1#cloudflare-dns.com", "192.0.2.7@5353", "nts:192.0.2.9", "fe80::1", "2001:db8::53", "time.example", "[2001:db8::54]:53"}
	if got := fmt.Sprint(addrsOf(in, false)); got != "[1.1.1.1 192.0.2.1 192.0.2.7 192.0.2.9]" {
		t.Errorf("v4: %s", got)
	}
	if got := fmt.Sprint(addrsOf(in, true)); got != "[2001:db8::53 2001:db8::54]" {
		t.Errorf("v6: %s", got)
	}
}

func TestTimeServiceTakesTheCustomServers(t *testing.T) {
	ns := &model.NodeSettings{Meta: atSite(meta(50, "hq-settings")), NTPMode: "custom", NTPServers: []string{"nts:time.cloudflare.com", "192.0.2.123"}}
	// The site's service names a pool: the settings change nothing.
	contains(t, "chrony.conf", render(t, lan(t, ns), fw1).Files[ChronyConf], "pool 2.debian.pool.ntp.org iburst")
	// A node's own service without upstreams takes them.
	own := &model.NTPService{Meta: atNode(meta(23, "fw1-ntp"), fw1), Enabled: true, Interfaces: model.IfaceNames("lan")}
	c := render(t, lan(t, ns, own), fw1).Files[ChronyConf]
	contains(t, "chrony.conf", c, "server time.cloudflare.com iburst nts", "server 192.0.2.123 iburst\n")
	if strings.Contains(c, "pool ") {
		t.Errorf("the node's service keeps the site's pool:\n%s", c)
	}
}

func TestTimeServiceWithoutAnyUpstream(t *testing.T) {
	// Custom servers at fw2 only: fw1's service has nothing to ask.
	ns := &model.NodeSettings{Meta: atNode(meta(50, "fw2-settings"), fw2), NTPMode: "custom", NTPServers: []string{"192.0.2.123"}}
	own := &model.NTPService{Meta: atNode(meta(23, "fw1-ntp"), fw1), Enabled: true, Interfaces: model.IfaceNames("lan")}
	if _, err := Render(lan(t, ns, own), Options{SiteID: id(site), NodeID: id(fw1)}); err == nil || !strings.Contains(err.Error(), "no custom time servers") {
		t.Errorf("fw1: %v", err)
	}
}

// TestCaptivePortalOption: the scopes in a captive portal's zone tell
// devices where to sign in (RFC 8910), when the portal has a certificate
// of its own for its name; with the local authority's they rely on the
// portal's redirect alone.
func TestCaptivePortalOption(t *testing.T) {
	zone := &model.Zone{Meta: meta(60, "guest"), DefaultAction: "drop"}
	cert := &model.Certificate{Meta: meta(61, "portal-cert"), Source: "acme", Domains: []string{"wifi.example.com"}, Challenge: "http-01", Email: "ops@example.com"}
	inZone := func(objs []model.Entity) {
		for _, o := range objs {
			if i, ok := o.(*model.Interface); ok {
				i.Zone = model.Ref[model.Zone]{ID: zone.ID}
			}
		}
	}
	portal := &model.CaptivePortal{Meta: meta(62, "lobby"), Enabled: true, Zones: []model.Ref[model.Zone]{{ID: zone.ID}}, Methods: []string{"vouchers"},
		Hostname: "wifi.example.com", Certificate: model.Ref[model.Certificate]{ID: cert.ID}}
	res := render(t, lanWith(t, []model.Entity{zone, cert}, inZone, portal), fw1)
	contains(t, "kea-dhcp4.conf", res.Files[Kea4Conf], `"data": "https://wifi.example.com:8009/portal/api", "name": "v4-captive-portal"`)
	contains(t, "kea-dhcp6.conf", res.Files[Kea6Conf], `"data": "https://wifi.example.com:8009/portal/api", "name": "v6-captive-portal"`)

	plain := &model.CaptivePortal{Meta: meta(62, "lobby"), Enabled: true, Zones: []model.Ref[model.Zone]{{ID: zone.ID}}, Methods: []string{"vouchers"}}
	res = render(t, lanWith(t, []model.Entity{zone}, inZone, plain), fw1)
	if strings.Contains(res.Files[Kea4Conf], "captive-portal") {
		t.Error("the local authority's portal is announced: devices would distrust its API")
	}
	res = render(t, lanWith(t, []model.Entity{zone, cert}, nil, portal), fw1)
	if strings.Contains(res.Files[Kea4Conf], "captive-portal") {
		t.Error("a scope outside the portal's zones announces it")
	}
}
