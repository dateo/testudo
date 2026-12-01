package intel

import (
	"sort"
	"strconv"
	"time"
)

// The history of a source's updates (ADR 0032, E3): every attempt that
// downloaded something, what changed, and the versions held back. The
// store computes it; whoever keeps it (the engine, in SQLite) gets it
// through Store.OnUpdate.

// Results of an update.
const (
	ResultApplied   = "applied"
	ResultUnchanged = "unchanged"
	ResultHeldBack  = "held_back"
	ResultFailed    = "failed"
)

// MaxChanges is how many added and removed entries of a list one update
// keeps; above it the update says so and summarises by facet.
const MaxChanges = 20000

// maxMoveExamples is how many example prefixes a move keeps.
const maxMoveExamples = 50

// Update is one attempt to update a source.
type Update struct {
	Source string    `json:"source"`
	Name   string    `json:"name"`
	Kind   Kind      `json:"kind"`
	At     time.Time `json:"at"`
	Result string    `json:"result"`
	Reason string    `json:"reason,omitempty"`
	SHA256 string    `json:"sha256,omitempty"`
	// Records and Types are the new version's (for a held-back version,
	// the version that was held back).
	Records int          `json:"records"`
	Types   map[Type]int `json:"types,omitempty"`
	Added   int          `json:"added"`
	Removed int          `json:"removed"`
	// Changes are the added and removed entries of a list, at most
	// MaxChanges; Truncated says there were more, and ByFacet counts them
	// all per category or service.
	Changes   []Change          `json:"changes,omitempty"`
	Truncated bool              `json:"truncated,omitempty"`
	ByFacet   map[string][2]int `json:"by_facet,omitempty"` // facet -> added, removed
	// Areas and Moves are a reference source's summary (geo, ASN): per
	// country and per AS what was added and removed, and the ranges whose
	// country or AS changed.
	Areas []AreaChange `json:"areas,omitempty"`
	Moves []Move       `json:"moves,omitempty"`
}

// Change is one entry added to or removed from a list.
type Change struct {
	Op    string `json:"op"` // add, remove
	Type  Type   `json:"type"`
	Value string `json:"value"`
	Facet string `json:"facet,omitempty"` // its category or service
}

// AreaChange is what an update added to and removed from one country or
// AS: ranges, IPv4 addresses and IPv6 /48s.
type AreaChange struct {
	Key           string `json:"key"` // country:DE, as:3320
	RangesAdded   int    `json:"ranges_added"`
	RangesRemoved int    `json:"ranges_removed"`
	V4Added       uint64 `json:"v4_added"`
	V4Removed     uint64 `json:"v4_removed"`
	V6Added       uint64 `json:"v6_48_added"`
	V6Removed     uint64 `json:"v6_48_removed"`
}

// Move is address space whose country or AS changed.
type Move struct {
	From     string   `json:"from"`
	To       string   `json:"to"`
	Ranges   int      `json:"ranges"`
	V4       uint64   `json:"v4"`
	V6       uint64   `json:"v6_48"`
	Examples []string `json:"examples,omitempty"`
}

// facetOf names what a list entry is about, for the summary.
func facetOf(a Attrs) string {
	switch {
	case a.Category != "":
		return string(a.Category)
	case a.Service != "":
		return a.Service
	}
	return ""
}

type span struct{ lo, hi u128 }

// spans are a table's networks as one sorted list, IPv4 in the low bits.
func (t *table) spans() []struct {
	span
	a  uint32
	v4 bool
} {
	out := make([]struct {
		span
		a  uint32
		v4 bool
	}, 0, len(t.v4)+len(t.v6))
	for _, r := range t.v4 {
		out = append(out, struct {
			span
			a  uint32
			v4 bool
		}{span{u128{0, uint64(r.lo)}, u128{0, uint64(r.hi)}}, r.a, true})
	}
	for _, r := range t.v6 {
		out = append(out, struct {
			span
			a  uint32
			v4 bool
		}{span{r.lo, r.hi}, r.a, false})
	}
	return out
}

// prefixOf writes a span that is one prefix (as every record's is).
func prefixOf(s span, v4 bool) string {
	width := 128
	if v4 {
		width = 32
	}
	bits := width
	for k := 0; k < width; k++ {
		if s.lo.lastOf(k) == s.hi {
			bits = width - k
			break
		}
	}
	p, err := fromU128(s.lo, v4).Prefix(bits)
	if err != nil {
		return fromU128(s.lo, v4).String()
	}
	return p.String()
}

