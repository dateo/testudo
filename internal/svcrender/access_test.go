package svcrender

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"

	"github.com/noahzmr/testudo/internal/model"
)

// TestAccessNames: the resolver that answers on a WireGuard tunnel answers
// the names of access resources (docs/decisions/0036-access-by-name.md,
// DA3), to the tunnel's clients only (a view): with the virtual address,
// the IPv6 one only toward an IPv6 target, and a zone of its own per name
// so nothing else of it is asked upstream. A resolver that is not on a
// tunnel answers none of them.
func TestAccessNames(t *testing.T) {
	resources := []model.Entity{
		&model.Host{Meta: meta(70, "db-host"), Addresses: []string{"10.50.0.20", "2001:db8:50::20"}},
		&model.AccessResource{Meta: meta(71, "db"), Type: "network", TargetHost: model.Ref[model.Host]{ID: id(70)},
			Names: []string{"db1.corp.example", "DB.corp.example"}, Protocol: "tcp", Ports: "5432"},
		&model.AccessResource{Meta: meta(72, "git"), Type: "ssh", Target: "10.50.0.30", Names: []string{"git.corp.example"}, Protocol: "tcp", Ports: "22"},
		&model.AccessResource{Meta: meta(73, "legacy"), Type: "network", Target: "10.50.0.40", Names: []string{"legacy.home.arpa"}, Reach: model.ReachDirect, Protocol: "any"},
		&model.AccessResource{Meta: meta(74, "plain"), Type: "network", Target: "10.50.0.50", Protocol: "any"},
	}
	onTunnel := func(objs []model.Entity) {
		for _, e := range objs {
			if d, ok := e.(*model.DNSResolver); ok {
				d.Interfaces = model.IfaceNames("lan", "wg0")
			}
		}
	}
	tunnel := []model.Entity{
		&model.Zone{Meta: meta(80, "vpn"), DefaultAction: "reject"},
		&model.WGTunnel{Meta: atNode(meta(81, "wg0"), fw1), Enabled: true, Device: "wg0", Mode: "road_warrior", ListenPort: 51820,
			Addresses: []string{"10.8.0.1/24"}, PublicKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", Zone: model.Ref[model.Zone]{ID: id(80)}},
	}
	web := []model.Entity{
		&model.Zone{Meta: meta(82, "wan"), DefaultAction: "drop"},
		&model.LBService{Meta: meta(83, "vpn-https"), Enabled: true, Zone: model.Ref[model.Zone]{ID: id(80)}, Port: 443, Protocol: "https", Mode: "proxy"},
		&model.LBService{Meta: meta(84, "wan-https"), Enabled: true, Zone: model.Ref[model.Zone]{ID: id(82)}, Port: 443, Protocol: "https", Mode: "proxy"},
		&model.Certificate{Meta: meta(85, "corp"), Source: "internal_ca", Domains: []string{"*.corp.example"},
			ChainPEM: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n", KeyRef: "cert-corp"},
		&model.AccessResource{Meta: meta(86, "wiki"), Type: "https", Target: "10.50.0.60", Names: []string{"wiki.corp.example"}, Protocol: "tcp", Ports: "8080",
			Listeners: []model.Ref[model.LBService]{{ID: id(83)}, {ID: id(84)}}, Certificate: model.Ref[model.Certificate]{ID: id(85)}},
	}
	tunnel = append(tunnel, web...)
	st := lanWith(t, nil, onTunnel, append(tunnel, resources...)...)
	addrs := func(name string) []string {
		e, _ := st.Get(model.KindAccessResource, id(map[string]int{"db": 71, "git": 72}[name]))
		return e.(*model.AccessResource).VirtualAddresses
	}
	db, git := addrs("db"), addrs("git")
	conf := render(t, st, fw1).Files[UnboundConf]
	contains(t, "unbound.conf", conf,
		// The tunnel's own address, not its device's name: the device does
		// not exist yet when the configuration is checked.
		"interface: 10.8.0.1\n",
		`access-control-view: 10.8.0.0/24 "testudo-access"`,
		"view:\n  name: \"testudo-access\"\n  view-first: yes\n",
		`local-zone: "db1.corp.example." static`,
		`local-zone: "db.corp.example." static`,
		`local-data: 'db1.corp.example. 300 IN A `+db[0]+`'`,
		`local-data: 'db1.corp.example. 300 IN AAAA `+db[1]+`'`,
		`local-data: 'git.corp.example. 300 IN A `+git[0]+`'`,
		`local-zone: "legacy.home.arpa." static`,
		`local-data: 'legacy.home.arpa. 300 IN A 10.50.0.40'`,
		// https: the proxy's address in the tunnel's zone (the tunnel's own),
		// not the WAN listener's, not the backend.
		`local-data: 'wiki.corp.example. 300 IN A 10.8.0.1'`)
	for _, not := range []string{
		"interface: wg0",
		"git.corp.example. 300 IN AAAA", // an IPv4 target: no IPv6 virtual address in DNS
		"10.50.0.50", "10.50.0.20",      // a resource without names; a virtual resource's real address
	} {
		if strings.Contains(conf, not) {
			t.Errorf("unbound.conf has %q", not)
		}
	}
	// Only in the view: the server's own data (the node, the LAN) keeps
	// the real answers.
	if server := conf[:strings.Index(conf, "view:")]; strings.Contains(server, "corp.example. 300") {
		t.Errorf("access names outside the view:\n%s", server)
	}

	// Unbound itself takes it (issue #14): the view, its static zones and
	// access-control-view, beside everything else.
	unboundCheckconf(t, st)

	// Not on a tunnel: no names.
	plain := lanWith(t, nil, nil, append(tunnel, resources...)...)
	if conf := render(t, plain, fw1).Files[UnboundConf]; strings.Contains(conf, "corp.example. 300") || strings.Contains(conf, "view:") {
		t.Errorf("a resolver off the tunnels answers access names:\n%s", conf)
	}
}

// unboundCheckconf renders the node's resolver into a run directory of its
// own and has unbound-checkconf read it; without the tool (no unbound
// installed) it says so and checks nothing.
func unboundCheckconf(t *testing.T, st *confstore.State) {
	t.Helper()
	tool, err := exec.LookPath("unbound-checkconf")
	if err != nil {
		t.Log("unbound-checkconf is not installed: the configuration is not checked by Unbound")
		return
	}
	if _, err := os.Stat(RootKey); err != nil {
		t.Logf("no DNSSEC trust anchor at %s: the configuration is not checked by Unbound", RootKey)
		return
	}
	run := t.TempDir()
	res, err := Render(st, Options{SiteID: id(site), NodeID: id(fw1), Dir: t.TempDir(), RunDir: run, HooksDir: "/usr/lib/x86_64-linux-gnu/kea/hooks"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(run, LeaseNames), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(run, "unbound.conf")
	if err := os.WriteFile(conf, []byte(res.Files[UnboundConf]), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(tool, conf).CombinedOutput(); err != nil {
		t.Fatalf("unbound-checkconf: %v\n%s\n--- unbound.conf\n%s", err, out, res.Files[UnboundConf])
	}
}
