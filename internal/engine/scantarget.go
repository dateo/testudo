package engine

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/model"
)

// maxScanAddresses is what a scan covers at most: a /16.
const maxScanAddresses = 1 << 16

// ifaceNets are the IPv4 networks of a kernel device; a variable for the
// tests.
var ifaceNets = func(dev string) ([]netip.Prefix, error) {
	ifc, err := net.InterfaceByName(dev)
	if err != nil {
		return nil, errors.New("no such interface on this node")
	}
	addrs, err := ifc.Addrs()
	if err != nil {
		return nil, err
	}
	var out []netip.Prefix
	for _, a := range addrs {
		n, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip, ok := netip.AddrFromSlice(n.IP)
		if !ok || !ip.Unmap().Is4() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		bits, _ := n.Mask.Size()
		out = append(out, netip.PrefixFrom(ip.Unmap(), bits).Masked())
	}
	return out, nil
}

// scanTarget checks what a scan is to cover and turns an interface or a
// zone into its IPv4 networks on this node, space-separated. IPv6
// networks of an interface are a /64 and too large to sweep.
func (e *Engine) scanTarget(t string) (string, error) {
	t = strings.TrimSpace(t)
	if _, err := netip.ParseAddr(t); err == nil {
		return discovery.ScanTarget(t)
	}
	if strings.Contains(t, "/") {
		return discovery.ScanTarget(t)
	}
	var devs []string
	what := "interface " + t
	if zone, ok := strings.CutPrefix(t, "zone:"); ok {
		what = "zone " + zone
		devs = e.zoneDevices(zone)
		if devs == nil {
			return "", fmt.Errorf("no zone %q with an interface on this node", zone)
		}
	} else {
		devs = []string{t}
	}
	var nets []netip.Prefix
	for _, d := range devs {
		ns, err := ifaceNets(d)
		if err != nil {
			return "", fmt.Errorf("%s: %v", what, err)
		}
		nets = append(nets, ns...)
	}
	sort.Slice(nets, func(i, j int) bool { return nets[i].String() < nets[j].String() })
	nets = compactPrefixes(nets)
	if len(nets) == 0 {
		return "", fmt.Errorf("%s has no IPv4 network to scan", what)
	}
	total := 0
	var out []string
	for _, n := range nets {
		total += 1 << (32 - n.Bits())
		out = append(out, n.String())
	}
	if total > maxScanAddresses {
		return "", fmt.Errorf("%s covers %d addresses (%s); a scan takes at most a /16", what, total, strings.Join(out, ", "))
	}
	return strings.Join(out, " "), nil
}

// zoneDevices are the devices of the zone's interfaces on this node; nil
// when the zone has none here.
func (e *Engine) zoneDevices(name string) []string {
	if e.conf.store == nil {
		return nil
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	var zoneID string
	for _, o := range st.List(model.KindZone) {
		if o.GetMeta().Name == name {
			zoneID = o.GetMeta().ID
		}
	}
	if zoneID == "" {
		return nil
	}
	var devs []string
	for _, o := range st.List(model.KindInterface) {
		i := o.(*model.Interface)
		if i.Zone.ID == zoneID && model.AppliesTo(i, site, node) && i.Device != "" {
			devs = append(devs, i.Device)
		}
	}
	return devs
}

// compactPrefixes drops duplicates and networks inside another of the
// sorted list.
func compactPrefixes(in []netip.Prefix) []netip.Prefix {
	var out []netip.Prefix
	for _, p := range in {
		inside := false
		for _, q := range in {
			if q != p && q.Bits() < p.Bits() && q.Contains(p.Addr()) {
				inside = true
			}
		}
		if !inside && (len(out) == 0 || out[len(out)-1] != p) {
			out = append(out, p)
		}
	}
	return out
}