// diffList compares the entries of two versions of a list.
func diffList(old, cur *table, u *Update) {
	type key struct {
		s  span
		v4 bool
	}
	oldNets := map[key]uint32{}
	if old != nil {
		for _, s := range old.spans() {
			oldNets[key{s.span, s.v4}] = s.a
		}
	}
	add := func(op string, typ Type, value string, a Attrs) {
		f := facetOf(a)
		if u.ByFacet == nil {
			u.ByFacet = map[string][2]int{}
		}
		c := u.ByFacet[f]
		if op == "add" {
			u.Added++
			c[0]++
		} else {
			u.Removed++
			c[1]++
		}
		u.ByFacet[f] = c
		if len(u.Changes) < MaxChanges {
			u.Changes = append(u.Changes, Change{Op: op, Type: typ, Value: value, Facet: f})
		} else {
			u.Truncated = true
		}
	}
	for _, s := range cur.spans() {
		k := key{s.span, s.v4}
		if _, ok := oldNets[k]; ok {
			delete(oldNets, k)
			continue
		}
		add("add", Network, prefixOf(s.span, s.v4), cur.attrs[s.a])
	}
	gone := make([]key, 0, len(oldNets))
	for k := range oldNets {
		gone = append(gone, k)
	}
	sort.Slice(gone, func(i, j int) bool { return gone[i].s.lo.less(gone[j].s.lo) })
	for _, k := range gone {
		add("remove", Network, prefixOf(k.s, k.v4), old.attrs[oldNets[k]])
	}
	for _, typ := range []Type{Domain, URL, SHA256} {
		get := func(t *table) map[string]uint32 {
			if t == nil {
				return nil
			}
			switch typ {
			case Domain:
				return t.domains
			case URL:
				return t.urls
			}
			return t.hashes
		}
		o, c := get(old), get(cur)
		names := make([]string, 0, len(c))
		for v := range c {
			if _, ok := o[v]; !ok {
				names = append(names, v)
			}
		}
		sort.Strings(names)
		for _, v := range names {
			add("add", typ, v, cur.attrs[c[v]])
		}
		names = names[:0]
		for v := range o {
			if _, ok := c[v]; !ok {
				names = append(names, v)
			}
		}
		sort.Strings(names)
		for _, v := range names {
			add("remove", typ, v, old.attrs[o[v]])
		}
	}
	if len(u.ByFacet) == 1 {
		if _, ok := u.ByFacet[""]; ok {
			u.ByFacet = nil // nothing to summarise by
		}
	}
}

// size counts a segment: IPv4 addresses, or IPv6 /48s.
func size(lo, hi u128, v4 bool) uint64 {
	if v4 {
		return hi.lo - lo.lo + 1
	}
	// /48s: the top 48 bits.
	return (hi.hi >> 16) - (lo.hi >> 16) + 1
}

// diffAreas summarises two versions of a reference source per country
// and per AS, walking both tables' ranges together: every stretch of
// address space is either added, removed, unchanged or moved.
func diffAreas(old, cur *table, u *Update) {
	facets := []func(Attrs) string{}
	if cur.kind == KindGeo || old != nil && old.kind == KindGeo {
		facets = append(facets, func(a Attrs) string {
			if a.Country == "" {
				return ""
			}
			return "country:" + a.Country
		})
	}
	facets = append(facets, func(a Attrs) string {
		if a.ASN == 0 {
			return ""
		}
		return "as:" + strconv.FormatUint(uint64(a.ASN), 10)
	})
	areas := map[string]*AreaChange{}
	area := func(k string) *AreaChange {
		a := areas[k]
		if a == nil {
			a = &AreaChange{Key: k}
			areas[k] = a
		}
		return a
	}
	moves := map[[2]string]*Move{}
	for _, facet := range facets {
		var os []struct {
			span
			a  uint32
			v4 bool
		}
		if old != nil {
			os = old.spans()
		}
		walk(os, cur.spans(), func(lo, hi u128, v4 bool, o, c int) {
			var ok, ck string
			if o >= 0 {
				ok = facet(old.attrs[o])
			}
			if c >= 0 {
				ck = facet(cur.attrs[c])
			}
			if ok == ck {
				return
			}
			n := size(lo, hi, v4)
			switch {
			case ok == "":
				a := area(ck)
				a.RangesAdded++
				addSize(&a.V4Added, &a.V6Added, n, v4)
			case ck == "":
				a := area(ok)
				a.RangesRemoved++
				addSize(&a.V4Removed, &a.V6Removed, n, v4)
			default:
				m := moves[[2]string{ok, ck}]
				if m == nil {
					m = &Move{From: ok, To: ck}
					moves[[2]string{ok, ck}] = m
				}
				m.Ranges++
				addSize(&m.V4, &m.V6, n, v4)
				if len(m.Examples) < maxMoveExamples {
					m.Examples = append(m.Examples, rangeText(lo, hi, v4))
				}
				// A move takes the space from one area to the other.
				f, t := area(ok), area(ck)
				f.RangesRemoved++
				t.RangesAdded++
				addSize(&f.V4Removed, &f.V6Removed, n, v4)
				addSize(&t.V4Added, &t.V6Added, n, v4)
			}
		})
	}
	for _, a := range areas {
		u.Areas = append(u.Areas, *a)
		u.Added += a.RangesAdded
		u.Removed += a.RangesRemoved
	}
	sort.Slice(u.Areas, func(i, j int) bool { return u.Areas[i].Key < u.Areas[j].Key })
	for _, m := range moves {
		u.Moves = append(u.Moves, *m)
	}
	sort.Slice(u.Moves, func(i, j int) bool {
		if u.Moves[i].V4 != u.Moves[j].V4 {
			return u.Moves[i].V4 > u.Moves[j].V4
		}
		return u.Moves[i].From+u.Moves[i].To < u.Moves[j].From+u.Moves[j].To
	})
}

