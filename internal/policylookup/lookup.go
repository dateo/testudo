// Package policylookup answers which filter rule a new connection meets:
// the model's rules in their order, with what each one needs. Where the
// model alone cannot decide (the content of an alias filled at run time, a
// zone the addresses do not tell, a port not given), the rule is listed as
// one that may match, and the search goes on.
package policylookup

import (
	"fmt"
	"github.com/noahzmr/testudo/internal/lanid"
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// Query is a new connection.
type Query struct {
	Src, Dst netip.Addr
	Proto    string // tcp, udp, icmp, icmpv6, any
	Port     int    // destination port; 0 when not given
	// Direction is forward (through the firewall), in (to it) or out.
	Direction string
	// SrcZone and DstZone name zones (by name or ID); empty ones are
	// worked out from the interfaces' networks when they can be.
	SrcZone, DstZone string
	SiteID, NodeID   string
	// ProtectedTCPPorts are the ports the firewall keeps open to itself
	// whatever the defaults say (SSH and the console).
	ProtectedTCPPorts []int
	// ClusterTCPPorts are those of ProtectedTCPPorts that are the
	// cluster's own: open from every zone even where the policy keeps
	// management to its management zones (fwrender's management).
	ClusterTCPPorts []int
	// ZoneOnly asks about any new connection between the zones: without
	// addresses, and with what a rule needs of the protocol, the port or
	// the addresses as conditions (Maybe).
	ZoneOnly bool
	// Locate tells an address's country (ISO code, empty when unknown)
	// and autonomous system (0 when unknown), from the country and AS data
	// (ADR P3). Without it a rule's locations are conditions (Maybe).
	Locate func(netip.Addr) (country string, asn uint32)
	// Identify tells who is at the source address (ADR I3); without it a
	// rule's users and groups are conditions (Maybe).
	Identify func(netip.Addr) (lanid.Binding, bool)
	// As puts a user or WireGuard peer (by ID) at the source, whatever is
	// bound there: "Check a connection as this user" (ADR I5).
	As string
}

// RuleRef names a rule.
type RuleRef struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sequence int    `json:"sequence"`
	Action   string `json:"action"`
}

// Maybe is a rule that matches if what it depends on does.
type Maybe struct {
	Rule RuleRef `json:"rule"`
	If   string  `json:"if"`
}

// Result is the answer.
type Result struct {
	// Verdict is the action of the first rule that certainly matches, or
	// of the default when none does.
	Verdict string   `json:"verdict"`
	Rule    *RuleRef `json:"rule,omitempty"`
	// Because says what of the rule's interfaces and locations the
	// connection met, in words.
	Because []string `json:"because,omitempty"`
	Default string   `json:"default,omitempty"` // why the default applies
	// Maybe are the rules before it that may match.
	Maybe   []Maybe `json:"maybe,omitempty"`
	SrcZone string  `json:"src_zone,omitempty"`
	DstZone string  `json:"dst_zone,omitempty"`
	// NAT is a destination translation the connection meets first.
	NAT *NATRef `json:"nat,omitempty"`
}

// NATRef is a NAT rule and where it sends the connection.
type NATRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	To   string `json:"to"`
}

type scope struct {
	st         *confstore.State
	site, node string
}

func effective[T model.Entity](s scope, kind model.Kind) []T {
	var out []T
	for _, o := range s.st.List(kind) {
		if !model.AppliesTo(o, s.site, s.node) {
			continue
		}
		eff, _, err := model.Effective(o, s.site, s.node)
		if err == nil {
			out = append(out, eff.(T))
		}
	}
	return out
}

