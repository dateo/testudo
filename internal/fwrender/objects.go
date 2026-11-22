package fwrender

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/services"
)

// Hosts, services and their groups in rules (ADR 0009).

// loadObjects reads the hosts, services and groups that apply to the node.
func (r *renderer) loadObjects() {
	r.hosts, r.hostGroups = map[string]*model.Host{}, map[string]*model.HostGroup{}
	r.services, r.serviceGroups = map[string]*model.Service{}, map[string]*model.ServiceGroup{}
	for _, h := range effective[*model.Host](r, model.KindHost) {
		r.hosts[h.ID] = h
	}
	for _, g := range effective[*model.HostGroup](r, model.KindHostGroup) {
		r.hostGroups[g.ID] = g
	}
	for _, s := range effective[*model.Service](r, model.KindService) {
		r.services[s.ID] = s
	}
	for _, g := range effective[*model.ServiceGroup](r, model.KindServiceGroup) {
		r.serviceGroups[g.ID] = g
	}
}

// hostSets names the sets of a host whose addresses follow its DNS names.
func hostSets(h *model.Host) (string, string) { return ident("h4", &h.Meta), ident("h6", &h.Meta) }

// addrOf is what an address reference stands for: static addresses per
// family, and the named sets of the dynamic ones it contains (aliases
// filled at run time, hosts with DNS names).
func (r *renderer) addrOf(id string, seen map[string]bool) (v4, v6 []string, named [][2]string) {
	if seen[id] {
		return
	}
	seen[id] = true
	if a := r.aliases[id]; a != nil {
		if dynamic(a) {
			return nil, nil, [][2]string{{ident("a4", &a.Meta), ident("a6", &a.Meta)}}
		}
		v4, v6, _ = r.aliasContent(a, map[string]bool{})
		return
	}
	if h := r.hosts[id]; h != nil {
		if len(h.FQDNs) > 0 {
			n4, n6 := hostSets(h)
			return nil, nil, [][2]string{{n4, n6}}
		}
		for _, a := range h.Addresses {
			if isV6(a) {
				v6 = append(v6, a)
			} else {
				v4 = append(v4, a)
			}
		}
		return
	}
	if g := r.hostGroups[id]; g != nil {
		for _, m := range g.Members {
			a4, a6, n := r.addrOf(m.ID, seen)
			v4, v6, named = append(v4, a4...), append(v6, a6...), append(named, n...)
		}
	}
	return
}

// hostAddrs are the static addresses of a host, per family.
func hostAddrs(h *model.Host) (v4, v6 []string) {
	for _, a := range h.Addresses {
		if isV6(a) {
			v6 = append(v6, a)
		} else {
			v4 = append(v4, a)
		}
	}
	return
}

