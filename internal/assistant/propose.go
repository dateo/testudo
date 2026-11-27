package assistant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/policylookup"
	"github.com/noahzmr/testudo/internal/storage"
)

// Proposals (ADR 0034, AI2, slice 4): the assistant drafts a change the
// person reviews and adds to a change set; it never applies one. A
// proposal runs what a commit runs before it applies (validation in a
// preview of the store, rendering and the stages' dry runs) and the
// policy lookup before and after, and is stored with the hash of its ops:
// accepting it later is bound to that hash.

// proposal is what a turn keeps of one, for the surface.
type proposal struct {
	ID, Hash, Title, Sentence string
	Items                     []proposalItem
	Impact                    []string
	Checked                   bool // validated, rendered and dry-run
	DryRun                    bool // the stages' dry runs ran (not only validation)
}

type proposalItem struct {
	Op, Kind, Name string
	Fields         [][2]string
}

var portRe = regexp.MustCompile(`^\d{1,5}(-\d{1,5})?$`)

func proposeTools(s *Service) []Tool {
	feature := authz.Feature{Name: "assistant", MaxRisk: "high", MayPropose: true}
	rule := Tool{
		Name: "propose_rule",
		Description: "Draft a filter rule for the person to review; nothing changes until they add it to a change set and commit. Name existing zones, hosts, host groups, lists and services by name; " +
			"addresses and networks may be typed. Returns a proposal ID, whether it checked, and what it changes; problems to fix and call again.",
		Params: json.RawMessage(`{"type":"object","properties":{` +
			`"action":{"type":"string","enum":["accept","drop","reject"]},` +
			`"from_zones":{"type":"array","items":{"type":"string"},"description":"Zone names; empty is any"},` +
			`"to_zones":{"type":"array","items":{"type":"string"}},` +
			`"from":{"type":"array","items":{"type":"string"},"description":"Hosts, host groups, lists by name, or addresses and networks; empty is any"},` +
			`"to":{"type":"array","items":{"type":"string"}},` +
			`"services":{"type":"array","items":{"type":"string"},"description":"Services or service groups by name, or ports such as 443 or 8000-8100; empty is any"},` +
			`"protocol":{"type":"string","enum":["tcp","udp","icmp","any"]},` +
			`"name":{"type":"string"},"description":{"type":"string","description":"Why the rule exists, in the person's words"},` +
			`"before":{"type":"string","description":"The name of an existing rule this one must come before"},` +
			`"log":{"type":"boolean"}},"required":["action"],"additionalProperties":false}`),
		Resource: "firewall.filter_rule", Action: "view", Sensitivity: "none", Risk: "high", Intents: []string{"propose"}, TextArgs: []string{"description"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct {
				Action, Protocol, Name, Description, Before string
				FromZones                                   []string `json:"from_zones"`
				ToZones                                     []string `json:"to_zones"`
				From, To, Services                          []string
				Log                                         bool
			}
			if err := json.Unmarshal(args, &a); err != nil {
				return Result{}, fmt.Errorf("propose_rule: %v", err)
			}
			r := s.Reads
			if r == nil || r.State == nil || r.Preview == nil {
				return Result{}, fmt.Errorf("proposals need the configuration model, which this node does not have")
			}
			st := r.State()
			var problems []string
			res := newResolver(st, t)
			fr := &model.FilterRule{Meta: model.Meta{Name: a.Name, Description: cut(strings.TrimSpace(a.Description), 300)}, Enabled: true, Action: a.Action, Log: a.Log}
			fr.FromZones, problems = res.zones(a.FromZones, problems)
			fr.ToZones, problems = res.zones(a.ToZones, problems)
			fr.FromAddresses, problems = res.addresses(a.From, problems)
			fr.ToAddresses, problems = res.addresses(a.To, problems)
			fr.Services, problems = res.services(a.Services, problems)
			fr.Protocol = a.Protocol
			if fr.Protocol == "" {
				fr.Protocol = map[bool]string{true: "tcp", false: "any"}[len(fr.Services) > 0]
			}
			fr.Sequence, problems = res.sequence(a.Before, problems)
			if fr.Name == "" {
				fr.Name = res.name(a.Action, a.From, a.To, a.Services)
			}
			fr.Name = res.unique(fr.Name)
			if len(problems) > 0 {
				return Result{ForModel: t.data("propose_rule", "Not proposed. Fix and call again:\n- "+strings.Join(problems, "\n- ")), Label: "Drafted a rule, which did not check"}, nil
			}
			info, _ := model.Lookup(string(model.KindFilterRule))
			fr.Scope = model.ScopeGlobal
			dec := authz.DecideAI(t.p.Perms, feature, info, authz.Request{Resource: info.Desc.Perm, Action: "create", Scope: model.ScopeGlobal, Object: fr, Principal: t.p.Name}, nil)
			if !dec.Allow {
				t.denied = append(t.denied, Target{Path: []string{"Policy", "Firewall rules", "A new rule"}, Perm: info.Desc.Perm, Action: "create"})
				return Result{ForModel: t.data("propose_rule", "Not permitted: "+dec.Reason+". Say so; propose nothing."), Label: "Not permitted: a filter rule"}, nil
			}
			fr.ID = confstore.NewID()
			obj, _ := json.Marshal(fr)
			ops := []confstore.Op{{Type: confstore.OpCreate, Kind: model.KindFilterRule, ID: fr.ID, Object: obj}}
			cand, _, err := r.Preview(t.p.Name, ops)
			if err != nil {
				return Result{ForModel: t.data("propose_rule", "Not proposed: the rule does not validate: "+err.Error()+"\nFix and call again."), Label: "Drafted a rule, which did not validate"}, nil
			}
			dry := false
			if r.Plan != nil {
				if err := r.Plan(ctx, t.p.Name, ops); err != nil {
					return Result{ForModel: t.data("propose_rule", "Not proposed: the rule fails the dry run: "+err.Error()+"\nFix and call again."), Label: "Drafted a rule, which failed the dry run"}, nil
				}
				dry = true
			}
			p := proposal{Title: "Filter rule " + fr.Name, Sentence: res.sentence(fr), Checked: true, DryRun: dry,
				Items: []proposalItem{{Op: "create", Kind: "filter_rule", Name: fr.Name, Fields: res.fields(fr)}}}
			p.Impact = res.impact(st, cand, fr, r)
			b, _ := json.Marshal(ops)
			sum := sha256.Sum256(b)
			p.Hash = hex.EncodeToString(sum[:])
			p.ID = "proposal:" + fr.ID[:8]
			if s.Store != nil {
				if err := s.Store.AddAssistantProposal(context.WithoutCancel(ctx), storage.AssistantProposal{ID: p.ID, Conv: t.conv, Owner: t.p.UserID, TS: s.Now(),
					Title: p.Title, Ops: string(b), Hash: p.Hash}); err != nil {
					return Result{}, err
				}
			}
			t.proposals[p.ID] = p
			var out strings.Builder
			fmt.Fprintf(&out, "result %s: checked (validated%s)\n%s\n", p.ID, map[bool]string{true: ", rendered and dry-run", false: ""}[dry], p.Sentence)
			for _, l := range p.Impact {
				fmt.Fprintf(&out, "impact: %s\n", l)
			}
			out.WriteString("Put the ID in answer.proposal; the person adds it to a change set and commits it.\n")
			return Result{ForModel: t.data("propose_rule", out.String()), IDs: []string{p.ID}, Label: "Drafted " + p.Title}, nil
		},
	}
	return []Tool{rule, proposeNACTool(s)}
}

