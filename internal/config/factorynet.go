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
	// WiFi is the Wi-Fi card's device (the appliance's .link names it
	// wifi0); empty is none. WiFiAddress is the firewall's address in the
	// Wi-Fi zone, 192.168.50.1/24 unless set. The Wi-Fi zone is made only
	// when WiFiPresent: the engine sets it at the start when the device
	// is there and is a Wi-Fi device (a box without the card gets no
	// zone for it).
	WiFi        string
	WiFiAddress netip.Prefix
	WiFiPresent bool
	// Node is this node's host name, as the engine finds itself in the
	// model (--node-name, else the host name); set at the start, not
	// parsed.
	Node string
}

var ifname = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,15}$`)

// Pool is the LAN's DHCP pool: .100 to .199 of the address's /24, as the
// network-segment wizard hands out.
func (f *FactoryNetwork) Pool() (from, to netip.Addr) { return PoolOf(f.LANAddress) }

// PoolOf is .100 to .199 of an address's /24.
func PoolOf(p netip.Prefix) (from, to netip.Addr) {
	a := p.Addr().As4()
	a[3] = 100
	from = netip.AddrFrom4(a)
	a[3] = 199
	return from, netip.AddrFrom4(a)
}

// defaultWiFiAddress is the Wi-Fi zone's address when wifi-address is
// not given.
var defaultWiFiAddress = netip.MustParsePrefix("192.168.50.1/24")

// ParseFactoryNetwork reads "wan=port1,lan=port2,lan-address=192.168.1.1/24",
// optionally with ",wifi=wifi0" and ",wifi-address=192.168.50.1/24".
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
		case "wifi":
			f.WiFi = v
		case "wifi-address":
			p, err := netip.ParsePrefix(v)
			if err != nil {
				return nil, fmt.Errorf("factory network: wifi-address %q: %v", v, err)
			}
			f.WiFiAddress = p
		default:
			return nil, fmt.Errorf("factory network: unknown key %q (wan, lan, lan-address, wifi, wifi-address)", k)
		}
	}
	switch {
	case !ifname.MatchString(f.WAN) || !ifname.MatchString(f.LAN):
		return nil, fmt.Errorf("factory network: wan and lan are device names")
	case f.WAN == f.LAN:
		return nil, fmt.Errorf("factory network: wan and lan are the same device")
	}
	if err := checkSegment("lan-address", "LAN", f.LANAddress); err != nil {
		return nil, err
	}
	if f.WiFi == "" {
		if f.WiFiAddress.IsValid() {
			return nil, fmt.Errorf("factory network: wifi-address without wifi")
		}
		return f, nil
	}
	if !f.WiFiAddress.IsValid() {
		f.WiFiAddress = defaultWiFiAddress
	}
	switch {
	case !ifname.MatchString(f.WiFi):
		return nil, fmt.Errorf("factory network: wifi is a device name")
	case f.WiFi == f.WAN || f.WiFi == f.LAN:
		return nil, fmt.Errorf("factory network: wifi is the device of wan or lan")
	}
	if err := checkSegment("wifi-address", "Wi-Fi", f.WiFiAddress); err != nil {
		return nil, err
	}
	if f.WiFiAddress.Masked().Overlaps(f.LANAddress.Masked()) {
		return nil, fmt.Errorf("factory network: the Wi-Fi network %s overlaps the LAN %s", f.WiFiAddress.Masked(), f.LANAddress.Masked())
	}
	return f, nil
}

// checkSegment checks a segment's address: IPv4 with its prefix, /8 to
// /24, not in the DHCP pool, not the network's or the broadcast address.
func checkSegment(key, name string, p netip.Prefix) error {
	switch {
	case !p.IsValid() || !p.Addr().Is4():
		return fmt.Errorf("factory network: %s is an IPv4 address with its prefix", key)
	case p.Bits() < 8 || p.Bits() > 24:
		return fmt.Errorf("factory network: the %s is /8 to /24, not /%d", name, p.Bits())
	}
	if last := p.Addr().As4()[3]; last >= 100 && last <= 199 {
		return fmt.Errorf("factory network: %s is in the DHCP pool (.100 to .199); pick another address", p.Addr())
	}
	a := p.Addr().As4()
	ip := uint32(a[0])<<24 | uint32(a[1])<<16 | uint32(a[2])<<8 | uint32(a[3])
	host := uint32(1)<<(32-p.Bits()) - 1
	if ip&host == 0 || ip&host == host {
		return fmt.Errorf("factory network: %s is the network's or its broadcast address", p.Addr())
	}
	return nil
}
