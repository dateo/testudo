package svcrender

import (
	"net"
	"net/netip"
	"slices"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
)

// Names of access resources (docs/decisions/0036-access-by-name.md, DA3):
// the resolver that answers on a WireGuard tunnel's device answers them to
// the tunnel's clients, in a view of their own. The node itself and the
// other networks keep the real answers: the node resolves the target
// hosts' names, and a virtual address is reachable through a tunnel only.
// A resource reached by a virtual address is answered with it (the IPv6
// one only when the target has an IPv6 address the model knows); one
// reached directly with its target address; an https resource with the
// proxy's address in the tunnel's zone. Every user of the tunnel
// resolves every name; the packet filter decides what they reach.

// AccessView names the resolver's view for the tunnels' clients.
const AccessView = "testudo-access"

type accessName struct {
	name  string
	addrs []net.IP
}

// gatherAccessNames collects the names when the resolver answers on a
// tunnel of this node.
func (r *renderer) gatherAccessNames() {
	if r.resolver == nil {
		return
	}
	listens := model.IDs(r.resolver.Interfaces)
	var clients []string
	// The proxy's address in each tunnel zone, for https resources: the
	// tunnel's own address, unless the proxy service names one.
	tunnelAddr := map[string][]net.IP{} // zone -> the tunnels' addresses
	for _, t := range effective[*model.WGTunnel](r, model.KindWGTunnel) {
		if !t.Enabled || !slices.Contains(listens, t.Device) {
			continue
		}
		for _, a := range t.Addresses {
			if ip, _, err := net.ParseCIDR(a); err == nil {
				tunnelAddr[t.Zone.ID] = append(tunnelAddr[t.Zone.ID], ip)
			}
		}
		for _, a := range t.Addresses {
			if p, err := netip.ParsePrefix(a); err == nil {
				clients = append(clients, p.Masked().String())
			}
		}
	}
	if len(clients) == 0 {
		return
	}
	services := map[string]*model.LBService{}
	for _, svc := range effective[*model.LBService](r, model.KindLBService) {
		services[svc.ID] = svc
	}
	hosts := map[string]*model.Host{}
	for _, h := range effective[*model.Host](r, model.KindHost) {
		hosts[h.ID] = h
	}
	for _, res := range effective[*model.AccessResource](r, model.KindAccessResource) {
		if len(res.Names) == 0 {
			continue
		}
		// The target's single addresses the model knows, per family.
		known := map[bool]net.IP{}
		var cand []string
		if res.Target != "" {
			cand = []string{res.Target}
		} else if h := hosts[res.TargetHost.ID]; h != nil {
			cand = h.Addresses
		}
		for _, c := range cand {
			if a, err := netip.ParseAddr(strings.TrimSuffix(strings.TrimSuffix(c, "/32"), "/128")); err == nil && known[a.Is6()] == nil {
				known[a.Is6()] = net.IP(a.AsSlice())
			}
		}
		var addrs []net.IP
		switch res.EffectiveReach() {
		case model.ReachProxy:
			seen := map[string]bool{}
			for _, l := range res.Listeners {
				svc := services[l.ID]
				if svc == nil || !svc.Enabled {
					continue
				}
				list := tunnelAddr[svc.Zone.ID]
				if ip := net.ParseIP(svc.Address); ip != nil && len(list) > 0 {
					list = []net.IP{ip}
				}
				for _, ip := range list {
					if !seen[ip.String()] {
						seen[ip.String()] = true
						addrs = append(addrs, ip)
					}
				}
			}
		case model.ReachVirtual:
			for _, v := range res.VirtualAddresses {
				ip := net.ParseIP(v)
				v6 := ip.To4() == nil
				// IPv4 always (the translation may follow DNS names); IPv6
				// only toward an IPv6 target, there is no NAT between them.
				if !v6 || known[true] != nil {
					addrs = append(addrs, ip)
				}
			}
		case model.ReachDirect:
			for _, fam := range []bool{false, true} {
				if known[fam] != nil {
					addrs = append(addrs, known[fam])
				}
			}
		}
		if len(addrs) == 0 {
			continue
		}
		for _, n := range res.Names {
			r.accessNames = append(r.accessNames, accessName{strings.ToLower(strings.TrimSuffix(n, ".")), addrs})
		}
	}
	sort.Slice(r.accessNames, func(i, j int) bool { return r.accessNames[i].name < r.accessNames[j].name })
	if len(r.accessNames) > 0 {
		r.accessClients = sortedUnique(clients)
	}
}