// resolver turns names into the model's objects the person may see:
// existing objects first.
type resolver struct {
	st *confstore.State
	t  *turn
}

func newResolver(st *confstore.State, t *turn) resolver { return resolver{st, t} }

func (r resolver) visible(e model.Entity) bool {
	info, ok := model.Lookup(string(e.Kind()))
	if !ok {
		return false
	}
	m := e.GetMeta()
	return authz.DecideAI(r.t.p.Perms, authz.Feature{Name: "assistant", MaxRisk: "high"}, info,
		authz.Request{Resource: info.Desc.Perm, Action: "view", Scope: m.Scope, Object: e, Principal: r.t.p.Name}, nil).Allow
}

func (r resolver) byName(name string, kinds ...model.Kind) (model.Entity, []string) {
	var near []string
	for _, k := range kinds {
		for _, e := range r.st.List(k) {
			if !r.visible(e) {
				continue
			}
			n := e.GetMeta().Name
			if strings.EqualFold(n, name) {
				return e, nil
			}
			if strings.Contains(strings.ToLower(n), strings.ToLower(name)) && len(near) < 4 {
				near = append(near, n)
			}
		}
	}
	return nil, near
}

func (r resolver) zones(names []string, problems []string) ([]model.Ref[model.Zone], []string) {
	var out []model.Ref[model.Zone]
	for _, n := range names {
		if strings.TrimSpace(n) == "" || strings.EqualFold(n, "any") {
			continue
		}
		e, near := r.byName(n, model.KindZone)
		if e == nil {
			problems = append(problems, fmt.Sprintf("no zone called %q%s", n, hint(near, r.namesOf(model.KindZone))))
			continue
		}
		out = append(out, model.Ref[model.Zone]{ID: e.GetMeta().ID})
	}
	return out, problems
}

