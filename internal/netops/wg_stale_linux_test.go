//go:build linux

package netops

import (
	"net"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// TestStaleEndpoint: a name's new address replaces a peer's endpoint only
// once the peer has gone quiet; a live session that roamed is left alone.
func TestStaleEndpoint(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	want := &net.UDPAddr{IP: net.ParseIP("198.51.100.9"), Port: 51820}
	old := &net.UDPAddr{IP: net.ParseIP("198.51.100.7"), Port: 51820}
	for name, c := range map[string]struct {
		have wgtypes.Peer
		set  bool
	}{
		"already there":       {wgtypes.Peer{Endpoint: want}, false},
		"never connected":     {wgtypes.Peer{Endpoint: old}, true},
		"no endpoint yet":     {wgtypes.Peer{}, true},
		"quiet at the old":    {wgtypes.Peer{Endpoint: old, LastHandshakeTime: now.Add(-3 * time.Minute)}, true},
		"live at another one": {wgtypes.Peer{Endpoint: old, LastHandshakeTime: now.Add(-30 * time.Second)}, false},
	} {
		if got := staleEndpoint(c.have, want, now); got != c.set {
			t.Errorf("%s: %v, want %v", name, got, c.set)
		}
	}
}
