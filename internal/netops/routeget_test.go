//go:build linux

package netops

import (
	"net/netip"
	"testing"
)

// The loopback address is delivered to this node, and asking needs no
// privilege.
func TestRouteToLoopbackIsLocal(t *testing.T) {
	d, err := RouteTo(netip.MustParseAddr("127.0.0.1"), netip.Addr{}, "")
	if err != nil {
		t.Skipf("no netlink here: %v", err)
	}
	if d.Kind != "local" || d.Iface != "lo" {
		t.Fatalf("127.0.0.1: %+v", d)
	}
}
