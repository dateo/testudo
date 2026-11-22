//go:build linux

package fwstage

import (
	"context"
	"io"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

// TestFlowOffloadOnARealKernel: with offload on, an established TCP
// connection through the router is put on the flowtable (conntrack marks
// it OFFLOAD) and keeps working.
func TestFlowOffloadOnARealKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	for _, bin := range []string{"nft", "conntrack"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is not installed")
		}
	}
	client, server := testnet.NewNS(t, "client"), testnet.NewNS(t, "server")
	testnet.Veth(t, "lan0", client, "eth0")
	testnet.Veth(t, "wan0", server, "eth0")
	testnet.Must(t, testnet.Addr("lan0", "10.88.1.1/24"))
	testnet.Must(t, testnet.Addr("wan0", "10.88.2.1/24"))
	testnet.Must(t, testnet.Sysctl("net/ipv4/ip_forward", "1"))
	for ns, a := range map[*testnet.NS][2]string{client: {"10.88.1.2/24", "10.88.1.1"}, server: {"10.88.2.2/24", "10.88.2.1"}} {
		testnet.Must(t, ns.Do(func() error {
			if err := testnet.Addr("eth0", a[0]); err != nil {
				return err
			}
			return testnet.DefaultRoute(a[1])
		}))
	}
	var ln net.Listener
	testnet.Must(t, server.Do(func() error {
		var err error
		ln, err = net.Listen("tcp", "10.88.2.2:9000")
		return err
	}))
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { io.Copy(c, c); c.Close() }() // echo
		}
	}()

	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	testnet.Must(t, err)
	defer store.Close()
	atNode := func(m model.Meta) model.Meta { m.Scope = model.NodeScope(id(nodeN)); return m }
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(siteN, "hq")},
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.88.1.1"},
		&model.Zone{Meta: meta(10, "lan"), DefaultAction: "accept"},
		&model.Zone{Meta: meta(11, "wan"), DefaultAction: "accept"},
		&model.Interface{Meta: atNode(meta(20, "lan0")), Device: "lan0", Zone: zone(10), Enabled: true},
		&model.Interface{Meta: atNode(meta(21, "wan0")), Device: "wan0", Zone: zone(11), Enabled: true},
		&model.FirewallPolicy{Meta: meta(40, "default"), AllowEstablished: true, FlowOffload: true},
	} {
		if _, err := store.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	nw := &netops.Writer{AllowWrites: true}
	stage := &Stage{Runner: nw, ProtectedTCPPorts: []int{22}, Locate: func(*confstore.State) (string, string) { return id(siteN), id(nodeN) },
		Present: func(dev string) bool { _, err := net.InterfaceByName(dev); return err == nil }}
	raw, err := stage.Render(store.Current())
	testnet.Must(t, err)
	ctx := context.Background()
	testnet.Must(t, stage.Check(ctx, raw))
	testnet.Must(t, stage.Apply(ctx, raw))
	if out, _ := exec.Command("nft", "list", "flowtable", "inet", "testudo", "fastpath").CombinedOutput(); !strings.Contains(string(out), `devices = { "lan0", "wan0" }`) &&
		!strings.Contains(string(out), "devices = { lan0, wan0 }") {
		t.Fatalf("flowtable:\n%s", out)
	}

	var conn net.Conn
	testnet.Must(t, client.Do(func() error {
		var err error
		conn, err = net.DialTimeout("tcp", "10.88.2.2:9000", time.Second)
		return err
	}))
	defer conn.Close()
	buf := make([]byte, 5)
	offloaded := false
	for i := 0; i < 20 && !offloaded; i++ {
		conn.SetDeadline(time.Now().Add(time.Second))
		if _, err := conn.Write([]byte("hello")); err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadFull(conn, buf); err != nil || string(buf) != "hello" {
			t.Fatalf("echo %d: %q %v", i, buf, err)
		}
		out, _ := exec.Command("conntrack", "-L", "-p", "tcp", "--dport", "9000").CombinedOutput()
		offloaded = strings.Contains(string(out), "OFFLOAD")
		time.Sleep(50 * time.Millisecond)
	}
	if !offloaded {
		out, _ := exec.Command("conntrack", "-L").CombinedOutput()
		t.Errorf("the connection was not offloaded:\n%s", out)
	}
}

// TestLateDeviceJoinsTheFlowtable: a device of a zone that comes up after
// the ruleset was loaded (a PPPoE session, a tunnel) joins the flowtable at
// once, and leaves it when it goes.
func TestLateDeviceJoinsTheFlowtable(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	for _, d := range []string{"lan0", "wan0"} {
		testnet.Must(t, exec.Command("ip", "link", "add", d, "type", "dummy").Run())
		testnet.Must(t, exec.Command("ip", "link", "set", d, "up").Run())
	}
	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	testnet.Must(t, err)
	defer store.Close()
	atNode := func(m model.Meta) model.Meta { m.Scope = model.NodeScope(id(nodeN)); return m }
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(siteN, "hq")},
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.88.1.1"},
		&model.Zone{Meta: meta(10, "lan"), DefaultAction: "accept"},
		&model.Zone{Meta: meta(11, "wan"), DefaultAction: "accept"},
		&model.Interface{Meta: atNode(meta(20, "lan0")), Device: "lan0", Zone: zone(10), Enabled: true},
		&model.Interface{Meta: atNode(meta(21, "wan0")), Device: "wan0", Zone: zone(11), Enabled: true},
		&model.Interface{Meta: atNode(meta(22, "ppp0")), Device: "ppp0", Zone: zone(11), Enabled: true},
		&model.FirewallPolicy{Meta: meta(40, "default"), AllowEstablished: true, FlowOffload: true},
	} {
		if _, err := store.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	stage := &Stage{Runner: &netops.Writer{AllowWrites: true}, ProtectedTCPPorts: []int{22}, Locate: func(*confstore.State) (string, string) { return id(siteN), id(nodeN) },
		Present: func(dev string) bool { _, err := net.InterfaceByName(dev); return err == nil }}
	raw, err := stage.Render(store.Current())
	testnet.Must(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	testnet.Must(t, stage.Apply(ctx, raw))
	testnet.Must(t, stage.WatchDevices(ctx, store.Current, nil))
	devices := func() string {
		out, _ := exec.Command("nft", "list", "flowtable", "inet", "testudo", "fastpath").CombinedOutput()
		return string(out)
	}
	await := func(what string, cond func(string) bool) {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
			if cond(devices()) {
				return
			}
		}
		t.Fatalf("never: %s\n%s", what, devices())
	}
	if strings.Contains(devices(), "ppp0") {
		t.Fatalf("an absent device is in the flowtable:\n%s", devices())
	}
	// The session comes up (a dummy stands in for the PPP device).
	testnet.Must(t, exec.Command("ip", "link", "add", "ppp0", "type", "dummy").Run())
	await("ppp0 joins the flowtable", func(s string) bool { return strings.Contains(s, "ppp0") })
	testnet.Must(t, exec.Command("ip", "link", "del", "ppp0").Run())
	await("ppp0 leaves the flowtable", func(s string) bool { return strings.Contains(s, "lan0") && !strings.Contains(s, "ppp0") })
}