func addSize(v4n, v6n *uint64, n uint64, v4 bool) {
	if v4 {
		*v4n += n
	} else {
		*v6n += n
	}
}

// rangeText writes a stretch of addresses as a prefix when it is one, else
// as from-to.
func rangeText(lo, hi u128, v4 bool) string {
	ps := RangePrefixes(fromU128(lo, v4), fromU128(hi, v4))
	if len(ps) == 1 {
		return ps[0].String()
	}
	return fromU128(lo, v4).String() + "-" + fromU128(hi, v4).String()
}

// walk calls fn for every stretch of address space covered by either list,
// with the index of the old and the new range covering it (-1 for none).
// Within one list, ranges are taken as not overlapping: where they do, the
// first by start covers.
func walk(old, cur []struct {
	span
	a  uint32
	v4 bool
}, fn func(lo, hi u128, v4 bool, o, c int)) {
	i, j := 0, 0
	var x u128
	started := false
	for i < len(old) || j < len(cur) {
		// The next point to look at: x, or the next start if nothing covers x.
		for i < len(old) && old[i].hi.less(x) && started {
			i++
		}
		for j < len(cur) && cur[j].hi.less(x) && started {
			j++
		}
		if i >= len(old) && j >= len(cur) {
			return
		}
		oc := i < len(old) && (!x.less(old[i].lo) && started)
		cc := j < len(cur) && (!x.less(cur[j].lo) && started)
		if !oc && !cc {
			// Jump to the next start.
			switch {
			case i >= len(old):
				x = cur[j].lo
			case j >= len(cur):
				x = old[i].lo
			case old[i].lo.less(cur[j].lo):
				x = old[i].lo
			default:
				x = cur[j].lo
			}
			started = true
			continue
		}
		// x is covered by one or both; the stretch ends at the first end or
		// the next start of the other list.
		end := u128{^uint64(0), ^uint64(0)}
		v4 := false
		o, c := -1, -1
		if oc {
			end, o, v4 = old[i].hi, int(old[i].a), old[i].v4
		} else if i < len(old) && x.less(old[i].lo) {
			if b, ok := before(old[i].lo); ok && b.less(end) {
				end = b
			}
		}
		if cc {
			if cur[j].hi.less(end) {
				end = cur[j].hi
			}
			c, v4 = int(cur[j].a), cur[j].v4
		} else if j < len(cur) && x.less(cur[j].lo) {
			if b, ok := before(cur[j].lo); ok && b.less(end) {
				end = b
			}
		}
		// IPv4 and IPv6 never share a stretch: IPv4 lives in the low bits.
		fn(x, end, v4, o, c)
		next, overflow := end.add1()
		if overflow {
			return
		}
		x = next
	}
}

// before is the address before a (false for zero).
func before(a u128) (u128, bool) {
	if a.lo > 0 {
		return u128{a.hi, a.lo - 1}, true
	}
	if a.hi > 0 {
		return u128{a.hi - 1, ^uint64(0)}, true
	}
	return u128{}, false
}

// diff fills an update's changes from two versions of a source.
func diff(old, cur *table, u *Update) {
	if cur == nil {
		return
	}
	if cur.kind == KindGeo || cur.kind == KindASN {
		diffAreas(old, cur, u)
		return
	}
	diffList(old, cur, u)
}
