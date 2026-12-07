//go:build linux

package fwstage

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/testnet"
)

// TestNetnsVirtualAddress: a resource reached by a virtual address whose
// target host follows a DNS name (docs/decisions/0036-access-by-name.md,
// DA2) loads into the kernel: the translation for the allowed peer, the
// map the name fills, the drop for the pool; and the pair set of a
// resource that follows lookups (DA5). When the name moves, the map is
// filled again in place and the rules keep their handles.
func TestNetnsVirtualAddress(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	dir := t.TempDir()
	nw := &netops.Writer{AllowWrites: true}
	if !nw.NftAvailable() {
		t.Fatal("nft cannot load rulesets here")
	}
	resolved := []string{"10.50.0.20"}
	stage := &Stage{Runner: nw, ProtectedTCPPorts: []int{22}, Locate: func(*confstore.State) (string, string) { return id(siteN), id(nodeN) }}
	stage.Elements = func(*confstore.State) map[string][]string {
		return map[string][]string{id(60): resolved, fwrender.LookupKey(id(63)): {"10.8.0.2 . 198.51.100.7"}}
	}
	store, err := confstore.Open(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	eng, err := confapply.New(store, confapply.Options{Dir: dir, Window: 700 * time.Millisecond}, stage)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	nodeScope := func(n int, name string) model.Meta {
		m := meta(n, name)
		m.Scope = model.NodeScope(id(nodeN))
		return m
	}
	var ops []confstore.Op
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(siteN, "hq")},
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.0.0.1"},
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.Zone{Meta: meta(41, "vpn"), DefaultAction: "reject"},
		&model.WGTunnel{Meta: nodeScope(42, "wg0"), Enabled: true, Device: "wg0", Mode: "road_warrior", ListenPort: 51820,
			Addresses: []string{"10.8.0.1/24"}, PublicKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", Zone: model.Ref[model.Zone]{ID: id(41)}},
		&model.User{Meta: meta(43, "alice"), Username: "alice", Source: "host"},
		&model.WGPeer{Meta: meta(44, "alice-laptop"), Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: id(42)},
			PublicKey: strings.Repeat("B", 43) + "=", AllowedIPs: []string{"10.8.0.2/32"}, User: model.Ref[model.User]{ID: id(43)}},
		&model.Host{Meta: meta(60, "pg-host"), FQDNs: []string{"pg.corp.example"}},
		&model.AccessResource{Meta: meta(61, "pg"), Type: "network", TargetHost: model.Ref[model.Host]{ID: id(60)},
			Names: []string{"pg.corp.example"}, Protocol: "tcp", Ports: "5432"},
		&model.AccessPolicy{Meta: meta(62, "pg-for-alice"), Resource: model.Ref[model.AccessResource]{ID: id(61)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{{ID: id(43)}}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		// Follows lookups (DA5): pairs of a peer and an address.
		&model.AccessResource{Meta: meta(63, "svc"), Type: "network", Names: []string{"*.svc.corp.example"}, FollowLookups: true, Protocol: "tcp", Ports: "443"},
		&model.AccessPolicy{Meta: meta(64, "svc-for-alice"), Resource: model.Ref[model.AccessResource]{ID: id(63)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{{ID: id(43)}}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
	} {
		obj, _ := json.Marshal(e)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: obj})
	}
	if _, err := eng.Apply(ctx, "test", "access by name", ops); err != nil {
		t.Fatal(err)
	}
	if err := eng.Confirm("test"); err != nil {
		t.Fatal(err)
	}
	res, _ := store.Current().Get(model.KindAccessResource, id(61))
	vip := res.(*model.AccessResource).VirtualAddresses[0]

	nft := func(args ...string) string {
		out, _ := exec.Command("nft", args...).CombinedOutput()
		return string(out)
	}
	table := nft("-a", "list", "table", "inet", "testudo")
	for _, want := range []string{
		// nft lists the match in its short form.
		"ip daddr " + vip + " tcp dport 5432 counter",
		"dnat ip to ip daddr map @am4_pg_",
		`ip daddr 100.70.0.0/16 counter packets 0 bytes 0 drop comment "access:virtual-pool"`,
		vip + " : 10.50.0.20",
		"ip saddr . ip daddr @lk4_svc_",
		"10.8.0.2 . 198.51.100.7",
	} {
		if !strings.Contains(table, want) {
			t.Fatalf("the table lacks %q:\n%s", want, table)
		}
	}
	handles := regexp.MustCompile(`comment "` + id(62) + `" # handle \d+`)
	before := handles.FindAllString(table, -1)
	if len(before) != 1 {
		t.Fatalf("the translation is not in the table once:\n%s", table)
	}

	// The name moves: the map is filled again, nothing reloaded.
	resolved = []string{"10.50.0.21"}
	if err := stage.Refresh(store.Current()); err != nil {
		t.Fatal(err)
	}
	table = nft("-a", "list", "table", "inet", "testudo")
	if strings.Contains(table, "10.50.0.20") || !strings.Contains(table, vip+" : 10.50.0.21") {
		t.Fatalf("the map was not filled again:\n%s", table)
	}
	if after := handles.FindAllString(table, -1); strings.Join(before, "\n") != strings.Join(after, "\n") {
		t.Errorf("the rules were loaded again:\n%s\n---\n%s", strings.Join(before, "\n"), strings.Join(after, "\n"))
	}
}
