package setupconsole

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"net/netip"
	"os"
	"path/filepath"
	"strings"

	"github.com/noahzmr/testudo/internal/uplink"
)

// Uplink is a port that takes its address by DHCP, as the screen shows
// it: what it got, from which router, and whether that clashes with
// another port's network.
type Uplink struct {
	Device  string
	Addr    string // its IPv4 address with the prefix; "" while it waits
	Gateway string // the router in front, from the default route
	Router  string // what the router is (FRITZ!Box, by its MAC), or ""
	// Clash says the address is in the same network as another port's;
	// Suggest is a free network for that port then.
	Clash, Suggest string
}

// uplinks finds the DHCP ports and what is in front of them.
func (s Source) uplinks(ports []Port) []Uplink {
	proc := s.ProcNet
	if proc == "" {
		proc = "/proc/net"
	}
	gws := defaultGateways(filepath.Join(proc, "route"))
	macs := neighbours(filepath.Join(proc, "arp"))
	ups, others := map[string][]netip.Prefix{}, map[string][]netip.Prefix{}
	var taken []netip.Prefix
	for _, p := range ports {
		var ps []netip.Prefix
		for _, a := range p.Addrs {
			if pf, err := netip.ParsePrefix(a); err == nil {
				ps = append(ps, pf)
			}
		}
		taken = append(taken, ps...)
		if p.Iface != nil && p.Iface.DHCP {
			ups[p.Device] = ps
		} else {
			others[p.Device] = ps
		}
	}
	var out []Uplink
	for _, p := range ports {
		if p.Iface == nil || !p.Iface.DHCP {
			continue
		}
		u := Uplink{Device: p.Device, Gateway: gws[p.Device]}
		for _, pf := range ups[p.Device] {
			if pf.Addr().Is4() {
				u.Addr = pf.String()
				break
			}
		}
		if mac := macs[u.Gateway]; mac != "" {
			u.Router = uplink.RouterName(mac)
		}
		if cs := uplink.Clashes(map[string][]netip.Prefix{p.Device: ups[p.Device]}, others); len(cs) > 0 {
			u.Clash = cs[0].String()
			if sg := uplink.SuggestLAN(taken); sg.IsValid() {
				u.Suggest = cs[0].Iface + " " + sg.String()
			}
		}
		out = append(out, u)
	}
	return out
}

// defaultGateways reads the IPv4 default routes' gateways by device from
// /proc/net/route (addresses in hex, in the host's byte order: little
// endian on the appliance).
func defaultGateways(file string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(file)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 3 || fs[1] != "00000000" || fs[2] == "00000000" {
			continue
		}
		b, err := hex.DecodeString(fs[2])
		if err != nil || len(b) != 4 {
			continue
		}
		var a [4]byte
		binary.BigEndian.PutUint32(a[:], binary.LittleEndian.Uint32(b))
		if _, ok := out[fs[0]]; !ok {
			out[fs[0]] = netip.AddrFrom4(a).String()
		}
	}
	return out
}

// neighbours reads the IPv4 neighbours' MAC addresses by address from
// /proc/net/arp.
func neighbours(file string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(file)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) >= 4 && fs[3] != "00:00:00:00:00:00" && strings.Count(fs[3], ":") == 5 {
			out[fs[0]] = fs[3]
		}
	}
	return out
}
