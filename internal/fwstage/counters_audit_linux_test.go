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

// TestFlowCountersOffloadedFlowKeepsCountingOnARealKernel (cause 2, flow
// counter audit, docs/references/audits/flow-counters-audit.md): with flow offload on,
// a forwarded TCP connection moves to the flowtable. Connection-tracking
// accounting is switched on here so only the offload is under test. After
// the move, 256 KiB are echoed through the connection; conntrack - the
// Sessions view, the per-grant counter and the Sankey without capture -
// must count them. The flowtable Testudo renders has no `counter`, so the
// connection's counters stand still.
func TestFlowCountersOffloadedFlowKeepsCountingOnARealKernel(t *testing.T) {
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
	testnet.Must(t, testnet.Addr("lan0", "10.89.1.1/24"))
	testnet.Must(t, testnet.Addr("wan0", "10.89.2.1/24"))
	testnet.Must(t, testnet.Sysctl("net/ipv4/ip_forward", "1"))
	for ns, a := range map[*testnet.NS][2]string{client: {"10.89.1.2/24", "10.89.1.1"}, server: {"10.89.2.2/24", "10.89.2.1"}} {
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
		ln, err = net.Listen("tcp", "10.89.2.2:9100")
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
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.89.1.1"},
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
	// Accounting on before the connection exists (cause 1 kept out).
	testnet.Must(t, testnet.Sysctl("net/netfilter/nf_conntrack_acct", "1"))

	var conn net.Conn
	testnet.Must(t, client.Do(func() error {
		var err error
		conn, err = net.DialTimeout("tcp", "10.89.2.2:9100", time.Second)
		return err
	}))
	defer conn.Close()
	echo := func(p []byte) {
		t.Helper()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		go func() { _, _ = conn.Write(p) }()
		back := make([]byte, len(p))
		if _, err := io.ReadFull(conn, back); err != nil {
			t.Fatalf("echo of %d bytes: %v", len(p), err)
		}
	}
	offloaded := false
	for i := 0; i < 40 && !offloaded; i++ {
		echo([]byte("hello"))
		out, _ := exec.Command("conntrack", "-L", "-p", "tcp", "--dport", "9100").CombinedOutput()
		offloaded = strings.Contains(string(out), "OFFLOAD")
		time.Sleep(50 * time.Millisecond)
	}
	if !offloaded {
		out, _ := exec.Command("conntrack", "-L").CombinedOutput()
		t.Fatalf("the connection was not offloaded:\n%s", out)
	}
	read := func() uint64 {
		t.Helper()
		res, err := nw.ListConntrackQuery(netops.ConntrackQuery{DstCIDR: "10.89.2.2/32"})
		testnet.Must(t, err)
		for _, f := range res.Flows {
			if f.Proto == "tcp" && f.OrigDport == 9100 {
				return f.Bytes
			}
		}
		t.Fatalf("connection not in conntrack: %+v", res.Flows)
		return 0
	}
	before := read()
	const chunk, n = 16 << 10, 16 // 256 KiB each way
	for i := 0; i < n; i++ {
		echo(make([]byte, chunk))
	}
	time.Sleep(200 * time.Millisecond)
	after := read()
	const payload = 2 * chunk * n // both directions
	if after-before < payload {
		t.Errorf("an offloaded connection counted %d bytes for %d bytes of payload (before %d, after %d): the flowtable has no counter",
			after-before, payload, before, after)
	}
}