// Lookup evaluates q against the model.
func Lookup(st *confstore.State, q Query) (Result, error) {
	if !q.ZoneOnly && (!q.Src.IsValid() || !q.Dst.IsValid()) {
		return Result{}, fmt.Errorf("source and destination addresses are needed")
	}
	if q.Direction == "" {
		q.Direction = "forward"
	}
	if q.Proto == "" {
		q.Proto = "tcp"
	}
	s := scope{st, q.SiteID, q.NodeID}
	zones := map[string]*model.Zone{}
	for _, z := range effective[*model.Zone](s, model.KindZone) {
		zones[z.ID] = z
	}
	resolve := func(name string) string {
		for id, z := range zones {
			if id == name || z.Name == name {
				return id
			}
		}
		return ""
	}
	// The interfaces and tunnels by ID with their zones, and which one an
	// address is on (from the interfaces' networks).
	ifZone, ifName := map[string]string{}, map[string]string{}
	for _, i := range effective[*model.Interface](s, model.KindInterface) {
		if i.Enabled {
			ifZone[i.ID], ifName[i.ID] = i.Zone.ID, i.Name
		}
	}
	for _, t := range effective[*model.WGTunnel](s, model.KindWGTunnel) {
		if t.Enabled {
			ifZone[t.ID], ifName[t.ID] = t.Zone.ID, t.Name
		}
	}
	ifaceOf := func(a netip.Addr) (iface, zone string) {
		bits := -1
		for _, i := range effective[*model.Interface](s, model.KindInterface) {
			if !i.Enabled || i.Zone.ID == "" {
				continue
			}
			for _, cidr := range i.Addresses {
				if p, err := netip.ParsePrefix(cidr); err == nil && p.Masked().Contains(a) && p.Bits() > bits {
					iface, zone, bits = i.ID, i.Zone.ID, p.Bits()
				}
			}
		}
		// A WireGuard tunnel's network is its zone's too: road warriors
		// come from addresses inside it.
		for _, t := range effective[*model.WGTunnel](s, model.KindWGTunnel) {
			if !t.Enabled || t.Zone.ID == "" {
				continue
			}
			for _, cidr := range t.Addresses {
				if p, err := netip.ParsePrefix(cidr); err == nil && p.Masked().Contains(a) && p.Bits() > bits {
					iface, zone, bits = t.ID, t.Zone.ID, p.Bits()
				}
			}
		}
		return iface, zone
	}
	ifaceZone := func(a netip.Addr) string { _, z := ifaceOf(a); return z }
	srcZone, dstZone := resolve(q.SrcZone), resolve(q.DstZone)
	var srcIf, dstIf string
	if q.SrcZone == "" && !q.ZoneOnly {
		srcIf, srcZone = ifaceOf(q.Src)
	}
	if q.DstZone == "" && !q.ZoneOnly {
		dstIf, dstZone = ifaceOf(q.Dst)
	}
	_ = ifaceZone
	res := Result{}
	if z := zones[srcZone]; z != nil {
		res.SrcZone = z.Name
	}
	if z := zones[dstZone]; z != nil {
		res.DstZone = z.Name
	}
	aliases := map[string]*model.Alias{}
	for _, a := range effective[*model.Alias](s, model.KindAlias) {
		aliases[a.ID] = a
	}
	objs := loadObjects(s, aliases)
	// A destination NAT the connection meets first.
	nats := effective[*model.NATRule](s, model.KindNATRule)
	for i, n := range nats {
		nats[i] = s.st.FollowNAT(n)
	}
	sort.SliceStable(nats, func(i, j int) bool { return nats[i].Sequence < nats[j].Sequence })
	for _, n := range nats {
		if q.ZoneOnly {
			break // a translation depends on the address
		}
		if !n.Enabled || n.Type != "dnat" || !protoOK(n.Protocol, q.Proto) {
			continue
		}
		if n.Destination != "" && !inNet(n.Destination, q.Dst) {
			continue
		}
		if n.Port != "" && (q.Port == 0 || !inPorts([]string{n.Port}, q.Port)) {
			continue
		}
		to := n.TranslateTo
		if n.TranslatePort != "" {
			to += ":" + n.TranslatePort
		}
		res.NAT = &NATRef{ID: n.ID, Name: n.Name, To: to}
		break
	}
	// To the firewall itself, its defaults come before every rule: ICMP and
	// the always-open ports (fwrender's input baseline).
	if pol := policy(s); pol != nil && q.Direction == "in" {
		defaults := func(part, cond string, hit bool) bool {
			ref := RuleRef{ID: pol.ID, Name: "Firewall defaults: " + part, Action: "accept"}
			switch {
			case q.ZoneOnly:
				res.Maybe = append(res.Maybe, Maybe{Rule: ref, If: cond})
			case hit:
				res.Verdict, res.Default = "accept", "the firewall defaults accept "+part
				return true
			}
			return false
		}
		if pol.AllowICMP && defaults("ICMP", "the protocol is icmp", q.Proto == "icmp" || q.Proto == "icmpv6") {
			return res, nil
		}
		// SSH and the console: from every zone, or from the policy's
		// management zones that have an interface here (none has: from
		// every zone again), as fwrender renders them.
		managed := map[string]bool{}
		for _, z := range pol.ManagementZones {
			for _, iz := range ifZone {
				if iz == z.ID {
					managed[z.ID] = true
				}
			}
		}
		tcp := append([]string(nil), pol.AllowTCPPorts...)
		for _, p := range q.ProtectedTCPPorts {
			if len(managed) == 0 || managed[srcZone] || slices.Contains(q.ClusterTCPPorts, p) {
				tcp = append(tcp, strconv.Itoa(p))
			}
		}
		if len(tcp) > 0 && defaults("management ports", "the protocol is tcp and the port is one of "+strings.Join(tcp, ", "),
			(q.Proto == "tcp" || q.Proto == "any") && q.Port != 0 && inPorts(tcp, q.Port)) {
			return res, nil
		}
		if len(pol.AllowUDPPorts) > 0 && defaults("open UDP ports", "the protocol is udp and the port is one of "+strings.Join(pol.AllowUDPPorts, ", "),
			(q.Proto == "udp" || q.Proto == "any") && q.Port != 0 && inPorts(pol.AllowUDPPorts, q.Port)) {
			return res, nil
		}
	}
	rules := effective[*model.FilterRule](s, model.KindFilterRule)
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].Sequence < rules[j].Sequence })
	chain := map[string]string{"in": model.ChainInput, "out": model.ChainOutput}[q.Direction]
	if chain == "" {
		chain = model.ChainForward
	}
	for _, r := range rules {
		if !r.Enabled || !r.InChain(chain) {
			continue
		}
		if len(r.States) > 0 && !slices.Contains(r.States, "new") {
			continue // the lookup is about new connections
		}
		var ifs []string
		match := true
		// A side's zones (empty: any) and the interfaces that narrow them
		// (ADR P2: an interface narrows only the zone it is in).
		sideOK := func(want []model.Ref[model.Zone], listed []model.ObjRef, haveZone, haveIf, side, onto string) {
			if !match {
				return
			}
			if len(want) > 0 {
				names, in := make([]string, 0, len(want)), false
				for _, z := range want {
					name := z.ID
					if zz := zones[z.ID]; zz != nil {
						name = zz.Name
					}
					names = append(names, name)
					in = in || z.ID == haveZone
				}
				switch {
				case haveZone == "":
					ifs = append(ifs, fmt.Sprintf("the connection %s zone %s", side, strings.Join(names, " or ")))
				case !in:
					match = false
					return
				}
			}
			if len(listed) == 0 {
				return
			}
			var here []string // the listed interfaces that narrow haveZone (or all, without zones)
			narrows := false
			for _, ref := range listed {
				if len(want) == 0 || ifZone[ref.ID] == haveZone || haveZone == "" {
					here = append(here, ref.ID)
				}
				narrows = narrows || ifZone[ref.ID] == haveZone
			}
			if len(want) > 0 && haveZone != "" && !narrows {
				return // this zone is not narrowed: all of it counts
			}
			switch {
			case haveIf == "":
				names := make([]string, 0, len(here))
				for _, id := range here {
					names = append(names, ifName[id])
				}
				ifs = append(ifs, fmt.Sprintf("the connection %s %s", onto, strings.Join(names, " or ")))
			case !slices.Contains(here, haveIf):
				match = false
			}
		}
		fromZones, toZones := r.ZonesIn(chain)
		if chain != model.ChainOutput {
			sideOK(fromZones, r.FromInterfaces, srcZone, srcIf, "comes from", "arrives on")
		}
		if chain != model.ChainInput {
			sideOK(toZones, r.ToInterfaces, dstZone, dstIf, "goes to", "leaves on")
		}
		var because []string
		// Users and groups (ADR I3): the source address must be bound to
		// one of them; traffic without a known user never matches.
		if match && len(r.FromIdentities) > 0 && chain != model.ChainOutput {
			who, known := lanid.Binding{}, false
			switch {
			case q.As != "":
				who, known = lanid.BindingFor(st, q.As)
			case q.Identify != nil && !q.ZoneOnly:
				who, known = q.Identify(q.Src)
			}
			names := identityNames(st, r.FromIdentities)
			switch {
			case q.As == "" && (q.Identify == nil || q.ZoneOnly):
				ifs = append(ifs, "the source is signed in as "+strings.Join(names, " or "))
			case !known:
				match = false
			default:
				users, groups, devices, anyone := identitySets(r.FromIdentities)
				if !who.Matches(users, groups, devices, anyone) {
					match = false
				} else {
					because = append(because, fmt.Sprintf("the source is %s (%s), which the rule names through %s", who.User, who.Source, through(st, who, users, groups, devices, anyone)))
				}
			}
		}
		// Locations (ADR P3): decided from the country and AS data when the
		// query can locate the address, a condition otherwise.
		if chain != model.ChainOutput && len(r.FromInterfaces) > 0 && srcIf != "" {
			because = append(because, "the connection arrives on "+ifName[srcIf])
		}
		if chain != model.ChainInput && len(r.ToInterfaces) > 0 && dstIf != "" {
			because = append(because, "the connection leaves on "+ifName[dstIf])
		}
		for _, l := range []struct {
			loc  *model.Locations
			side string
			addr netip.Addr
		}{{r.FromLocations, "the source", q.Src}, {r.ToLocations, "the destination", q.Dst}} {
			if !match || l.loc.Empty() {
				continue
			}
			if q.Locate == nil || q.ZoneOnly {
				ifs = append(ifs, l.side+" "+LocationWords(l.loc))
				continue
			}
			cc, asn := q.Locate(l.addr)
			in := locatedIn(st, l.loc, cc, asn)
			if in == l.loc.Exclude() {
				match = false
				continue
			}
			where := "an unknown country"
			if cc != "" {
				where = cc
			}
			if asn != 0 {
				where += fmt.Sprintf(" (AS%d)", asn)
			}
			because = append(because, fmt.Sprintf("%s is in %s, which the rule %s", l.side, where, map[bool]string{true: "does not exclude", false: "names"}[l.loc.Exclude()]))
		}
		switch {
		case !match:
		case q.ZoneOnly && r.Protocol != "" && r.Protocol != "any":
			ifs = append(ifs, "the protocol is "+r.Protocol)
		case !protoOK(r.Protocol, q.Proto):
			match = false
		}
		svcs := objs.svcs(r.ServiceRefs())
		if match && len(svcs) > 0 {
			// The rule's services: the connection is one of them.
			names := make([]string, 0, len(svcs))
			for _, v := range svcs {
				names = append(names, v.Name)
			}
			switch ok, cond := objs.svcMatch(svcs, r.Protocol, q); {
			case q.ZoneOnly:
				ifs = append(ifs, "the service is "+strings.Join(names, " or "))
			case ok:
			case cond != "":
				ifs = append(ifs, cond)
			default:
				match = false
			}
		}
		if match {
			ports := r.PortList()
			for _, pa := range r.ServiceRefs() {
				if a := aliases[pa.ID]; a != nil {
					ports = append(ports, a.Entries...)
				}
			}
			if len(ports) > 0 {
				switch {
				case q.Port == 0:
					ifs = append(ifs, "the port is one of "+strings.Join(ports, ", "))
				case !inPorts(ports, q.Port):
					match = false
				}
			}
		}
		for _, side := range []struct {
			refs []model.ObjRef
			nets []string
			addr netip.Addr
			name string
		}{sideOf(r.SourceParts, q.Src, "source"), sideOf(r.DestinationParts, q.Dst, "destination")} {
			if !match || (len(side.refs) == 0 && len(side.nets) == 0) {
				continue
			}
			if q.ZoneOnly {
				names := append([]string(nil), side.nets...)
				for _, ref := range side.refs {
					names = append(names, objs.name(ref.ID))
				}
				ifs = append(ifs, fmt.Sprintf("the %s is in %s", side.name, strings.Join(names, " or ")))
				continue
			}
			in, dynamic := objs.addrIn(model.ObjIDs(side.refs), side.nets, side.addr)
			switch {
			case in:
			case len(dynamic) > 0:
				ifs = append(ifs, fmt.Sprintf("the %s is in %s now", side.name, strings.Join(dynamic, " or ")))
			default:
				match = false
			}
		}
		// "Not" entries: the address must lie outside every one of them.
		for _, side := range []struct {
			refs []model.ObjRef
			nets []string
			addr netip.Addr
			name string
		}{sideOf(r.SourceNegated, q.Src, "source"), sideOf(r.DestinationNegated, q.Dst, "destination")} {
			if !match || (len(side.refs) == 0 && len(side.nets) == 0) {
				continue
			}
			names := append([]string(nil), side.nets...)
			for _, ref := range side.refs {
				names = append(names, objs.name(ref.ID))
			}
			if q.ZoneOnly {
				ifs = append(ifs, fmt.Sprintf("the %s is not in %s", side.name, strings.Join(names, " or ")))
				continue
			}
			in, dynamic := objs.addrIn(model.ObjIDs(side.refs), side.nets, side.addr)
			switch {
			case in:
				match = false
			case len(dynamic) > 0:
				ifs = append(ifs, fmt.Sprintf("the %s is not in %s now", side.name, strings.Join(dynamic, " or ")))
			}
		}
		if match && r.Tunnel.ID != "" {
			ifs = append(ifs, "the connection comes through its tunnel")
		}
		if !match {
			continue
		}
		ref := RuleRef{ID: r.ID, Name: r.Name, Sequence: r.Sequence, Action: r.Action}
		if len(ifs) > 0 {
			res.Maybe = append(res.Maybe, Maybe{Rule: ref, If: strings.Join(ifs, " and ")})
			continue
		}
		res.Rule, res.Verdict, res.Because = &ref, verdictOf(r.Action), because
		return res, nil
	}
	// No rule: the policy's default, then the source zone's.
	pol := policy(s)
	switch {
	case q.Direction == "out":
		res.Verdict, res.Default = "accept", "outgoing traffic of the firewall is accepted"
	case pol != nil && pol.DefaultDeny:
		res.Verdict, res.Default = "drop", "the policy denies what no rule accepts"
	case zones[srcZone] != nil:
		res.Verdict, res.Default = zones[srcZone].DefaultAction, "the default action of zone "+zones[srcZone].Name
	default:
		res.Verdict, res.Default = "accept", "no rule and no default-deny"
	}
	return res, nil
}

