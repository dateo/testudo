package confapi

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
)

// RuleBaseInput is the firewall of this node: the rendered table, read by
// fwrender.ParseListing, and the kernel's rules per chain with their
// counters.
type RuleBaseInput struct {
	Listing fwrender.Listing
	Kernel  map[string][]KernelLine
	// Current: the kernel holds exactly the rendered table, so its n-th
	// rule of a chain is the n-th line of that chain.
	Current        bool
	SiteID, NodeID string
	Error          string
}

// KernelLine is one rule of the kernel's table.
type KernelLine struct {
	Comment        string
	Packets, Bytes uint64
	Counted        bool
}

// Owner names who a rule of the rule base comes from.
type Owner struct {
	Kind string `json:"kind"`
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	// Part says which of the owner's rules it is (established, anti-spoof,
	// garden, ...).
	Part string `json:"part,omitempty"`
}

// RuleRow is one rule of the rule base.
type RuleRow struct {
	fwrender.Line
	Owner Owner `json:"owner"`
	// Place: before the filter rules, a filter rule, after them, or nat.
	Place   string  `json:"place"`
	Packets *uint64 `json:"packets,omitempty"`
	Bytes   *uint64 `json:"bytes,omitempty"`
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// serviceOwner is the kind behind a network service's opening; one line
// serves every object of the kind on its interfaces.
var serviceOwner = map[string]model.Kind{
	"dns": model.KindDNSResolver, "ntp": model.KindNTPService, "dhcp": model.KindDHCPScope, "dhcpv6": model.KindDHCPScope,
	"snmp": model.KindSNMPAgent, "dhcp relay": model.KindDHCPRelay, "dhcpv6 relay": model.KindDHCPRelay,
	"ipv6 neighbour discovery": model.KindRouterAdvert, "dhcp failover": model.KindHAPair,
}

// ownerOf reads a rule's comment (fwrender.Line.Comment).
func ownerOf(st *confstore.State, byID map[string]model.Entity, comment, policyID string) Owner {
	object := func(id, part string) Owner {
		if e, ok := byID[id]; ok {
			return Owner{Kind: string(e.Kind()), ID: id, Name: e.GetMeta().Name, Part: part}
		}
		return Owner{Kind: "unknown", ID: id, Part: part}
	}
	// A kind alone names its one object when there is just one.
	kindOnly := func(k model.Kind, part string) Owner {
		o := Owner{Kind: string(k), Part: part}
		if list := st.List(k); len(list) == 1 {
			o.ID, o.Name = list[0].GetMeta().ID, list[0].GetMeta().Name
		}
		return o
	}
	switch {
	case uuidRe.MatchString(comment):
		return object(comment, "")
	case strings.HasPrefix(comment, "synproxy:"):
		return object(strings.TrimPrefix(comment, "synproxy:"), "syn proxy")
	case strings.HasPrefix(comment, "defaults:"):
		o := Owner{Kind: string(model.KindFirewallPolicy), Part: strings.TrimPrefix(comment, "defaults:")}
		if e, ok := byID[policyID]; ok {
			o.ID, o.Name = policyID, e.GetMeta().Name
		}
		return o
	case strings.HasPrefix(comment, "service: "):
		what := strings.TrimPrefix(comment, "service: ")
		if k, ok := serviceOwner[what]; ok {
			return kindOnly(k, what)
		}
		return Owner{Kind: "service", Part: what}
	}
	if k, part, ok := strings.Cut(comment, ": "); ok {
		return kindOnly(model.Kind(k), part)
	}
	parts := strings.SplitN(comment, ":", 3)
	if len(parts) >= 2 && uuidRe.MatchString(parts[1]) {
		part := ""
		if len(parts) == 3 {
			part = parts[2]
		}
		return object(parts[1], part)
	}
	return kindOnly(model.Kind(comment), "")
}

// after are the parts that come after the filter rules in a chain without
// any: a zone's tail and default, the logging of drops, access grants.
func afterRules(o Owner) bool {
	switch {
	case o.Kind == string(model.KindZone) && (o.Part == "intra-zone" || o.Part == "default"):
		return true
	case o.Kind == string(model.KindFirewallPolicy) && o.Part == "log-drops":
		return true
	case o.Kind == string(model.KindAccessPolicy) || o.Kind == string(model.KindAccessGrant):
		return true
	}
	return false
}

// ruleBase answers GET /api/v1/rulebase: every rule that decides traffic on
// this node, in the order the kernel evaluates it, with its owner, its
// place around the filter rules and, when the kernel holds exactly this
// table, its counter.
func (s *Server) ruleBase(w http.ResponseWriter, r *http.Request) {
	if !who(r).CanAnywhere("firewall", "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs firewall:read")
		return
	}
	if s.RuleBase == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "the packet filter is not run by this node")
		return
	}
	in, err := s.RuleBase()
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", err.Error())
		return
	}
	st := s.Store.Current()
	// The rule base is this node's whole table: a right limited to a site
	// or node reads it on a node of its own (#170).
	here := model.ScopeGlobal
	if in.NodeID != "" {
		here = model.NodeScope(in.NodeID)
	}
	if !who(r).CanObject(st, "firewall", "read", here) {
		fail(w, http.StatusForbidden, "forbidden", "the rule base is this node's; it needs firewall:read for this node, its site or everywhere")
		return
	}
	byID := map[string]model.Entity{}
	for _, k := range model.Kinds() {
		for _, e := range st.List(k.Kind) {
			byID[e.GetMeta().ID] = e
		}
	}
	policyID := ""
	if p := fwrender.Policy(st, fwrender.Options{SiteID: in.SiteID, NodeID: in.NodeID}); p != nil {
		policyID = p.ID
	}
	rows := make([]RuleRow, 0, len(in.Listing.Lines))
	first, last := map[string]int{}, map[string]int{}
	for i, l := range in.Listing.Lines {
		row := RuleRow{Line: l, Owner: ownerOf(st, byID, l.Comment, policyID)}
		if row.Owner.Kind == string(model.KindFilterRule) {
			if _, ok := first[l.Chain]; !ok {
				first[l.Chain] = i
			}
			last[l.Chain] = i
		}
		if k := in.Kernel[l.Chain]; in.Current && l.Pos < len(k) && k[l.Pos].Comment == l.Comment && k[l.Pos].Counted {
			p, b := k[l.Pos].Packets, k[l.Pos].Bytes
			row.Packets, row.Bytes = &p, &b
		}
		rows = append(rows, row)
	}
	for i := range rows {
		c := rows[i].Chain
		switch f, has := first[c]; {
		case c == "prerouting" || c == "postrouting":
			rows[i].Place = "nat"
		case rows[i].Owner.Kind == string(model.KindFilterRule):
			rows[i].Place = "rule"
		case has && i < f, !has && !afterRules(rows[i].Owner):
			rows[i].Place = "before"
		case has && i > last[c], !has:
			rows[i].Place = "after"
		default:
			// Between filter rules: only the rules' own extra lines.
			rows[i].Place = "rule"
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"current": in.Current, "policies": in.Listing.Policies, "rows": rows, "error": in.Error})
}
