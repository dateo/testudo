// Package policylookup answers which filter rule a new connection meets:
// the model's rules in their order, with what each one needs. Where the
// model alone cannot decide (the content of an alias filled at run time, a
// zone the addresses do not tell, a port not given), the rule is listed as
// one that may match, and the search goes on.
package policylookup

import (
	"fmt"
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
	// ZoneOnly asks about any new connection between the zones: without
	// addresses, and with what a rule needs of the protocol, the port or
	// the addresses as conditions (Maybe).
	ZoneOnly bool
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
	// The zones of the addresses, from the interfaces' networks.
	ifaceZone := func(a netip.Addr) string {
		best, bits := "", -1
		for _, i := range effective[*model.Interface](s, model.KindInterface) {
			if !i.Enabled || i.Zone.ID == "" {
				continue
			}
			for _, cidr := range i.Addresses {
				if p, err := netip.ParsePrefix(cidr); err == nil && p.Masked().Contains(a) && p.Bits() > bits {
					best, bits = i.Zone.ID, p.Bits()
				}
			}
		}
		return best
	}
	srcZone, dstZone := resolve(q.SrcZone), resolve(q.DstZone)
	if q.SrcZone == "" && !q.ZoneOnly {
		srcZone = ifaceZone(q.Src)
	}
	if q.DstZone == "" && !q.ZoneOnly {
		dstZone = ifaceZone(q.Dst)
	}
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
		tcp := append([]string(nil), pol.AllowTCPPorts...)
		for _, p := range q.ProtectedTCPPorts {
			tcp = append(tcp, strconv.Itoa(p))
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
	for _, r := range rules {
		if !r.Enabled || r.Direction != q.Direction {
			continue
		}
		if len(r.States) > 0 && !slices.Contains(r.States, "new") {
			continue // the lookup is about new connections
		}
		var ifs []string
		match := true
		zoneOK := func(want model.Ref[model.Zone], have, side string) {
			if want.ID == "" || !match {
				return
			}
			switch {
			case have == "":
				name := want.ID
				if z := zones[want.ID]; z != nil {
					name = z.Name
				}
				ifs = append(ifs, fmt.Sprintf("the connection %s zone %s", side, name))
			case have != want.ID:
				match = false
			}
		}
		if q.Direction != "out" {
			zoneOK(r.SourceZone, srcZone, "comes from")
		}
		if q.Direction != "in" {
			zoneOK(r.DestinationZone, dstZone, "goes to")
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
		res.Rule, res.Verdict = &ref, r.Action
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
		case "url_table", "geoip", "identity", "intel":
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
func Matrix(st *confstore.State, siteID, nodeID string, protected []int) ([]Cell, error) {
	zones := effective[*model.Zone](scope{st, siteID, nodeID}, model.KindZone)
	var out []Cell
	for _, a := range zones {
		for _, b := range append(zones, nil) {
			q := Query{ZoneOnly: true, Direction: "forward", SrcZone: a.ID, SiteID: siteID, NodeID: nodeID, ProtectedTCPPorts: protected}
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
