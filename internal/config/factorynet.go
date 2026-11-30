package config

import (
	"fmt"
	"net/netip"
	"regexp"
	"strings"
)

// FactoryNetwork is an appliance's network out of the box: the uplink
// takes its address by DHCP, the LAN port has a fixed address and hands
// out addresses, and the LAN may go out through the uplink. The appliance
// image sets it (packaging/appliance); see engine.factoryNetworkOps for
// the objects it becomes.
type FactoryNetwork struct {
	WAN        string       // the uplink's device, DHCP client
	LAN        string       // the LAN's device
	LANAddress netip.Prefix // the firewall's address on the LAN, such as 192.168.1.1/24
	// Node is this node's host name, as the engine finds itself in the
	// model (--node-name, else the host name); set at the start, not
	// parsed.
	Node string
}

var ifname = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,15}$`)

// Pool is the LAN's DHCP pool: .100 to .199 of the address's /24, as the
// network-segment wizard hands out.
func (f *FactoryNetwork) Pool() (from, to netip.Addr) {
	a := f.LANAddress.Addr().As4()
	a[3] = 100
	from = netip.AddrFrom4(a)
	a[3] = 199
	return from, netip.AddrFrom4(a)
}

// ParseFactoryNetwork reads "wan=port1,lan=port2,lan-address=192.168.1.1/24".
// Empty is no factory network.
func ParseFactoryNetwork(s string) (*FactoryNetwork, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	f := &FactoryNetwork{}
	for _, kv := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(kv), "=")
		if !ok {
			return nil, fmt.Errorf("factory network: %q is not key=value", kv)
		}
		switch k {
		case "wan":
			f.WAN = v
		case "lan":
			f.LAN = v
		case "lan-address":
			p, err := netip.ParsePrefix(v)
			if err != nil {
				return nil, fmt.Errorf("factory network: lan-address %q: %v", v, err)
			}
			f.LANAddress = p
		default:
			return nil, fmt.Errorf("factory network: unknown key %q (wan, lan, lan-address)", k)
		}
	}
	switch {
	case !ifname.MatchString(f.WAN) || !ifname.MatchString(f.LAN):
		return nil, fmt.Errorf("factory network: wan and lan are device names")
	case f.WAN == f.LAN:
		return nil, fmt.Errorf("factory network: wan and lan are the same device")
	case !f.LANAddress.IsValid() || !f.LANAddress.Addr().Is4():
		return nil, fmt.Errorf("factory network: lan-address is an IPv4 address with its prefix")
	case f.LANAddress.Bits() < 8 || f.LANAddress.Bits() > 24:
		return nil, fmt.Errorf("factory network: the LAN is /8 to /24, not /%d", f.LANAddress.Bits())
	}
	if last := f.LANAddress.Addr().As4()[3]; last >= 100 && last <= 199 {
		return nil, fmt.Errorf("factory network: %s is in the DHCP pool (.100 to .199); pick another address", f.LANAddress.Addr())
	}
	a := f.LANAddress.Addr().As4()
	ip := uint32(a[0])<<24 | uint32(a[1])<<16 | uint32(a[2])<<8 | uint32(a[3])
	host := uint32(1)<<(32-f.LANAddress.Bits()) - 1
	if ip&host == 0 || ip&host == host {
		return nil, fmt.Errorf("factory network: %s is the network's or its broadcast address", f.LANAddress.Addr())
	}
	return f, nil
}
