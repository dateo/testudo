package setupconsole

import (
	"fmt"
	"net/netip"
	"strings"
)

// Scope is the part of a DHCP scope that follows its interface's address.
type Scope struct {
	Name         string
	Subnet       string
	Pools        []string
	Router       string
	DNSServers   []string
	NTPServers   []string
	Reservations []string // the reservations' fixed addresses ("" for one that follows a host)
}

// Readdress moves a DHCP scope from the network of old to the network of
// next: every address of the old network (pools, router, DNS and NTP
// servers, reservations) keeps its place in the network, so .100 to .199
// stays .100 to .199 and the old interface address becomes the new one.
// Addresses outside the old network (a DNS server elsewhere) stay. It
// refuses what would not fit: an address beyond the new network, or a
// pool or reservation over the interface's new address.
func Readdress(s Scope, old, next netip.Prefix) (Scope, error) {
	oldNet, newNet := old.Masked(), next.Masked()
	if s.Subnet != oldNet.String() {
		return s, fmt.Errorf("DHCP scope %s serves %s, not the interface's network %s: change it in the Web UI", s.Name, s.Subnet, oldNet)
	}
	move := func(a netip.Addr) (netip.Addr, error) {
		if !oldNet.Contains(a) {
			return a, nil
		}
		off := offset(oldNet.Addr(), a)
		b := add(newNet.Addr(), off)
		if !newNet.Contains(b) || off >= hosts(newNet)+1 {
			return a, fmt.Errorf("%s has no place in %s (DHCP scope %s)", a, newNet, s.Name)
		}
		return b, nil
	}
	moveStr := func(v string) (string, error) {
		a, err := netip.ParseAddr(v)
		if err != nil {
			return v, nil // not an address: left as it is
		}
		b, err := move(a)
		return b.String(), err
	}
	out := Scope{Name: s.Name, Subnet: newNet.String()}
	for _, p := range s.Pools {
		lo, hi, ok := strings.Cut(p, "-")
		a, err1 := netip.ParseAddr(strings.TrimSpace(lo))
		b, err2 := netip.ParseAddr(strings.TrimSpace(hi))
		if !ok || err1 != nil || err2 != nil {
			return s, fmt.Errorf("DHCP scope %s: pool %q is not a range", s.Name, p)
		}
		na, err := move(a)
		if err != nil {
			return s, err
		}
		nb, err := move(b)
		if err != nil {
			return s, err
		}
		if na.Compare(next.Addr()) <= 0 && next.Addr().Compare(nb) <= 0 {
			return s, fmt.Errorf("DHCP scope %s: the pool %s-%s would hold the interface's address %s", s.Name, na, nb, next.Addr())
		}
		out.Pools = append(out.Pools, na.String()+"-"+nb.String())
	}
	var err error
	if s.Router != "" {
		if out.Router, err = moveStr(s.Router); err != nil {
			return s, err
		}
	}
	for _, list := range []struct{ in, out *[]string }{{&s.DNSServers, &out.DNSServers}, {&s.NTPServers, &out.NTPServers}} {
		for _, v := range *list.in {
			nv, err := moveStr(v)
			if err != nil {
				return s, err
			}
			*list.out = append(*list.out, nv)
		}
	}
	for _, v := range s.Reservations {
		if v == "" {
			out.Reservations = append(out.Reservations, v)
			continue
		}
		nv, err := moveStr(v)
		if err != nil {
			return s, err
		}
		if nv == next.Addr().String() {
			return s, fmt.Errorf("DHCP scope %s: a reservation would take the interface's address %s", s.Name, nv)
		}
		out.Reservations = append(out.Reservations, nv)
	}
	return out, nil
}

// ParseLANAddress checks an interface address typed on the console: IPv4
// with its prefix, a host of its network, /8 to /30.
func ParseLANAddress(v string) (netip.Prefix, error) {
	p, err := netip.ParsePrefix(strings.TrimSpace(v))
	if err != nil || !p.Addr().Is4() {
		return p, fmt.Errorf("an IPv4 address with its prefix, such as 192.168.1.1/24")
	}
	if p.Bits() < 8 || p.Bits() > 30 {
		return p, fmt.Errorf("the prefix is /8 to /30")
	}
	if off := offset(p.Masked().Addr(), p.Addr()); off == 0 || off == hosts(p.Masked())+1 {
		return p, fmt.Errorf("%s is the network's or its broadcast address", p.Addr())
	}
	return p, nil
}

func u32(a netip.Addr) uint32 {
	b := a.As4()
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

func offset(base, a netip.Addr) uint32 { return u32(a) - u32(base) }

func add(base netip.Addr, off uint32) netip.Addr {
	v := u32(base) + off
	return netip.AddrFrom4([4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)})
}

// hosts is the number of host addresses of an IPv4 network.
func hosts(n netip.Prefix) uint32 { return uint32(1)<<(32-n.Bits()) - 2 }