func (r resolver) addresses(items []string, problems []string) ([]model.Match, []string) {
	var out []model.Match
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it == "" || strings.EqualFold(it, "any") {
			continue
		}
		if _, err := netip.ParsePrefix(it); err == nil {
			out = append(out, model.LiteralMatches(it)...)
			continue
		}
		if a, err := netip.ParseAddr(it); err == nil {
			out = append(out, model.LiteralMatches(a.String())...)
			continue
		}
		e, near := r.byName(it, model.KindHost, model.KindHostGroup, model.KindAlias)
		if e == nil {
			problems = append(problems, fmt.Sprintf("no host, host group or list called %q%s; give an address, or find the object with search_objects", it, hint(near, nil)))
			continue
		}
		out = append(out, model.RefMatches(e.GetMeta().ID)...)
	}
	return out, problems
}

func (r resolver) services(items []string, problems []string) ([]model.Match, []string) {
	var out []model.Match
	for _, it := range items {
		it = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(it), "tcp/"), "udp/"))
		if it == "" || it == "any" {
			continue
		}
		if portRe.MatchString(it) {
			out = append(out, model.LiteralMatches(it)...)
			continue
		}
		e, near := r.byName(it, model.KindService, model.KindServiceGroup)
		if e == nil {
			problems = append(problems, fmt.Sprintf("no service called %q%s; give a port such as 443", it, hint(near, nil)))
			continue
		}
		out = append(out, model.RefMatches(e.GetMeta().ID)...)
	}
	return out, problems
}

// sequence: before a named rule, else after the last rule.
func (r resolver) sequence(before string, problems []string) (int, []string) {
	var seqs []int
	for _, e := range r.st.List(model.KindFilterRule) {
		seqs = append(seqs, e.(*model.FilterRule).Sequence)
	}
	sort.Ints(seqs)
	if before == "" {
		if len(seqs) == 0 {
			return 10, problems
		}
		return seqs[len(seqs)-1] + 10, problems
	}
	e, near := r.byName(before, model.KindFilterRule)
	if e == nil {
		return 0, append(problems, fmt.Sprintf("no rule called %q to come before%s", before, hint(near, nil)))
	}
	at := e.(*model.FilterRule).Sequence
	prev := 0
	for _, s := range seqs {
		if s < at && s > prev {
			prev = s
		}
	}
	if at-prev < 2 {
		return 0, append(problems, fmt.Sprintf("no free place right before %q (sequence %d); name another rule or leave before out", before, at))
	}
	return prev + (at-prev)/2, problems
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func (r resolver) name(action string, from, to, services []string) string {
	verb := map[string]string{"accept": "allow", "drop": "block", "reject": "reject"}[action]
	parts := []string{verb}
	if len(from) > 0 {
		parts = append(parts, from[0])
	}
	if len(to) > 0 {
		parts = append(parts, "to", to[0])
	}
	if len(services) > 0 {
		parts = append(parts, services[0])
	}
	n := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(strings.Join(parts, "-")), "-"), "-")
	if len(n) > 60 {
		n = n[:60]
	}
	return n
}

