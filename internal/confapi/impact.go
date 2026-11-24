package confapi

import (
	"net/http"
	"net/netip"
	"sort"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/policylookup"
)

// Conn is a connection the node tracks now, with its direction: in (to
// the node), out (from it) or forward (through it).
type Conn struct {
	Proto     string `json:"proto"`
	Src       string `json:"src"`
	Dst       string `json:"dst"`
	SrcPort   int    `json:"src_port,omitempty"`
	DstPort   int    `json:"dst_port,omitempty"`
	Direction string `json:"direction"`
}

// Affected is a connection a change would stop or let through.
type Affected struct {
	Conn
	Before string                `json:"before"`
	After  string                `json:"after"`
	Was    *policylookup.RuleRef `json:"was,omitempty"`
	Now    *policylookup.RuleRef `json:"now,omitempty"`
}

const impactMaxConns = 20000
const impactMaxShown = 200

// impact answers POST /api/v1/impact {"changesets": [...]}: of the
// connections the node tracks now, which the change sets would stop (they
// pass now and would be dropped or rejected after) and which they would
// let through. Each connection is put to the policy as it is and as it
// would be; nothing is committed.
func (s *Server) impact(w http.ResponseWriter, r *http.Request) {
	_, ops, ok := s.applyInput(w, r)
	if !ok {
		return
	}
	if s.Connections == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node cannot list its connections")
		return
	}
	before := s.Store.Current()
	after, _, err := s.Store.Preview(who(r).Name, ops)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	conns := s.Connections()
	identify := s.identify()
	site, node := s.here()
	checked := len(conns)
	if checked > impactMaxConns {
		conns, checked = conns[:impactMaxConns], impactMaxConns
	}
	var stopped, opened []Affected
	verdict := func(st *confstore.State, q policylookup.Query) (string, *policylookup.RuleRef) {
		res, err := policylookup.Lookup(st, q)
		if err != nil {
			return "", nil
		}
		return res.Verdict, res.Rule
	}
	for _, c := range conns {
		src, err1 := netip.ParseAddr(c.Src)
		dst, err2 := netip.ParseAddr(c.Dst)
		if err1 != nil || err2 != nil {
			continue
		}
		q := policylookup.Query{Locate: s.Locate, Identify: identify, SiteID: site, NodeID: node, Src: src, Dst: dst, Proto: c.Proto, Port: c.DstPort, Direction: c.Direction}
		v0, r0 := verdict(before, q)
		v1, r1 := verdict(after, q)
		if v0 == "" || v1 == "" || (v0 == "accept") == (v1 == "accept") {
			continue
		}
		a := Affected{Conn: c, Before: v0, After: v1, Was: r0, Now: r1}
		if v0 == "accept" {
			stopped = append(stopped, a)
		} else {
			opened = append(opened, a)
		}
	}
	order := func(l []Affected) []Affected {
		sort.Slice(l, func(i, j int) bool {
			if l[i].Direction != l[j].Direction {
				return l[i].Direction < l[j].Direction
			}
			return l[i].Dst+l[i].Src < l[j].Dst+l[j].Src
		})
		if len(l) > impactMaxShown {
			l = l[:impactMaxShown]
		}
		if l == nil {
			l = []Affected{}
		}
		return l
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"checked": checked, "stopped_total": len(stopped), "opened_total": len(opened),
		"stopped": order(stopped), "opened": order(opened),
	})
}
