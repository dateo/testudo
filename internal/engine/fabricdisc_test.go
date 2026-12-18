package engine

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/mesh"
	"github.com/dateo/testudo/internal/netops"
)

func TestClassifyNAT(t *testing.T) {
	for _, c := range []struct {
		s1, s2, kind, refl string
	}{
		{"100.64.2.1:52003", "100.64.2.1:52003", NATPreservesPort, "100.64.2.1:52003"},
		{"100.64.2.1:40001", "100.64.2.1:40001", NATKeepsMapping, "100.64.2.1:40001"},
		{"100.64.2.1:40001", "100.64.2.1:40002", NATSymmetric, "100.64.2.1:40001"},
		{"", "100.64.2.1:52003", NATPreservesPort, "100.64.2.1:52003"},
		{"100.64.2.1:40001", "", NATUnknown, "100.64.2.1:40001"},
		{"", "", NATNoAnswer, ""},
	} {
		r := classify(52003, c.s1, c.s2)
		if r.Kind != c.kind || r.Reflexive != c.refl {
			t.Errorf("%q %q: got %s %s, want %s %s", c.s1, c.s2, r.Kind, r.Reflexive, c.kind, c.refl)
		}
	}
}

func TestProbeNonce(t *testing.T) {
	if n, ok := probeNonce([]byte("testudo-probe/1 0123456789abcdef0123456789abcdef")); !ok || n != "0123456789abcdef0123456789abcdef" {
		t.Errorf("a probe: %q %v", n, ok)
	}
	for _, b := range []string{"", "testudo-probe/1 ", "testudo-probe/1 0123456789abcdef0123456789abcdeg", "hello", "testudo-probe/2 0123456789abcdef0123456789abcdef"} {
		if _, ok := probeNonce([]byte(b)); ok {
			t.Errorf("took %q", b)
		}
	}
}

// Only a peer that answers at its configured endpoint, recently, is an
// anchor; one per node and color.
func TestAnchorsByColor(t *testing.T) {
	now := time.Now()
	plan := mesh.Plan{Tunnels: []mesh.Tunnel{
		{Device: "tm01c0s0", PeerNode: "n1", PeerName: "n1", Color: "inet", Endpoint: "100.64.1.1:52002"},
		{Device: "tm01c0s1", PeerNode: "n1", PeerName: "n1", Color: "inet", Endpoint: "100.64.1.1:52034"},
		{Device: "tm03c0s0", PeerNode: "n3", PeerName: "n3", Color: "inet", Endpoint: "100.64.3.1:52002"},
		{Device: "tm04c0s0", PeerNode: "n4", PeerName: "n4", Color: "inet", Endpoint: "100.64.4.1:52002"},
		{Device: "tm01c1s0", PeerNode: "n1", PeerName: "n1", Color: "mpls", Endpoint: "10.9.0.1:52130"},
	}}
	peer := func(ep string, ago time.Duration) netops.WGDeviceInfo {
		return netops.WGDeviceInfo{Peers: []netops.WGPeerInfo{{Endpoint: ep, LastHandshake: now.Add(-ago)}}}
	}
	devs := map[string]netops.WGDeviceInfo{
		"tm01c0s0": peer("100.64.1.1:52002", 10*time.Second),
		"tm01c0s1": peer("100.64.1.1:52034", 10*time.Second),
		"tm03c0s0": peer("100.64.3.1:61000", 10*time.Second), // behind NAT: another port
		"tm04c0s0": peer("100.64.4.1:52002", 10*time.Minute), // stale
		"tm01c1s0": peer("10.9.0.1:52130", 5*time.Second),
	}
	got := anchorsByColor(plan, devs, now)
	if len(got["inet"]) != 1 || got["inet"][0].host != "100.64.1.1" || len(got["mpls"]) != 1 || got["mpls"][0].host != "10.9.0.1" {
		t.Errorf("anchors %+v", got)
	}
}

func TestProbeMemory(t *testing.T) {
	var d discoveryCore
	now := time.Now()
	d.remember("a", "100.64.2.1:52003", now)
	d.remember("a", "203.0.113.9:1", now) // the first one counts
	if got := d.lookup("a", now.Add(time.Second)); got != "100.64.2.1:52003" {
		t.Errorf("lookup %q", got)
	}
	if got := d.lookup("a", now.Add(2*probeKeep)); got != "" {
		t.Errorf("an old probe: %q", got)
	}
	if got := d.lookup("b", now); got != "" {
		t.Errorf("an unknown nonce: %q", got)
	}
}

// A discovery port that is taken is bound in a later round.
func TestDiscoveryListenRetries(t *testing.T) {
	busy, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		t.Fatal(err)
	}
	port := busy.LocalAddr().(*net.UDPAddr).Port
	base := port + 1 // DiscoveryPorts: base-1 is taken
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e := &Engine{}
	e.discoveryListen(ctx, base)
	d := &e.fabric.disc
	if d.conns[port] != nil || !d.failed[port] {
		t.Fatalf("bound a taken port: %v %v", d.conns, d.failed)
	}
	busy.Close()
	e.discoveryListen(ctx, base)
	if d.conns[port] == nil {
		t.Fatalf("did not bind %d once it was free", port)
	}
}

// Both sides of a pair step through lists of the same length.
func TestPunchSteps(t *testing.T) {
	a := punchCands{Reflexive: "198.51.100.7:40001", LAN: "192.168.1.10:52003"}
	b := punchCands{Reflexive: "203.0.113.9:40002", LAN: "192.168.7.4:52001"}
	sameNAT := punchCands{Reflexive: "198.51.100.7:40009", LAN: "192.168.1.11:52001"}
	for _, c := range []struct {
		name         string
		mine, theirs punchCands
		configured   string
		want         []string
	}{
		{"two NATs", a, b, "203.0.113.9:52001", []string{"203.0.113.9:40002", "203.0.113.9:52001"}},
		{"one NAT", a, sameNAT, "198.51.100.7:52001", []string{"192.168.1.11:52001", "198.51.100.7:40009", "198.51.100.7:52001"}},
		{"peer without reflexive", a, punchCands{}, "203.0.113.9:52001", []string{"203.0.113.9:52001", "203.0.113.9:52001"}},
		{"nothing known", punchCands{}, punchCands{}, "203.0.113.9:52001", []string{"203.0.113.9:52001"}},
		{"peer without address", punchCands{}, b, "", []string{"203.0.113.9:40002", ""}},
		{"peer behind symmetric NAT", a, punchCands{Reflexive: "203.0.113.9:40002", Kind: NATSymmetric}, "203.0.113.9:52001", []string{"203.0.113.9:52001"}},
	} {
		got := punchSteps(c.mine, c.theirs, c.configured)
		back := punchSteps(c.theirs, c.mine, "x")
		if fmt.Sprint(got) != fmt.Sprint(c.want) || len(back) != len(got) {
			t.Errorf("%s: %v (the other side: %d steps), want %v", c.name, got, len(back), c.want)
		}
	}
}

// A punch is blind, and tried again soon, while the peer's discovery has
// no result: none at all, or no answer from the anchors yet.
func TestPunchBlindToPeerWithoutResult(t *testing.T) {
	for kind, want := range map[string]bool{"": true, NATNoAnswer: true, NATNoAnchor: true, NATUnknown: true,
		NATPreservesPort: false, NATSymmetric: false} {
		if got := blindTo(punchCands{Kind: kind}); got != want {
			t.Errorf("blindTo(%q) = %v, want %v", kind, got, want)
		}
	}
}