func policy(s scope) *model.FirewallPolicy {
	var best *model.FirewallPolicy
	for _, p := range effective[*model.FirewallPolicy](s, model.KindFirewallPolicy) {
		if best == nil || rank(p.Scope) > rank(best.Scope) {
			best = p
		}
	}
	return best
}

func rank(sc model.Scope) int {
	switch sc.Level() {
	case "node":
		return 2
	case "site":
		return 1
	}
	return 0
}

func protoOK(rule, q string) bool {
	switch rule {
	case "", "any":
		return true
	}
	return q == "any" || rule == q
}

func inNet(cidrOrIP string, a netip.Addr) bool {
	if p, err := netip.ParsePrefix(cidrOrIP); err == nil {
		return p.Masked().Contains(a.Unmap())
	}
	if b, err := netip.ParseAddr(cidrOrIP); err == nil {
		return b.Unmap() == a.Unmap()
	}
	return false
}

func inPorts(ports []string, port int) bool {
	for _, p := range ports {
		lo, hi, ok := strings.Cut(p, "-")
		if !ok {
			hi = lo
		}
		a, err1 := strconv.Atoi(strings.TrimSpace(lo))
		b, err2 := strconv.Atoi(strings.TrimSpace(hi))
		if err1 == nil && err2 == nil && port >= a && port <= b {
			return true
		}
	}
	return false
}

