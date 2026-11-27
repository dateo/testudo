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
	"golang.org/x/sys/unix"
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
	defer f.Sync(nil, nil, Rules{})
	nets := []netip.Prefix{netip.MustParsePrefix("10.3.0.64/30"), netip.MustParsePrefix("fd03::66/128"), netip.MustParsePrefix("198.51.100.0/24")}
	if err := f.Sync([]Iface{{Name: "wan0"}}, nets, Rules{}); err != nil {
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
	// Named lists (ADR 0032, E7): the drops of each list's networks count
	// under its key; a network on two lists counts for the first.
	testnet.Must(t, f.SyncLists([]Iface{{Name: "wan0"}}, []List{
		{Key: "category:attacker", Nets: []netip.Prefix{netip.MustParsePrefix("10.3.0.64/30")}},
		{Key: "country:ZZ", Nets: []netip.Prefix{netip.MustParsePrefix("10.3.0.64/30"), netip.MustParsePrefix("fd03::66/128")}},
	}, Rules{}))
	connect("10.3.0.66", "10.3.0.1")
	connect("fd03::66", "fd03::1")
	if st := f.Status(); st.ListDrops["category:attacker"] == 0 || st.ListDrops["country:ZZ"] == 0 {
		t.Errorf("drops by list: %+v", st.ListDrops)
	}
	// A key that moves to another number starts again from zero.
	testnet.Must(t, f.SyncLists([]Iface{{Name: "wan0"}}, []List{
		{Key: "country:ZZ", Nets: []netip.Prefix{netip.MustParsePrefix("fd03::66/128")}},
		{Key: "category:attacker", Nets: []netip.Prefix{netip.MustParsePrefix("10.3.0.64/30")}},
	}, Rules{}))
	if st := f.Status(); st.ListDrops["category:attacker"] != 0 {
		t.Errorf("a list whose number changed kept another's counts: %+v", st.ListDrops)
	}
	testnet.Must(t, f.Sync([]Iface{{Name: "wan0"}}, nets, Rules{}))
	// Off the list: passes again.
	testnet.Must(t, f.Sync([]Iface{{Name: "wan0"}}, nets[1:], Rules{}))
	if !connect("10.3.0.66", "10.3.0.1") {
		t.Error("a network taken off the list is still dropped")
	}
	if got := f.Networks(); len(got) != 2 {
		t.Errorf("lists %v", got)
	}
	// Released: everything passes.
	testnet.Must(t, f.Sync(nil, nil, Rules{}))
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
	defer f.Sync(nil, nil, Rules{})
	start := time.Now()
	testnet.Must(t, f.Sync([]Iface{{Name: "xs0", Mode: "generic"}}, nets(0), Rules{}))
	loaded := time.Since(start)
	start = time.Now()
	testnet.Must(t, f.Sync([]Iface{{Name: "xs0", Mode: "generic"}}, nets(n/10), Rules{}))
	changed := time.Since(start)
	t.Logf("%d networks: loaded in %v; a tenth replaced in %v", n, loaded, changed)
	if st := f.Status(); st.Networks != n {
		t.Errorf("status %+v", st)
	}
}

func TestParsePort(t *testing.T) {
	for in, want := range map[string]string{"tcp/23": "tcp/23", "udp/1900-1910": "udp/1900-1910", "udp/5-5": "udp/5"} {
		if r, err := ParsePort(in); err != nil || r.String() != want {
			t.Errorf("%s: %v %v", in, r, err)
		}
	}
	for _, in := range []string{"23", "icmp/1", "tcp/0", "tcp/70000", "tcp/9-3", "tcp/x"} {
		if _, err := ParsePort(in); err == nil {
			t.Errorf("%s accepted", in)
		}
	}
}