// hostSetsDecl declares the sets of the hosts with DNS names: their static
// addresses in the declaration, the resolved ones at run time.
func (r *renderer) hostSetsDecl(dyn map[string][]string) {
	for _, id := range sortedKeys(r.hosts, func(id string) string { return r.hosts[id].Name }) {
		h := r.hosts[id]
		if len(h.FQDNs) == 0 {
			continue
		}
		v4, v6 := hostAddrs(h)
		for _, e := range r.opt.Elements[h.ID] {
			if isV6(e) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		n4, n6 := hostSets(h)
		r.set(n4, "ipv4_addr", true, nil, false)
		r.set(n6, "ipv6_addr", true, nil, false)
		dyn[n4], dyn[n6] = uniq(v4), uniq(v6)
	}
}

// alt is one protocol alternative of a rule: what it matches of the
// protocol and ports, and, for a service bound to hosts, the destination
// addresses it adds.
type alt struct {
	match      string
	dst4, dst6 []string
	bound      bool
}

// serviceAlts are a rule's protocol alternatives from its services and
// service groups; services of one protocol with ports only merge into one
// set. A rule of one protocol keeps only its services of that protocol
// (a tcp rule with a tcp+udp service matches its tcp ports). Nil means
// the rule has no services.
func (r *renderer) serviceAlts(refs []model.ObjRef, ruleProto string) []alt {
	var svcs []*model.Service
	seen := map[string]bool{}
	var walk func(id string)
	walk = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		if s := r.services[id]; s != nil {
			svcs = append(svcs, s)
		}
		if g := r.serviceGroups[id]; g != nil {
			for _, m := range g.Members {
				walk(m.ID)
			}
			for _, name := range g.Catalog {
				svcs = append(svcs, catalogServices(name)...)
			}
		}
	}
	for _, ref := range refs {
		if r.aliases[ref.ID] == nil {
			walk(ref.ID)
		}
	}
	if len(svcs) == 0 {
		return nil
	}
	merged := map[string][]string{}
	var out []alt
	for _, s := range svcs {
		for _, p := range narrow(s.Protocol, ruleProto) {
			plain := len(s.Hosts) == 0 && len(s.SourcePorts) == 0 && s.ICMPType == "" && len(s.Ports) > 0
			if plain {
				merged[p] = append(merged[p], s.Ports...)
				continue
			}
			a := alt{match: protoTerm(p, s.Ports, s.SourcePorts, s.ICMPType)}
			if len(s.Hosts) > 0 {
				a.bound = true
				for _, h := range s.Hosts {
					v4, v6, named := r.addrOf(h.ID, map[string]bool{})
					a.dst4, a.dst6 = append(a.dst4, v4...), append(a.dst6, v6...)
					for _, n := range named {
						a.dst4, a.dst6 = append(a.dst4, "@"+n[0]), append(a.dst6, "@"+n[1])
					}
				}
			}
			out = append(out, a)
		}
	}
	for _, p := range []string{"tcp", "udp", "sctp"} {
		if ports := uniq(merged[p]); len(ports) > 0 {
			out = append([]alt{{match: protoTerm(p, ports, nil, "")}}, out...)
		}
	}
	return out
}

// protoTerm matches one protocol with its ports, source ports or ICMP type.
func protoTerm(proto string, ports, sports []string, icmpType string) string {
	switch proto {
	case "any":
		return ""
	case "icmp", "icmpv6":
		if icmpType != "" {
			return proto + " type " + icmpType
		}
		return "meta l4proto " + proto
	}
	var t []string
	if len(sports) > 0 {
		t = append(t, fmt.Sprintf("%s sport { %s }", proto, strings.Join(uniq(sports), ", ")))
	}
	if len(ports) > 0 {
		t = append(t, fmt.Sprintf("%s dport { %s }", proto, strings.Join(uniq(ports), ", ")))
	}
	if len(t) == 0 {
		return "meta l4proto " + proto
	}
	return strings.Join(t, " ")
}

// boundTerms is the destination match of a bound service's hosts.
func boundTerms(a alt) (t4, t6 []string) {
	split := func(list []string, fam string) []string {
		var plain, out []string
		for _, x := range list {
			if strings.HasPrefix(x, "@") {
				out = append(out, fam+" daddr "+x)
			} else {
				plain = append(plain, x)
			}
		}
		if plain = uniq(plain); len(plain) > 0 {
			out = append(out, fmt.Sprintf("%s daddr { %s }", fam, strings.Join(plain, ", ")))
		}
		return out
	}
	return split(a.dst4, "ip"), split(a.dst6, "ip6")
}

// catalogServices are the built-in services of a name (HTTPS is tcp 443;
// DNS is tcp and udp 53).
func catalogServices(name string) []*model.Service {
	var out []*model.Service
	for _, e := range services.Catalog() {
		if strings.EqualFold(e.Name, name) {
			out = append(out, &model.Service{Protocol: e.Proto, Ports: []string{fmt.Sprint(e.Port)}})
		}
	}
	return out
}