// addrIn reports whether a is in the networks or the static aliases; the
// aliases filled at run time it may be in are returned by name.
func addrIn(aliases map[string]*model.Alias, refs []model.Ref[model.Alias], nets []string, a netip.Addr) (bool, []string) {
	for _, n := range nets {
		if inNet(n, a) {
			return true, nil
		}
	}
	var dynamic []string
	seen := map[string]bool{}
	var walk func(id string) bool
	walk = func(id string) bool {
		al := aliases[id]
		if al == nil || seen[id] {
			return false
		}
		seen[id] = true
		switch al.Type {
		case "host", "network":
			for _, e := range al.Entries {
				if inNet(e, a) {
					return true
				}
			}
		case "url_table", "geoip", "identity", "intel", "fqdn":
			dynamic = append(dynamic, al.Name)
		}
		for _, m := range al.Members {
			if walk(m.ID) {
				return true
			}
		}
		return false
	}
	for _, r := range refs {
		if walk(r.ID) {
			return true, nil
		}
	}
	return false, dynamic
}

// Reach says how much of the new traffic between two zones a result lets
// through: all, some (rules accept or drop part of it on conditions), or
// none.
func (r Result) Reach() string {
	accept := r.Verdict == "accept"
	for _, m := range r.Maybe {
		if (m.Rule.Action == "accept") != accept {
			return "some"
		}
	}
	if accept {
		return "all"
	}
	return "none"
}

