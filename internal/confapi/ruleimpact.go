package confapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"sort"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/policylookup"
)

// ruleImpact answers POST /api/v1/rule-impact with a filter rule as the
// editor holds it (ADR P6 in docs/development/design-system/policy): of the connections of the
// last 24 hours (the ones tracked now when there is no flow history), how
// many the rule as saved meets, how many it would still meet as edited,
// which it would newly meet, and where those it no longer meets would go.
// Nothing is committed.
//
// ruleImpactDistinct bounds the lookups (two per distinct connection) so
// the editor's line answers in about a second.
const ruleImpactDistinct = 1500

func (s *Server) ruleImpact(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup("filter-rules")
	if !who(r).CanAnywhere(Area(info), "read") {
		fail(w, http.StatusForbidden, "forbidden", fmt.Sprintf("needs %s:read", Area(info)))
		return
	}
	body, err := readBody(w, r, 1<<20)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	e, err := model.Decode(model.KindFilterRule, body)
	if err != nil {
		s.writeErr(w, bad("%v", err))
		return
	}
	rule := e.(*model.FilterRule)
	before := s.Store.Current()
	op := confstore.Op{Type: confstore.OpCreate, Kind: model.KindFilterRule, ID: rule.ID, Object: json.RawMessage(body)}
	if rule.ID == "" {
		rule.ID = confstore.NewID()
		raw, _ := json.Marshal(rule)
		op.ID, op.Object = rule.ID, raw
	} else if cur, ok := before.Get(model.KindFilterRule, rule.ID); ok {
		op.Type, op.IfMatch = confstore.OpUpdate, cur.GetMeta().Version
	}
	after, _, err := s.Store.Preview(who(r).Name, []confstore.Op{op})
	if err != nil {
		s.writeErr(w, err)
		return
	}
	source := "flows_24h"
	var conns []Conn
	if s.RecentConnections != nil {
		conns = s.RecentConnections(impactMaxConns)
	}
	if len(conns) == 0 && s.Connections != nil {
		source, conns = "tracked_now", s.Connections()
	}
	// The same connection seen again counts again, but is looked up once;
	// the newest distinct ones are measured, at most ruleImpactDistinct.
	type key struct {
		proto, src, dst, dir string
		port                 int
	}
	weight := map[key]int{}
	var distinct []Conn
	for _, c := range conns {
		k := key{c.Proto, c.Src, c.Dst, c.Direction, c.DstPort}
		if weight[k] == 0 {
			if len(distinct) >= ruleImpactDistinct {
				continue
			}
			distinct = append(distinct, c)
		}
		weight[k]++
	}
	type where struct {
		Rule    *policylookup.RuleRef `json:"rule,omitempty"`
		Verdict string                `json:"verdict"`
		Count   int                   `json:"count"`
	}
	var matched, still, newly, falls int
	goes := map[string]*where{}
	var examplesFall, examplesNew []Conn
	checked := 0
	identify := s.identify()
	site, node := s.here()
	for _, c := range distinct {
		n := weight[key{c.Proto, c.Src, c.Dst, c.Direction, c.DstPort}]
		checked += n
		src, err1 := netip.ParseAddr(c.Src)
		dst, err2 := netip.ParseAddr(c.Dst)
		if err1 != nil || err2 != nil {
			continue
		}
		q := policylookup.Query{Locate: s.Locate, Identify: identify, SiteID: site, NodeID: node, Src: src, Dst: dst, Proto: c.Proto, Port: c.DstPort, Direction: c.Direction}
		r0, e0 := policylookup.Lookup(before, q)
		r1, e1 := policylookup.Lookup(after, q)
		if e0 != nil || e1 != nil {
			continue
		}
		was := r0.Rule != nil && r0.Rule.ID == rule.ID
		is := r1.Rule != nil && r1.Rule.ID == rule.ID
		switch {
		case was && is:
			matched += n
			still += n
		case was:
			matched += n
			falls += n
			k := r1.Verdict
			if r1.Rule != nil {
				k = r1.Rule.ID
			}
			if goes[k] == nil {
				goes[k] = &where{Rule: r1.Rule, Verdict: r1.Verdict}
			}
			goes[k].Count += n
			if len(examplesFall) < 50 {
				examplesFall = append(examplesFall, c)
			}
		case is:
			newly += n
			if len(examplesNew) < 50 {
				examplesNew = append(examplesNew, c)
			}
		}
	}
	to := make([]*where, 0, len(goes))
	for _, g := range goes {
		to = append(to, g)
	}
	sort.Slice(to, func(i, j int) bool { return to[i].Count > to[j].Count })
	writeJSON(w, http.StatusOK, map[string]any{
		"source": source, "checked": checked, "distinct": len(distinct), "seen": len(conns), "matched": matched, "still": still, "newly": newly, "falls": falls,
		"falls_to": to, "fall_examples": examplesFall, "new_examples": examplesNew,
	})
}
