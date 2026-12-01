package engine

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/netops"
)

// Behind a FRITZ!Box the factory network's uplink gets 192.168.178.x:
// no warning. Behind a router that uses 192.168.1.0/24 itself it clashes
// with the LAN, and the warning names a free network for the LAN.
func TestUplinkClashMessages(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	e.cfg.NodeName = "testudo" // the factory network's node
	seedFactory(t, e.conf.store, factory(t))
	st := e.conf.store.Current()
	site, node := e.locate(st)
	kernel := func(wan string) []netops.IfaceInfo {
		return []netops.IfaceInfo{{Name: "port1", Addrs: []string{wan}}, {Name: "port2", Addrs: []string{"192.168.1.1/24"}}}
	}
	if got := uplinkClashMessages(st, site, node, kernel("192.168.178.20/24")); len(got) != 0 {
		t.Errorf("behind a FRITZ!Box: %v, want none", got)
	}
	got := uplinkClashMessages(st, site, node, kernel("192.168.1.23/24"))
	if len(got) != 1 || !strings.Contains(got[0], "port1 got 192.168.1.23/24") || !strings.Contains(got[0], "port2 (192.168.1.1/24)") ||
		!strings.Contains(got[0], "such as 192.168.10.1/24") {
		t.Errorf("behind a router on the LAN's network: %v", got)
	}
}