// Cell is the answer for new connections from one zone to another ("" in
// To: to the firewall itself).
type Cell struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Reach string `json:"reach"`
	Result
}

// Matrix asks the lookup about every pair of zones: through the firewall
// between each two, and from each to the firewall itself. It is the
// lookup's own answer, so the two cannot disagree.
func Matrix(st *confstore.State, siteID, nodeID string, protected, cluster []int) ([]Cell, error) {
	zones := effective[*model.Zone](scope{st, siteID, nodeID}, model.KindZone)
	var out []Cell
	for _, a := range zones {
		for _, b := range append(zones, nil) {
			q := Query{ZoneOnly: true, Direction: "forward", SrcZone: a.ID, SiteID: siteID, NodeID: nodeID, ProtectedTCPPorts: protected, ClusterTCPPorts: cluster}
			to := ""
			if b == nil {
				q.Direction = "in"
			} else {
				q.DstZone, to = b.ID, b.ID
			}
			res, err := Lookup(st, q)
			if err != nil {
				return nil, err
			}
			out = append(out, Cell{From: a.ID, To: to, Reach: res.Reach(), Result: res})
		}
	}
	return out, nil
}

// sideOf is one side of a rule for the lookup: its objects and networks.
func sideOf(parts func() ([]model.ObjRef, []string), addr netip.Addr, name string) struct {
	refs []model.ObjRef
	nets []string
	addr netip.Addr
	name string
} {
	refs, nets := parts()
	return struct {
		refs []model.ObjRef
		nets []string
		addr netip.Addr
		name string
	}{refs, nets, addr, name}
}

