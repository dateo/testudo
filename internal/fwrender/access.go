package fwrender

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/model"
)

// Access by name (docs/decisions/0036-access-by-name.md, DA2): a resource
// reached by a virtual address is translated to its target in prerouting,
// for the peers a policy or grant allows; the forward chain accepts what
// was translated. Traffic to the virtual pools that nothing translated is
// dropped, so a virtual address never leaves the node.

// accessMapPrefix names the maps of resources whose target follows DNS
// names: virtual address -> the target's first address.
const accessMapPrefix = "am"

func accessMaps(res *model.AccessResource) (string, string) {
	return ident(accessMapPrefix+"4", &res.Meta), ident(accessMapPrefix+"6", &res.Meta)
}

// isMap reports whether a run-time element list belongs to a map.
func isMap(name string) bool {
	return strings.HasPrefix(name, accessMapPrefix+"4_") || strings.HasPrefix(name, accessMapPrefix+"6_")
}

// virtualAddr is the resource's virtual address of a family, or "".
func virtualAddr(res *model.AccessResource, v6 bool) string {
	for _, a := range res.VirtualAddresses {
		if isV6(a) == v6 {
			return a
		}
	}
	return ""
}

// targetHost is the host object a resource names as its target, when it
// is in effect here.
func (r *renderer) targetHost(res *model.AccessResource) *model.Host {
	if res.TargetHost.ID == "" {
		return nil
	}
	return r.hosts[res.TargetHost.ID]
}

// virtualTarget is the virtual address of a family and what it is
// translated to: the target address, the first static address of the
// target host, or the lookup in the map its DNS names fill. Empty when the
// resource has no target of that family (no NAT between the families).
func (r *renderer) virtualTarget(res *model.AccessResource, v6 bool) (vip, to string) {
	if vip = virtualAddr(res, v6); vip == "" {
		return "", ""
	}
	fam := "ip"
	if v6 {
		fam = "ip6"
	}
	if res.Target != "" {
		if p, err := netip.ParsePrefix(res.Target); err == nil && !p.IsSingleIP() {
			return "", "" // a network is not a virtual address's target (refused by the model)
		}
		if isV6(res.Target) == v6 {
			return vip, strings.TrimSuffix(strings.TrimSuffix(res.Target, "/32"), "/128")
		}
		return "", ""
	}
	h := r.targetHost(res)
	if h == nil {
		return "", ""
	}
	if len(h.FQDNs) > 0 {
		m4, m6 := accessMaps(res)
		if v6 {
			return vip, fam + " daddr map @" + m6
		}
		return vip, fam + " daddr map @" + m4
	}
	if first := firstAddr(hostAddrs(h)); first[v6] != "" {
		return vip, first[v6]
	}
	return "", ""
}

// firstAddr is the first single address of each family (Q4 of the ADR:
// a target with several addresses is translated to its first).
func firstAddr(v4, v6 []string) map[bool]string {
	out := map[bool]string{}
	for fam, list := range map[bool][]string{false: v4, true: v6} {
		for _, a := range list {
			if p, err := netip.ParsePrefix(a); err == nil {
				if p.IsSingleIP() {
					out[fam] = p.Addr().String()
					break
				}
				continue
			}
			if ad, err := netip.ParseAddr(a); err == nil {
				out[fam] = ad.String()
				break
			}
		}
	}
	return out
}

// directTargets is the destination match of a resource reached at its
// target address and its more targets (ADR 0041): one alternative per
// typed or static set and per run-time set. A target host alone is always
// reached by a virtual address (the model refuses it directly).
func (r *renderer) directTargets(res *model.AccessResource, v6 bool) []string {
	out := directTarget(res, v6)
	if len(res.Targets) > 0 && !res.FollowLookups {
		t4, t6, _ := r.addrTerms("daddr", res.TargetRefs(), res.TargetNets())
		if v6 {
			out = append(out, t6...)
		} else {
			out = append(out, t4...)
		}
	}
	return out
}

