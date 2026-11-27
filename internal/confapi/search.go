package confapi

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"sort"
	"strconv"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
)

// The ObjectPicker's and the command palette's search (docs/decisions/
// 0020-design-system-rollout.md, D5): one query over every kind a field accepts. It
// matches names, descriptions, member names, addresses, networks, ports
// and the other identifying values; an address finds the objects whose
// networks contain it and a network the objects inside it. Typed values
// come back in their canonical form so the console stores one notation
// (Postel's law: "10.20.0.0 255.255.0.0" › "10.20.0.0/16", "8000:8100" ›
// "8000-8100").
//
//	GET /api/v1/search?q=10.20&sources=host,host_group,alias&limit=6
//
// The answer has one group per source the caller may read, each with its
// best matches (limit, at most 50) and how many matched in all, and the
// literal when q is an address, a network, a range or a port.

type searchItem struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
	score int
}

type searchGroup struct {
	Source string       `json:"source"`
	Total  int          `json:"total"`
	Items  []searchItem `json:"items"`
}

type searchLiteral struct {
	Type      string `json:"type"` // address, network, range, port
	Canonical string `json:"canonical"`
}

// valueKeys are the fields that identify an object beside its name, in
// the order the picker shows the first one found.
var valueKeys = []string{"addresses", "address", "ports", "entries", "dns_names", "mac", "device", "interfaces", "subnet", "endpoint"}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		limit = 6
	}
	limit = min(limit, 50)
	st := s.Store.Current()
	id := who(r)
	lit := parseLiteral(q)
	var groups []searchGroup
	for src := range strings.SplitSeq(r.URL.Query().Get("sources"), ",") {
		info, ok := model.Lookup(strings.TrimSpace(src))
		if !ok || !id.CanAnywhere(Area(info), "read") {
			continue
		}
		g := searchGroup{Source: string(info.Kind), Items: []searchItem{}}
		for _, e := range st.List(info.Kind) {
			m := e.GetMeta()
			if !id.mayView(st, info, m.Scope, e) {
				continue
			}
			var fields map[string]any
			shown, _ := s.answer(id, e)
			b, _ := json.Marshal(shown)
			_ = json.Unmarshal(b, &fields)
			score := matchScore(q, lit, m.Name, m.Description, fields)
			if score <= 0 {
				continue
			}
			g.Total++
			g.Items = append(g.Items, searchItem{Kind: string(info.Kind), ID: m.ID, Name: m.Name, Value: firstValue(fields), score: score})
		}
		sort.SliceStable(g.Items, func(i, j int) bool {
			if g.Items[i].score != g.Items[j].score {
				return g.Items[i].score > g.Items[j].score
			}
			return strings.ToLower(g.Items[i].Name) < strings.ToLower(g.Items[j].Name)
		})
		if len(g.Items) > limit {
			g.Items = g.Items[:limit]
		}
		groups = append(groups, g)
	}
	out := map[string]any{"groups": groups}
	if lit != nil {
		out["literal"] = lit
	}
	writeJSON(w, http.StatusOK, out)
}

// matchScore says how well an object matches: 0 not at all; an exact name
// beats a name prefix beats a word anywhere beats an address relation.
func matchScore(q string, lit *searchLiteral, name, desc string, fields map[string]any) int {
	if q == "" {
		return 1
	}
	lq, ln := strings.ToLower(q), strings.ToLower(name)
	switch {
	case ln == lq:
		return 100
	case strings.HasPrefix(ln, lq):
		return 80
	}
	values := stringsOf(fields)
	hay := strings.ToLower(name + " " + desc + " " + strings.Join(values, " "))
	all := true
	for word := range strings.FieldsSeq(lq) {
		if !strings.Contains(hay, word) {
			all = false
			break
		}
	}
	if all {
		return 50
	}
	if lit != nil && (lit.Type == "address" || lit.Type == "network") {
		qp, err := netip.ParsePrefix(prefixOf(lit.Canonical))
		if err == nil {
			for _, v := range values {
				if p, err := netip.ParsePrefix(prefixOf(v)); err == nil && (p.Overlaps(qp)) {
					return 30
				}
			}
		}
	}
	return 0
}

// prefixOf makes an address a one-address network.
func prefixOf(s string) string {
	if strings.Contains(s, "/") {
		return s
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return netip.PrefixFrom(a, a.BitLen()).String()
	}
	return s
}

// stringsOf is every string value of an object's identifying fields.
func stringsOf(fields map[string]any) []string {
	var out []string
	for _, k := range valueKeys {
		switch v := fields[k].(type) {
		case string:
			out = append(out, v)
		case []any:
			for _, x := range v {
				if s, ok := x.(string); ok {
					out = append(out, s)
				}
			}
		}
	}
	return out
}

// firstValue is the identifying value the picker shows beside the name.
func firstValue(fields map[string]any) string {
	if m, ok := fields["members"].([]any); ok {
		if len(m) == 1 {
			return "1 member"
		}
		return strconv.Itoa(len(m)) + " members"
	}
	for _, k := range valueKeys {
		switch v := fields[k].(type) {
		case string:
			if v != "" {
				return v
			}
		case []any:
			var ss []string
			for _, x := range v {
				if s, ok := x.(string); ok {
					ss = append(ss, s)
				}
			}
			if len(ss) > 2 {
				return strings.Join(ss[:2], ", ") + " +" + strconv.Itoa(len(ss)-2)
			}
			if len(ss) > 0 {
				return strings.Join(ss, ", ")
			}
		}
	}
	return ""
}

// parseLiteral reads what an admin typed as an address, a network (CIDR or
// address and mask), a range or a port (range), or returns nil.
func parseLiteral(q string) *searchLiteral {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	if f := strings.Fields(q); len(f) == 2 {
		a, err1 := netip.ParseAddr(f[0])
		m, err2 := netip.ParseAddr(f[1])
		if err1 == nil && err2 == nil && a.Is4() && m.Is4() {
			if bits, ok := maskBits(m); ok {
				return &searchLiteral{"network", netip.PrefixFrom(a, bits).Masked().String()}
			}
		}
		return nil
	}
	if p, err := netip.ParsePrefix(q); err == nil {
		return &searchLiteral{"network", p.Masked().String()}
	}
	if a, err := netip.ParseAddr(q); err == nil {
		return &searchLiteral{"address", a.String()}
	}
	if lo, hi, ok := strings.Cut(q, "-"); ok {
		a, err1 := netip.ParseAddr(strings.TrimSpace(lo))
		b, err2 := netip.ParseAddr(strings.TrimSpace(hi))
		if err1 == nil && err2 == nil && a.BitLen() == b.BitLen() && !b.Less(a) {
			return &searchLiteral{"range", a.String() + "-" + b.String()}
		}
	}
	lo, hi, rng := strings.Cut(strings.ReplaceAll(q, ":", "-"), "-")
	if p1, err := strconv.Atoi(strings.TrimSpace(lo)); err == nil && p1 >= 1 && p1 <= 65535 {
		if !rng {
			return &searchLiteral{"port", strconv.Itoa(p1)}
		}
		if p2, err := strconv.Atoi(strings.TrimSpace(hi)); err == nil && p2 >= p1 && p2 <= 65535 {
			return &searchLiteral{"port", strconv.Itoa(p1) + "-" + strconv.Itoa(p2)}
		}
	}
	return nil
}

// maskBits is the prefix length of a contiguous IPv4 mask.
func maskBits(m netip.Addr) (int, bool) {
	b := m.As4()
	n := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	bits := 0
	for n&0x80000000 != 0 {
		bits++
		n <<= 1
	}
	return bits, n == 0
}
