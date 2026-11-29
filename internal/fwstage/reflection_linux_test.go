//go:build linux

package fwstage

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confapply"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

// TestNetnsForwardFollowsTheWANAddress: a port forward on a line whose
// address changes (ADR 0035, DD4) names no destination; it is reached
// from outside and, by reflection, from inside by the WAN address before
// and after that address changes, without the ruleset being loaded again.
// The firewall's own inside address on that port stays the firewall's.
//
//	inside 10.60.1.2 --- lan0 [router] wan0 203.0.113.1 → .50 --- outside 203.0.113.9
//	                          dmz0 --- server 10.60.2.2:22
func TestNetnsForwardFollowsTheWANAddress(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	inside, outside, server := testnet.NewNS(t, "inside"), testnet.NewNS(t, "outside"), testnet.NewNS(t, "server")
	testnet.Veth(t, "lan0", inside, "eth0")
	testnet.Veth(t, "wan0", outside, "eth0")
	testnet.Veth(t, "dmz0", server, "eth0")
	for _, a := range [][2]string{{"lan0", "10.60.1.1/24"}, {"wan0", "203.0.113.1/24"}, {"dmz0", "10.60.2.1/24"}} {
		testnet.Must(t, testnet.Addr(a[0], a[1]))
	}
	testnet.Must(t, testnet.Sysctl("net/ipv4/ip_forward", "1"))
	peer := func(ns *testnet.NS, addr, gw string) {
		testnet.Must(t, ns.Do(func() error {
			if err := testnet.Addr("eth0", addr); err != nil {
				return err
			}
			if gw == "" {
				return nil
			}
			return testnet.DefaultRoute(gw)
		}))
	}
	peer(inside, "10.60.1.2/24", "10.60.1.1")
	// The outside client has no route beyond its own network: it reaches
	// the line's address only.
	peer(outside, "203.0.113.9/24", "")
	peer(server, "10.60.2.2/24", "10.60.2.1")

	var ln net.Listener
	testnet.Must(t, server.Do(func() error {
		var err error
		ln, err = net.Listen("tcp", "10.60.2.2:22")
		return err
	}))
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			fmt.Fprint(c, c.RemoteAddr().(*net.TCPAddr).IP.String())
			c.Close()
		}
	}()
	dial := func(from *testnet.NS, addr string) string {
		var conn net.Conn
		if err := from.Do(func() error {
			var err error
			conn, err = net.DialTimeout("tcp", addr, 400*time.Millisecond)
			return err
		}); err != nil {
			return ""
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(time.Second))
		b, _ := io.ReadAll(conn)
		return string(b)
	}

	dir := t.TempDir()
	nw := &netops.Writer{AllowWrites: true}
	if !nw.NftAvailable() {
		t.Fatal("nft cannot load rulesets here")
	}
	stage := &Stage{Runner: nw, ProtectedTCPPorts: []int{22}, Locate: func(*confstore.State) (string, string) { return id(siteN), id(nodeN) }}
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
	nodeMeta := func(n int, name string) model.Meta {
		m := meta(n, name)
		m.Scope = model.NodeScope(id(nodeN))
		return m
	}
	var ops []confstore.Op
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(siteN, "hq")},
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.60.1.1"},
		&model.Zone{Meta: meta(lan, "lan"), DefaultAction: "accept"},
		&model.Zone{Meta: meta(wan, "wan"), DefaultAction: "drop"},
		&model.Interface{Meta: nodeMeta(20, "lan0"), Device: "lan0", Zone: zone(lan), Addresses: []string{"10.60.1.1/24"}, Enabled: true},
		&model.Interface{Meta: nodeMeta(22, "dmz0"), Device: "dmz0", Zone: zone(lan), Addresses: []string{"10.60.2.1/24"}, Enabled: true},
		// The WAN interface takes its address by DHCP: the model does not
		// know it.
		&model.Interface{Meta: nodeMeta(21, "wan0"), Device: "wan0", Zone: zone(wan), DHCP: true, Enabled: true},
		&model.FirewallPolicy{Meta: meta(40, "default"), AllowEstablished: true, AllowLoopback: true, AllowICMP: true},
		&model.NATRule{Meta: meta(60, "ssh-home"), Enabled: true, Sequence: 1, Type: "dnat", Zone: zone(wan), Protocol: "tcp",
			Port: "2222", TranslateTo: "10.60.2.2", TranslatePort: "22", Reflection: true},
	} {
		obj, _ := json.Marshal(e)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: obj})
	}
	if _, err := eng.Apply(ctx, "test", "forward", ops); err != nil {
		out, _ := exec.Command("nft", "list", "ruleset").CombinedOutput()
		t.Fatalf("apply: %v\n%s", err, out)
	}
	if err := eng.Confirm("test"); err != nil {
		t.Fatal(err)
	}
	// The table with its handles but without its counters: a reload gives
	// every rule a new handle, traffic only raises the counters.
	counters := regexp.MustCompile(`counter packets \d+ bytes \d+`)
	ruleset := func() string {
		out, _ := exec.Command("nft", "-a", "list", "table", "inet", "testudo").CombinedOutput()
		return counters.ReplaceAllString(string(out), "counter")
	}
	before := ruleset()

	check := func(wanAddr string) {
		t.Helper()
		if got := dial(outside, wanAddr+":2222"); got != "203.0.113.9" {
			t.Errorf("from outside to %s: server saw %q, want 203.0.113.9", wanAddr, got)
		}
		// From inside the reply has to come back through the router: the
		// source is translated to the router's address towards the server.
		if got := dial(inside, wanAddr+":2222"); got != "10.60.2.1" {
			t.Errorf("from inside to %s (reflection): server saw %q, want 10.60.2.1", wanAddr, got)
		}
	}
	check("203.0.113.1")
	if got := dial(inside, "10.60.1.1:2222"); got != "" {
		t.Errorf("the firewall's own inside address was forwarded (%q)", got)
	}

	// The line gets a new address.
	testnet.Must(t, testnet.DelAddr("wan0", "203.0.113.1/24"))
	testnet.Must(t, testnet.Addr("wan0", "203.0.113.50/24"))
	check("203.0.113.50")
	if got := dial(inside, "203.0.113.1:2222"); got != "" {
		t.Errorf("the old address is still forwarded (%q)", got)
	}
	if after := ruleset(); after != before {
		t.Errorf("the ruleset changed with the address:\n%s\n---\n%s", before, after)
	}
}