// AddressContent is what address references stand for, for programs that
// load networks rather than rules (early drop, the application rules):
// static networks (ranges as prefixes), and the IDs of the references
// filled at run time (dynamic aliases, hosts with DNS names; their content
// is in the run-time elements by ID).
func (r *renderer) AddressContent(ids []string) (static, runtime []string, err error) {
	seen := map[string]bool{}
	var walk func(id string) error
	walk = func(id string) error {
		if seen[id] {
			return nil
		}
		seen[id] = true
		switch {
		case r.aliases[id] != nil:
			a := r.aliases[id]
			switch {
			case dynamic(a):
				runtime = append(runtime, a.ID)
			case a.Type == "port":
				return fmt.Errorf("alias %s is a port alias; addresses are asked for", a.Name)
			default:
				static = append(static, a.Entries...)
			}
			for _, m := range a.Members {
				if err := walk(m.ID); err != nil {
					return err
				}
			}
		case r.hosts[id] != nil:
			h := r.hosts[id]
			for _, x := range h.Addresses {
				static = append(static, RangePrefixes(x)...)
			}
			if len(h.FQDNs) > 0 {
				runtime = append(runtime, h.ID)
			}
		case r.hostGroups[id] != nil:
			for _, m := range r.hostGroups[id].Members {
				if err := walk(m.ID); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("%s is not an alias, host or host group in effect here", id)
		}
		return nil
	}
	for _, id := range ids {
		if err = walk(id); err != nil {
			return nil, nil, err
		}
	}
	sort.Strings(static)
	sort.Strings(runtime)
	return static, runtime, nil
}

// AddressContent is the same for a state, outside a rendering.
func AddressContent(st *confstore.State, opt Options, ids []string) (static, runtime []string, err error) {
	r := &renderer{st: st, opt: opt, aliases: map[string]*model.Alias{}}
	for _, a := range effective[*model.Alias](r, model.KindAlias) {
		r.aliases[a.ID] = a
	}
	r.loadObjects()
	return r.AddressContent(ids)
}

// RangePrefixes turns an address range a-b into the prefixes that cover
// exactly it; an address or a network is returned as it is.
func RangePrefixes(x string) []string {
	lo, hi, ok := strings.Cut(x, "-")
	if !ok {
		return []string{x}
	}
	a, err1 := netip.ParseAddr(strings.TrimSpace(lo))
	b, err2 := netip.ParseAddr(strings.TrimSpace(hi))
	if err1 != nil || err2 != nil || a.Is4() != b.Is4() || b.Less(a) {
		return []string{x}
	}
	var out []string
	for {
		bits := a.BitLen()
		// The largest block that starts at a and ends at or before b.
		for bits > 0 {
			p, _ := a.Prefix(bits - 1)
			if p.Addr() != a || lastAddr(p).Compare(b) > 0 {
				break
			}
			bits--
		}
		p := netip.PrefixFrom(a, bits)
		out = append(out, p.String())
		last := lastAddr(p)
		if last.Compare(b) >= 0 {
			return out
		}
		a = last.Next()
	}
}

func lastAddr(p netip.Prefix) netip.Addr {
	b := p.Masked().Addr().AsSlice()
	host := p.Addr().BitLen() - p.Bits()
	for i := len(b) - 1; i >= 0 && host > 0; i-- {
		n := min(host, 8)
		b[i] |= byte(1<<n - 1)
		host -= n
	}
	a, _ := netip.AddrFromSlice(b)
	return a
}

// narrow is the protocols of a service a rule of ruleProto keeps.
func narrow(svcProto, ruleProto string) []string {
	protos := []string{svcProto}
	if svcProto == "tcp+udp" {
		protos = []string{"tcp", "udp"}
	}
	switch ruleProto {
	case "", "any":
		return protos
	}
	for _, p := range protos {
		if p == ruleProto || p == "any" {
			return []string{ruleProto}
		}
	}
	return nil
}