func directTarget(res *model.AccessResource, v6 bool) []string {
	if res.FollowLookups {
		// The pairs of a peer and an address its own lookups answered.
		l4, l6 := lookupSets(res)
		if v6 {
			return []string{"ip6 saddr . ip6 daddr @" + l6}
		}
		return []string{"ip saddr . ip daddr @" + l4}
	}
	if res.Target == "" || isV6(res.Target) != v6 {
		return nil
	}
	if v6 {
		return []string{"ip6 daddr " + res.Target}
	}
	return []string{"ip daddr " + res.Target}
}

// accessMapsDecl declares the maps of the resources reached by a virtual
// address whose target host follows DNS names, and returns their content:
// the virtual address to the target's first address now.
func (r *renderer) accessMapsDecl(dyn map[string][]string) {
	var list []*model.AccessResource
	for _, res := range effective[*model.AccessResource](r, model.KindAccessResource) {
		if h := r.targetHost(res); h != nil && len(h.FQDNs) > 0 && res.EffectiveReach() == model.ReachVirtual {
			list = append(list, res)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	for _, res := range list {
		h := r.targetHost(res)
		v4, v6 := hostAddrs(h)
		for _, e := range r.opt.Elements[h.ID] {
			if isV6(e) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		first := firstAddr(v4, v6)
		m4, m6 := accessMaps(res)
		for _, m := range []struct {
			name, typ string
			v6        bool
		}{{m4, "ipv4_addr : ipv4_addr", false}, {m6, "ipv6_addr : ipv6_addr", true}} {
			fmt.Fprintf(&r.b, "\tmap %s {\n\t\ttype %s\n\t}\n", m.name, m.typ)
			dyn[m.name] = nil
			if vip, to := virtualAddr(res, m.v6), first[m.v6]; vip != "" && to != "" {
				dyn[m.name] = []string{vip + " : " + to}
			}
		}
	}
}

// virtualPoolDrop drops forwarded traffic to the virtual pools that was
// not translated: an address no grant opens never reaches a route.
func (r *renderer) virtualPoolDrop() []string {
	var settings *model.AccessSettings
	needed := false
	for _, s := range effective[*model.AccessSettings](r, model.KindAccessSettings) {
		settings, needed = s, true
		break
	}
	for _, res := range effective[*model.AccessResource](r, model.KindAccessResource) {
		needed = needed || len(res.VirtualAddresses) > 0
	}
	if !needed {
		return nil
	}
	v4, v6 := settings.Pools()
	var out []string
	if v4.IsValid() {
		out = append(out, fmt.Sprintf(`ip daddr %s counter drop comment "access:virtual-pool"`, v4))
	}
	if v6.IsValid() {
		out = append(out, fmt.Sprintf(`ip6 daddr %s counter drop comment "access:virtual-pool"`, v6))
	}
	return out
}

// LookupKey is the key of a resource's run-time pairs in Options.Elements:
// "peer . address", each opened by the peer's own lookup (ADR 0036, DA5).
func LookupKey(resourceID string) string { return "lookups:" + resourceID }

func lookupSets(res *model.AccessResource) (string, string) {
	return ident("lk4", &res.Meta), ident("lk6", &res.Meta)
}

// lookupSetsDecl declares the pair sets of the resources that follow
// lookups, filled at run time.
func (r *renderer) lookupSetsDecl(dyn map[string][]string) {
	list := effective[*model.AccessResource](r, model.KindAccessResource)
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	for _, res := range list {
		if !res.FollowLookups {
			continue
		}
		var v4, v6 []string
		for _, e := range r.opt.Elements[LookupKey(res.ID)] {
			if isV6(strings.TrimSpace(strings.SplitN(e, " . ", 2)[0])) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		l4, l6 := lookupSets(res)
		r.set(l4, "ipv4_addr . ipv4_addr", false, nil, false)
		r.set(l6, "ipv6_addr . ipv6_addr", false, nil, false)
		dyn[l4], dyn[l6] = uniq(v4), uniq(v6)
	}
}