// verdictOf is what an action does to a new connection: inspect accepts
// it (and hands it to the IPS).
func verdictOf(action string) string {
	if action == "inspect" {
		return "accept"
	}
	return action
}

// LocationWords says a location match in words: "is in DE, AT", "is not in
// region EU", "is in AS14061".
func LocationWords(l *model.Locations) string {
	var parts []string
	parts = append(parts, l.Countries...)
	for _, r := range l.Regions {
		parts = append(parts, "region "+r.ID)
	}
	parts = append(parts, l.ASNs...)
	verb := "is in "
	if l.Exclude() {
		verb = "is not in "
	}
	return verb + strings.Join(parts, ", ")
}

// locatedIn reports whether a country or AS is in a location selection,
// its regions read from the model.
func locatedIn(st *confstore.State, l *model.Locations, cc string, asn uint32) bool {
	if asn != 0 {
		for _, a := range l.ASNs {
			if a == fmt.Sprintf("AS%d", asn) {
				return true
			}
		}
	}
	if cc == "" {
		return false
	}
	for _, c := range l.Countries {
		if strings.EqualFold(c, cc) {
			return true
		}
	}
	for _, ref := range l.Regions {
		if o, ok := st.Get(model.KindGeoRegion, ref.ID); ok {
			for _, c := range o.(*model.GeoRegion).Countries {
				if strings.EqualFold(c, cc) {
					return true
				}
			}
		}
	}
	return false
}

// identitySets sorts a rule's identities by kind (the reserved any
// signed-in user, the rest by ID: Matches looks each up where it fits).
func identitySets(refs []model.ObjRef) (users, groups, devices map[string]bool, anyone bool) {
	users, groups, devices = map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range refs {
		if r.ID == model.AnySignedIn {
			anyone = true
			continue
		}
		users[r.ID], groups[r.ID], devices[r.ID] = true, true, true
	}
	return
}

// identityNames are a rule's identities by name.
func identityNames(st *confstore.State, refs []model.ObjRef) []string {
	var out []string
	for _, r := range refs {
		if r.ID == model.AnySignedIn {
			out = append(out, "any signed-in user")
			continue
		}
		name := r.ID
		for _, k := range []model.Kind{model.KindUser, model.KindGroup, model.KindWGPeer} {
			if o, ok := st.Get(k, r.ID); ok {
				name = o.GetMeta().Name
			}
		}
		out = append(out, name)
	}
	return out
}

// through says how a binding falls under a rule's identities: the user
// directly, a group, the device, or any signed-in user.
func through(st *confstore.State, b lanid.Binding, users, groups, devices map[string]bool, anyone bool) string {
	switch {
	case b.UserID != "" && users[b.UserID]:
		return "the user"
	case b.DeviceID != "" && devices[b.DeviceID]:
		return "the device " + b.Device
	}
	for i, g := range b.Groups {
		if groups[g] {
			return "the group " + b.GroupNames[i]
		}
	}
	if anyone {
		return "any signed-in user"
	}
	return "an identity"
}
