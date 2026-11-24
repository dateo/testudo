//go:build linux

package fwstage

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

// TestSynProxyOnARealKernel: a rule with the SYN proxy has the router
// complete the handshake itself and connect to the server only then: a
// connection to an open port works (IPv4 and IPv6, offloaded too), one to
// a closed port is accepted first and reset after, where without the
// proxy it is refused at once. Connection tracking stops picking up TCP
// connections while the proxy is on and picks them up again after.
func TestSynProxyOnARealKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	client, server := testnet.NewNS(t, "client"), testnet.NewNS(t, "server")
	testnet.Veth(t, "lan0", client, "eth0")
	testnet.Veth(t, "wan0", server, "eth0")
	for _, a := range [][2]string{{"lan0", "10.89.1.1/24"}, {"lan0", "fd89:1::1/64"}, {"wan0", "10.89.2.1/24"}, {"wan0", "fd89:2::1/64"}} {
		testnet.Must(t, testnet.Addr(a[0], a[1]))
	}
	testnet.Must(t, testnet.Sysctl("net/ipv4/ip_forward", "1"))
	testnet.Must(t, testnet.Sysctl("net/ipv6/conf/all/forwarding", "1"))
	for ns, a := range map[*testnet.NS][4]string{client: {"10.89.1.2/24", "10.89.1.1", "fd89:1::2/64", "fd89:1::1"},
		server: {"10.89.2.2/24", "10.89.2.1", "fd89:2::2/64", "fd89:2::1"}} {
		testnet.Must(t, ns.Do(func() error {
			for _, addr := range []string{a[0], a[2]} {
				if err := testnet.Addr("eth0", addr); err != nil {
					return err
				}
			}
			if err := testnet.DefaultRoute(a[1]); err != nil {
				return err
			}
			return testnet.DefaultRoute(a[3])
		}))
	}
	var lns []net.Listener
	testnet.Must(t, server.Do(func() error {
		for _, a := range []string{"10.89.2.2:9000", "[fd89:2::2]:9000"} {
			ln, err := net.Listen("tcp", a)
			if err != nil {
				return err
			}
			lns = append(lns, ln)
		}
		return nil
	}))
	for _, ln := range lns {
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
	}
	time.Sleep(2500 * time.Millisecond) // duplicate address detection

	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	testnet.Must(t, err)
	defer store.Close()
	atNode := func(m model.Meta) model.Meta { m.Scope = model.NodeScope(id(nodeN)); return m }
	rule := &model.FilterRule{Meta: meta(50, "web"), Enabled: true, Action: "accept", FromZones: []model.Ref[model.Zone]{zone(10)}, ToZones: []model.Ref[model.Zone]{zone(11)},
		Protocol: "tcp", Services: model.LiteralMatches("9000", "9001"),
		ToAddresses: model.LiteralMatches("10.89.2.2", "fd89:2::2"), SynProxy: true}
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(siteN, "hq")},
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.89.1.1"},
		&model.Zone{Meta: meta(10, "lan"), DefaultAction: "drop"},
		&model.Zone{Meta: meta(11, "wan"), DefaultAction: "drop"},
		&model.Interface{Meta: atNode(meta(20, "lan0")), Device: "lan0", Zone: zone(10), Enabled: true},
		&model.Interface{Meta: atNode(meta(21, "wan0")), Device: "wan0", Zone: zone(11), Enabled: true},
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true, FlowOffload: true},
		rule,
	} {
		if _, err := store.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	nw := &netops.Writer{AllowWrites: true}
	stage := &Stage{Runner: nw, ProtectedTCPPorts: []int{22}, Dir: dir, Locate: func(*confstore.State) (string, string) { return id(siteN), id(nodeN) },
		Present: func(dev string) bool { _, err := net.InterfaceByName(dev); return err == nil }}
	apply := func() {
		t.Helper()
		raw, err := stage.Render(store.Current())
		testnet.Must(t, err)
		testnet.Must(t, stage.Check(ctx, raw))
		testnet.Must(t, stage.Apply(ctx, raw))
	}
	loose := func() string {
		b, _ := os.ReadFile("/proc/sys/net/netfilter/nf_conntrack_tcp_loose")
		return strings.TrimSpace(string(b))
	}
	// dial reports "echo" (data went through), "reset" (accepted, then
	// reset: the reset can come while connect is still returning),
	// "refused" or the error.
	dial := func(addr string) string {
		var got string
		client.Do(func() error {
			c, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err != nil {
				switch {
				case errors.Is(err, syscall.ECONNREFUSED):
					got = "refused"
				case errors.Is(err, syscall.ECONNRESET):
					got = "reset"
				default:
					got = err.Error()
				}
				return nil
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(2 * time.Second))
			buf := make([]byte, 5)
			for i := 0; i < 20; i++ { // long enough to be offloaded
				if _, err := c.Write([]byte("hello")); err != nil {
					got = "reset"
					return nil
				}
				if _, err := io.ReadFull(c, buf); err != nil {
					if errors.Is(err, syscall.ECONNRESET) {
						got = "reset"
					} else {
						got = err.Error()
					}
					return nil
				}
			}
			got = "echo"
			return nil
		})
		return got
	}

	if got := dial("[fd89:2::2]:9000"); got != "echo" {
		t.Fatalf("precondition: IPv6 without a ruleset: %s", got)
	}
	apply()
	if l := loose(); l != "0" {
		t.Errorf("tcp_loose %s with the SYN proxy on", l)
	}
	for addr, want := range map[string]string{"10.89.2.2:9000": "echo", "[fd89:2::2]:9000": "echo", "10.89.2.2:9001": "reset", "[fd89:2::2]:9001": "reset"} {
		if got := dial(addr); got != want {
			out, _ := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
			t.Errorf("%s: %s, want %s\n%s", addr, got, want, out)
		}
	}
	if c, err := stage.Counters(); err != nil || c[id(50)].Packets == 0 {
		t.Errorf("the rule counted nothing: %+v %v", c, err)
	}
	if _, err := os.Stat(filepath.Join(dir, looseMarker)); err != nil {
		t.Errorf("no marker of the changed setting: %v", err)
	}

	// Off: the closed port is refused by the server itself again, and
	// connection tracking picks connections up again.
	cur, _ := store.Current().Get(model.KindFilterRule, id(50))
	off := *cur.(*model.FilterRule)
	off.SynProxy = false
	if _, err := store.Update(ctx, "test", &off, off.Version); err != nil {
		t.Fatal(err)
	}
	apply()
	if l := loose(); l != "1" {
		t.Errorf("tcp_loose %s with the SYN proxy off", l)
	}
	if got := dial("10.89.2.2:9001"); got != "refused" {
		t.Errorf("closed port without the proxy: %s", got)
	}
	if got := dial("10.89.2.2:9000"); got != "echo" {
		t.Errorf("open port without the proxy: %s", got)
	}
}
