// Package uplink knows what a node's uplink says about the network in
// front of it: whether the address a router in front handed out by DHCP
// is in the same network as one of the node's own (then nothing gets
// through: the node cannot tell the two networks apart), a free network
// for the LAN instead, and what the router in front is (a FRITZ!Box, by
// the vendor of its MAC address). The engine raises an alert from it and
// the setup console shows it (docs/features/wizards/first-setup.md).
package uplink

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"

	"github.com/endobit/oui"
)

// Clash is an uplink address in the same network as an address of
// another interface of the node.
type Clash struct {
	Uplink string       // the uplink's device, such as port1
	Got    netip.Prefix // the address it got, such as 192.168.1.23/24
	Iface  string       // the other interface's device, such as port2
	Has    netip.Prefix // its address, such as 192.168.1.1/24
}

func (c Clash) String() string {
	return fmt.Sprintf("%s got %s from the router in front, in the same network as %s (%s)", c.Uplink, c.Got, c.Iface, c.Has)
}

// Clashes finds the uplinks' IPv4 addresses (device: addresses) that
// overlap the other interfaces' (device: addresses), in a stable order.
// Link-local addresses do not count.
func Clashes(uplinks, others map[string][]netip.Prefix) []Clash {
	var out []Clash
	for up, got := range uplinks {
		for _, g := range got {
			if !g.Addr().Is4() || g.Addr().IsLinkLocalUnicast() {
				continue
			}
			for dev, has := range others {
				if dev == up {
					continue
				}
				for _, h := range has {
					if h.Addr().Is4() && !h.Addr().IsLinkLocalUnicast() && g.Masked().Overlaps(h.Masked()) {
						out = append(out, Clash{Uplink: up, Got: g, Iface: dev, Has: h})
					}
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Uplink != out[j].Uplink {
			return out[i].Uplink < out[j].Uplink
		}
		return out[i].Iface < out[j].Iface
	})
	return out
}

// candidates are the LAN networks SuggestLAN offers, first the first: none
// of them is what a home router in Germany uses for its own network
// (FRITZ!Box 192.168.178.0/24, Speedport 192.168.2.0/24, Vodafone 192.168.0.0/24,
// o2 and many others 192.168.1.0/24, 10.0.0.0/24).
var candidates = []string{"192.168.10.1/24", "192.168.20.1/24", "192.168.30.1/24", "10.10.10.1/24", "172.20.10.1/24"}

// SuggestLAN is an address for the LAN in a network none of taken
// overlaps; the zero prefix when every candidate does.
func SuggestLAN(taken []netip.Prefix) netip.Prefix {
	for _, c := range candidates {
		p := netip.MustParsePrefix(c)
		free := true
		for _, t := range taken {
			if t.Masked().Overlaps(p.Masked()) {
				free = false
				break
			}
		}
		if free {
			return p
		}
	}
	return netip.Prefix{}
}

// RouterName names the router in front by its MAC address: "FRITZ!Box"
// for AVM's, else the vendor the IEEE registry has, else "".
func RouterName(mac string) string {
	v := oui.Vendor(mac)
	if strings.HasPrefix(v, "AVM ") {
		return "FRITZ!Box"
	}
	return v
}
