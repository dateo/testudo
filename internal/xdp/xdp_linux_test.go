//go:build linux

package xdp

import (
	"net"
	"net/netip"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

func TestKey(t *testing.T) {
	k := key(netip.MustParsePrefix("192.0.2.0/24"))
	if len(k) != 8 || k[0] != 24 || k[4] != 192 || k[7] != 0 {
		t.Errorf("v4 key % x", k)
	}
	if k := key(netip.MustParsePrefix("2001:db8::/32")); len(k) != 20 || k[0] != 32 || k[4] != 0x20 {
		t.Errorf("v6 key % x", k)
	}
}

// TestDropOnARealKernel: packets from a listed network arriving on the
// interface are dropped before the stack; others pass; a network taken off
// the list passes again; the program goes with the filter.
func TestDropOnARealKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	peer := testnet.NewNS(t, "peer")
	testnet.Veth(t, "wan0", peer, "eth0")
	testnet.Must(t, testnet.Addr("wan0", "10.3.0.1/24"))
	testnet.Must(t, testnet.Addr("wan0", "fd03::1/64"))
	testnet.Must(t, testnet.Sysctl("net/ipv6/conf/wan0/accept_dad", "0"))
	testnet.Must(t, peer.Do(func() error {
		testnet.Sysctl("net/ipv6/conf/eth0/accept_dad", "0")
		for _, a := range []string{"10.3.0.2/24", "10.3.0.66/24", "fd03::2/64", "fd03::66/64"} {
			if err := testnet.Addr("eth0", a); err != nil {
				return err
			}
		}
		return nil
	}))
	var lns []net.Listener
	for _, a := range []string{"10.3.0.1:7000", "[fd03::1]:7000"} {
		ln, err := net.Listen("tcp", a)
		testnet.Must(t, err)
		lns = append(lns, ln)
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				c.Close()
			}
		}()
	}
	defer func() {
		for _, ln := range lns {
			ln.Close()
		}
	}()
	connect := func(from, to string) bool {
		ok := false
		peer.Do(func() error {
			d := net.Dialer{Timeout: 500 * time.Millisecond, LocalAddr: &net.TCPAddr{IP: net.ParseIP(from)}}
			c, err := d.Dial("tcp", net.JoinHostPort(to, "7000"))
			if err == nil {
				c.Close()
				ok = true
			}
			return nil
		})
		return ok
	}
	time.Sleep(300 * time.Millisecond) // IPv6 addresses settle
	if !connect("10.3.0.66", "10.3.0.1") || !connect("fd03::66", "fd03::1") {
		t.Fatal("precondition: no connection without the filter")
	}

	f := &Filter{}
	defer f.Sync(nil, nil)
	nets := []netip.Prefix{netip.MustParsePrefix("10.3.0.64/30"), netip.MustParsePrefix("fd03::66/128"), netip.MustParsePrefix("198.51.100.0/24")}
	if err := f.Sync([]Iface{{Name: "wan0"}}, nets); err != nil {
		t.Fatal(err)
	}
	st := f.Status()
	if st.Interfaces["wan0"] == "" || st.Networks != 3 {
		t.Fatalf("status %+v", st)
	}
	for _, c := range []struct {
		from, to string
		want     bool
	}{{"10.3.0.2", "10.3.0.1", true}, {"10.3.0.66", "10.3.0.1", false}, {"fd03::2", "fd03::1", true}, {"fd03::66", "fd03::1", false}} {
		if got := connect(c.from, c.to); got != c.want {
			t.Errorf("%s -> %s: connected %v, want %v (mode %s)", c.from, c.to, got, c.want, st.Interfaces["wan0"])
		}
	}
	if st := f.Status(); st.Dropped == 0 {
		t.Errorf("no drops counted: %+v", st)
	}
	// Off the list: passes again.
	testnet.Must(t, f.Sync([]Iface{{Name: "wan0"}}, nets[1:]))
	if !connect("10.3.0.66", "10.3.0.1") {
		t.Error("a network taken off the list is still dropped")
	}
	if got := f.Networks(); len(got) != 2 {
		t.Errorf("lists %v", got)
	}
	// Released: everything passes.
	testnet.Must(t, f.Sync(nil, nil))
	if !connect("fd03::66", "fd03::1") {
		t.Error("the program stayed after the filter was released")
	}
}

// TestListsAtScale: the lists take a large blocklist and a new version of
// it in reasonable time. The timings are logged.
func TestListsAtScale(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	n := 100000
	if os.Getenv("TESTUDO_SCALE") != "" {
		n = 1000000
	}
	testnet.Must(t, exec.Command("ip", "link", "add", "xs0", "type", "dummy").Run())
	testnet.Must(t, exec.Command("ip", "link", "set", "xs0", "up").Run())
	nets := func(off int) []netip.Prefix {
		out := make([]netip.Prefix, n)
		for i := range out {
			j := uint32(i + off)
			out[i] = netip.PrefixFrom(netip.AddrFrom4([4]byte{byte(10 + j>>16), byte(j >> 8), byte(j), 0}), 24)
		}
		return out
	}
	f := &Filter{}
	defer f.Sync(nil, nil)
	start := time.Now()
	testnet.Must(t, f.Sync([]Iface{{Name: "xs0", Mode: "generic"}}, nets(0)))
	loaded := time.Since(start)
	start = time.Now()
	testnet.Must(t, f.Sync([]Iface{{Name: "xs0", Mode: "generic"}}, nets(n/10)))
	changed := time.Since(start)
	t.Logf("%d networks: loaded in %v; a tenth replaced in %v", n, loaded, changed)
	if st := f.Status(); st.Networks != n {
		t.Errorf("status %+v", st)
	}
}