// unique keeps a name free among the rules.
func (r resolver) unique(n string) string {
	taken := map[string]bool{}
	for _, e := range r.st.List(model.KindFilterRule) {
		taken[e.GetMeta().Name] = true
	}
	base := n
	for i := 2; taken[n]; i++ {
		n = fmt.Sprintf("%s-%d", base, i)
	}
	return n
}

func (r resolver) namesOf(k model.Kind) []string {
	var out []string
	for _, e := range r.st.List(k) {
		if r.visible(e) {
			out = append(out, e.GetMeta().Name)
		}
	}
	sort.Strings(out)
	return out
}

func hint(near, all []string) string {
	switch {
	case len(near) > 0:
		return " (did you mean " + strings.Join(near, ", ") + "?)"
	case len(all) > 0 && len(all) <= 12:
		return " (there are " + strings.Join(all, ", ") + ")"
	}
	return ""
}

// label names a match for a person: an object's name or the literal.
func (r resolver) label(ms []model.Match) string {
	if len(ms) == 0 {
		return "any"
	}
	var out []string
	for _, m := range ms {
		b, _ := json.Marshal(m)
		var v struct{ Ref, Literal string }
		_ = json.Unmarshal(b, &v)
		if v.Literal != "" {
			out = append(out, v.Literal)
			continue
		}
		if e := findObject(r.st, v.Ref); e != nil {
			out = append(out, e.GetMeta().Name)
		}
	}
	return strings.Join(out, ", ")
}

func (r resolver) zoneLabel(zs []model.Ref[model.Zone]) string {
	if len(zs) == 0 {
		return "any zone"
	}
	var out []string
	for _, z := range zs {
		if e, ok := r.st.Get(model.KindZone, z.ID); ok {
			out = append(out, e.GetMeta().Name)
		}
	}
	return strings.Join(out, ", ")
}

func (r resolver) sentence(fr *model.FilterRule) string {
	verb := map[string]string{"accept": "Allow", "drop": "Block", "reject": "Reject"}[fr.Action]
	if fr.Log {
		verb += " and log"
	}
	return fmt.Sprintf("%s from %s (%s) to %s (%s), %s %s.", verb,
		r.label(fr.FromAddresses), r.zoneLabel(fr.FromZones), r.label(fr.ToAddresses), r.zoneLabel(fr.ToZones), fr.Protocol, r.label(fr.Services))
}

func (r resolver) fields(fr *model.FilterRule) [][2]string {
	out := [][2]string{{"name", fr.Name}, {"action", fr.Action}, {"from_zones", r.zoneLabel(fr.FromZones)}, {"from_addresses", r.label(fr.FromAddresses)},
		{"to_zones", r.zoneLabel(fr.ToZones)}, {"to_addresses", r.label(fr.ToAddresses)}, {"protocol", fr.Protocol}, {"services", r.label(fr.Services)},
		{"sequence", fmt.Sprint(fr.Sequence)}}
	if fr.Log {
		out = append(out, [2]string{"log", "yes"})
	}
	if fr.Description != "" {
		out = append(out, [2]string{"description", fr.Description})
	}
	return out
}