// TestPortsAndSYNRateOnARealKernel: packets to a listed destination port
// and from a listed source port are dropped, others pass; a source that
// tries more connections a second than the rate loses the rest of that
// second while another source connects; the counters say why.
func TestPortsAndSYNRateOnARealKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	peer := testnet.NewNS(t, "peer")
	testnet.Veth(t, "wan0", peer, "eth0")
	testnet.Must(t, testnet.Addr("wan0", "10.4.0.1/24"))
	testnet.Must(t, testnet.Addr("wan0", "fd04::1/64"))
	testnet.Must(t, testnet.Sysctl("net/ipv6/conf/wan0/accept_dad", "0"))
	testnet.Must(t, peer.Do(func() error {
		testnet.Sysctl("net/ipv6/conf/eth0/accept_dad", "0")
		for _, a := range []string{"10.4.0.2/24", "10.4.0.3/24", "fd04::2/64", "fd04::3/64"} {
			if err := testnet.Addr("eth0", a); err != nil {
				return err
			}
		}
		return nil
	}))
	for _, a := range []string{"10.4.0.1:7000", "10.4.0.1:7001", "[fd04::1]:7000"} {
		ln, err := net.Listen("tcp", a)
		testnet.Must(t, err)
		defer ln.Close()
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
	udp, err := net.ListenPacket("udp", "10.4.0.1:7002")
	testnet.Must(t, err)
	defer udp.Close()
	connect := func(from, to string) bool {
		ok := false
		peer.Do(func() error {
			d := net.Dialer{Timeout: 250 * time.Millisecond, LocalAddr: &net.TCPAddr{IP: net.ParseIP(from)}}
			if c, err := d.Dial("tcp", to); err == nil {
				c.Close()
				ok = true
			}
			return nil
		})
		return ok
	}
	// sendUDP reports whether a datagram from the source port arrives.
	sendUDP := func(srcPort int) bool {
		peer.Do(func() error {
			c, err := net.DialUDP("udp", &net.UDPAddr{IP: net.ParseIP("10.4.0.2"), Port: srcPort}, &net.UDPAddr{IP: net.ParseIP("10.4.0.1"), Port: 7002})
			if err != nil {
				return nil
			}
			defer c.Close()
			c.Write([]byte("x"))
			return nil
		})
		buf := make([]byte, 16)
		udp.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
		_, from, err := udp.ReadFrom(buf)
		return err == nil && from.(*net.UDPAddr).Port == srcPort
	}
	time.Sleep(300 * time.Millisecond) // IPv6 addresses settle

	f := &Filter{}
	defer f.Sync(nil, nil, Rules{})
	rules := Rules{Ports: []PortRange{{"tcp", 7001, 7001}}, SourcePorts: []PortRange{{"udp", 11211, 11211}}}
	testnet.Must(t, f.Sync([]Iface{{Name: "wan0"}}, nil, rules))
	if !connect("10.4.0.2", "10.4.0.1:7000") || connect("10.4.0.2", "10.4.0.1:7001") {
		t.Error("destination port: 7000 should connect and 7001 not")
	}
	if !sendUDP(40000) || sendUDP(11211) {
		t.Error("source port: 40000 should arrive and 11211 not")
	}

	// IPv6 behind an extension header (destination options): the port is
	// found and dropped; another port passes.
	var udp6 []net.PacketConn
	for _, a := range []string{"[fd04::1]:7003", "[fd04::1]:7004"} {
		c, err := net.ListenPacket("udp", a)
		testnet.Must(t, err)
		defer c.Close()
		udp6 = append(udp6, c)
	}
	send6 := func(i int, dstopts bool) bool {
		port := 7003 + i
		peer.Do(func() error {
			c, err := net.DialUDP("udp", &net.UDPAddr{IP: net.ParseIP("fd04::2")}, &net.UDPAddr{IP: net.ParseIP("fd04::1"), Port: port})
			if err != nil {
				return nil
			}
			defer c.Close()
			if dstopts {
				raw, _ := c.SyscallConn()
				raw.Control(func(fd uintptr) {
					// Next header (the kernel fills it), length 0, PadN of 4.
					hdr := string([]byte{0, 0, 1, 4, 0, 0, 0, 0})
					if err := unix.SetsockoptString(int(fd), unix.IPPROTO_IPV6, unix.IPV6_DSTOPTS, hdr); err != nil {
						t.Errorf("destination options: %v", err)
					}
				})
			}
			c.Write([]byte("x"))
			return nil
		})
		buf := make([]byte, 16)
		udp6[i].SetReadDeadline(time.Now().Add(400 * time.Millisecond))
		_, _, err := udp6[i].ReadFrom(buf)
		return err == nil
	}
	rules.Ports = append(rules.Ports, PortRange{"udp", 7003, 7003})
	testnet.Must(t, f.Sync([]Iface{{Name: "wan0"}}, nil, rules))
	if send6(0, false) || send6(0, true) {
		t.Error("IPv6 to a listed port arrived (plain or behind destination options)")
	}
	if !send6(1, true) {
		t.Error("IPv6 behind destination options to another port was dropped")
	}
	rules.Ports = rules.Ports[:1]

	// Three attempts a second per source.
	rules.SYNRate = 3
	testnet.Must(t, f.Sync([]Iface{{Name: "wan0"}}, nil, rules))
	for _, src := range []struct{ from, to string }{{"10.4.0.2", "10.4.0.1:7000"}, {"fd04::2", "[fd04::1]:7000"}} {
		time.Sleep(1100 * time.Millisecond) // a fresh window
		n := 0
		for i := 0; i < 5; i++ {
			if connect(src.from, src.to) {
				n++
			}
		}
		if n != 3 {
			t.Errorf("%s: %d of 5 attempts connected in a second, want 3", src.from, n)
		}
	}
	if !connect("10.4.0.3", "10.4.0.1:7000") {
		t.Error("another source was held back by the first one's rate")
	}
	time.Sleep(1100 * time.Millisecond)
	if !connect("10.4.0.2", "10.4.0.1:7000") {
		t.Error("the source is still held back in the next second")
	}
	st := f.Status()
	if st.Drops["ports"] < 4 || st.Drops["syn"] < 4 || st.Drops["lists"] != 0 || st.SYNRate != 3 || st.Ports != 2 {
		t.Errorf("status %+v", st)
	}
	// Taken off: the port connects again.
	testnet.Must(t, f.Sync([]Iface{{Name: "wan0"}}, nil, Rules{}))
	if !connect("10.4.0.2", "10.4.0.1:7001") {
		t.Error("a port taken off the list is still dropped")
	}
}