// impact looks a connection the rule is for up before and after: which
// rule decides it now, and whether the new rule decides it then, or an
// earlier one hides it.
func (r resolver) impact(before, after *confstore.State, fr *model.FilterRule, rd *Reads) []string {
	src, ok1 := r.sample(after, fr.FromAddresses, fr.FromZones)
	dst, ok2 := r.sample(after, fr.ToAddresses, fr.ToZones)
	var note []string
	if !ok1 {
		return []string{"Name a source address or zone to see which connections it changes; from any address is a wide rule."}
	}
	if !ok2 {
		dst, ok2 = netip.MustParseAddr("192.0.2.1"), true
		note = append(note, "To any address: looked up with 192.0.2.1 as an example.")
	}
	port := 0
	for _, m := range fr.Services {
		b, _ := json.Marshal(m)
		var v struct{ Literal string }
		_ = json.Unmarshal(b, &v)
		if p, _, _ := strings.Cut(v.Literal, "-"); p != "" {
			fmt.Sscan(p, &port)
			break
		}
	}
	q := policylookup.Query{Src: src, Dst: dst, Proto: fr.Protocol, Port: port}
	// The rule's zones place the example addresses, which may lie outside
	// the firewall's networks (an address on the internet).
	if len(fr.FromZones) > 0 {
		q.SrcZone = fr.FromZones[0].ID
	}
	if len(fr.ToZones) > 0 {
		q.DstZone = fr.ToZones[0].ID
	}
	if rd.Where != nil {
		q.SiteID, q.NodeID = rd.Where(before)
	}
	conn := fmt.Sprintf("%s → %s", src, portOf(dst.String(), port))
	out := note
	if b, err := policylookup.Lookup(before, q); err == nil {
		out = append(out, fmt.Sprintf("Now %s is %s%s.", conn, verdictWord(b.Verdict), by(b)))
	}
	if a, err := policylookup.Lookup(after, q); err == nil {
		switch {
		case a.Rule != nil && a.Rule.ID == fr.ID:
			out = append(out, fmt.Sprintf("With the rule it is %s by %s.", verdictWord(a.Verdict), fr.Name))
		case a.Rule != nil:
			out = append(out, fmt.Sprintf("With the rule it is still %s by %s, which comes first: the new rule is hidden; place it before %s.", verdictWord(a.Verdict), a.Rule.Name, a.Rule.Name))
		default:
			out = append(out, fmt.Sprintf("With the rule it is still %s%s.", verdictWord(a.Verdict), by(a)))
		}
	}
	return out
}

// sample is an address a match stands for: a literal, or a host's first
// address.
func (r resolver) sample(st *confstore.State, ms []model.Match, zones []model.Ref[model.Zone]) (netip.Addr, bool) {
	if a, ok := r.sampleMatch(st, ms); ok {
		return a, true
	}
	if len(ms) > 0 {
		return netip.Addr{}, false
	}
	// No address: one in the network of an interface of the zone, not the
	// firewall's own.
	for _, z := range zones {
		for _, e := range st.List(model.KindInterface) {
			i := e.(*model.Interface)
			if i.Zone.ID != z.ID {
				continue
			}
			for _, cidr := range i.Addresses {
				p, err := netip.ParsePrefix(cidr)
				if err != nil {
					continue
				}
				for a := p.Masked().Addr().Next(); p.Contains(a); a = a.Next() {
					if a != p.Addr() {
						return a, true
					}
				}
			}
		}
	}
	return netip.Addr{}, false
}

func (r resolver) sampleMatch(st *confstore.State, ms []model.Match) (netip.Addr, bool) {
	for _, m := range ms {
		b, _ := json.Marshal(m)
		var v struct{ Ref, Literal string }
		_ = json.Unmarshal(b, &v)
		if v.Literal != "" {
			if p, err := netip.ParsePrefix(v.Literal); err == nil {
				return p.Addr().Next(), true
			}
			if a, err := netip.ParseAddr(v.Literal); err == nil {
				return a, true
			}
		}
		if h, ok := st.Get(model.KindHost, v.Ref); ok && len(h.(*model.Host).Addresses) > 0 {
			if a, err := netip.ParseAddr(h.(*model.Host).Addresses[0]); err == nil {
				return a, true
			}
		}
	}
	return netip.Addr{}, false
}

func verdictWord(v string) string {
	switch v {
	case "accept":
		return "allowed"
	case "drop", "reject":
		return "blocked"
	}
	return v
}

func by(r policylookup.Result) string {
	switch {
	case r.Rule != nil:
		return " by " + r.Rule.Name
	case r.Default != "":
		return " (" + r.Default + ")"
	}
	return ""
}
