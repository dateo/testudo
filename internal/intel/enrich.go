package intel

import (
	"net/netip"
	"slices"
	"sort"
	"strings"
	"time"
)

// The enrichment index (ADR 0032, E4): the reference sources (countries
// and autonomous systems) merged into one table of ranges that do not
// overlap, per address family, in source priority order. Its values are
// small indexes into a country table and an AS table, and it says which
// source answered each facet. Reverse aggregates (per country, per AS) are
// computed in the same pass. It is built off the request path and swapped
// atomically; a lookup never waits for a build.

// NetKind is what kind of network an AS is (E5).
type NetKind string

// Network kinds.
const (
	KindAccess    NetKind = "access"
	KindHosting   NetKind = "hosting"
	KindCloud     NetKind = "cloud"
	KindBusiness  NetKind = "business"
	KindEducation NetKind = "education"
	KindUnknown   NetKind = "unknown"
)

// NetKinds in the order pages show them.
var NetKinds = []NetKind{KindAccess, KindHosting, KindCloud, KindBusiness, KindEducation, KindUnknown}

// SourceRef names the source that answered a facet.
type SourceRef struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Updated time.Time `json:"updated,omitzero"`
}

// er4 and er6 are merged ranges: country and AS by index, and which source
// answered each (index into srcs, 0 for none).
type er4 struct {
	lo, hi      uint32
	as          uint32
	cc          uint16
	ccSrc, aSrc uint8
}

type er6 struct {
	lo, hi      u128
	as          uint32
	cc          uint16
	ccSrc, aSrc uint8
}

// ASInfo is what is known of an autonomous system.
type ASInfo struct {
	ASN     uint32  `json:"asn"`
	Org     string  `json:"org,omitempty"`
	Kind    NetKind `json:"kind"`
	KindBy  string  `json:"kind_by,omitempty"` // what said so: cloud ranges, curated list, peeringdb, a licensed database
	Country string  `json:"country,omitempty"`
}

// Aggregate is a country's or an AS's share of the address space.
type Aggregate struct {
	Key    string             `json:"key"` // country:DE, as:3320
	Ranges int                `json:"ranges"`
	V4     uint64             `json:"v4"`
	V6     uint64             `json:"v6_48"`
	Kinds  map[NetKind]uint64 `json:"kinds,omitempty"`  // IPv4 addresses per network kind
	TopAS  []ASShare          `json:"top_as,omitempty"` // a country's biggest networks
	AS     *ASInfo            `json:"as,omitempty"`     // an AS's own facts
}

// ASShare is an AS's IPv4 addresses in a country.
type ASShare struct {
	ASN  uint32  `json:"asn"`
	Org  string  `json:"org,omitempty"`
	Kind NetKind `json:"kind"`
	V4   uint64  `json:"v4"`
}

// Enrichment is one built index.
type Enrichment struct {
	v4   []er4
	v6   []er6
	ccs  []string // 0 is no country
	ases []uint32 // 0 is no AS
	srcs []SourceRef
	asi  map[uint32]*ASInfo
	// hosting are the ranges a licensed database flags as hosting,
	// merged and sorted.
	hosting []paint

	Countries map[string]*Aggregate
	ASes      map[uint32]*Aggregate
	Built     time.Time
}

// Enriched is what the index says of an address.
type Enriched struct {
	Prefix     string     `json:"prefix,omitempty"` // the stretch of addresses with these facts
	Size       uint64     `json:"size,omitempty"`   // IPv4 addresses, or IPv6 /64s
	Country    string     `json:"country,omitempty"`
	CountryBy  *SourceRef `json:"country_by,omitempty"`
	AS         *ASInfo    `json:"as,omitempty"`
	ASBy       *SourceRef `json:"as_by,omitempty"`
	NetKind    NetKind    `json:"network_kind"`
	NetKindBy  string     `json:"network_kind_by,omitempty"`
}

// span of a painted facet: value is an index (country or AS), src the
// source index.
type paint struct {
	lo, hi u128
	v      uint32
	src    uint8
	v4     bool
}

// paintOver adds the parts of add that rows does not cover yet: sources are
// painted in priority order, the first wins where they overlap.
func paintOver(rows, add []paint) []paint {
	out := make([]paint, 0, len(rows)+len(add))
	i := 0
	for _, a := range add {
		// Rows wholly before a.
		for i < len(rows) && rows[i].hi.less(a.lo) {
			out = append(out, rows[i])
			i++
		}
		x := a.lo
		done := false
		for j := i; j < len(rows) && !a.hi.less(rows[j].lo); j++ {
			if x.less(rows[j].lo) {
				b, _ := before(rows[j].lo)
				out = append(out, paint{x, b, a.v, a.src, a.v4})
			}
			n, overflow := rows[j].hi.add1()
			if overflow || a.hi.less(n) {
				done = true
				break
			}
			if x.less(n) {
				x = n
			}
		}
		if !done && !a.hi.less(x) {
			out = append(out, paint{x, a.hi, a.v, a.src, a.v4})
		}
	}
	out = append(out, rows[i:]...)
	sort.Slice(out, func(a, b int) bool { return out[a].lo.less(out[b].lo) })
	return out
}

// BuildEnrichment merges the reference tables of an index. kinds maps AS
// numbers to their network kind (E5); hosting are ranges a licensed
// database flags as hosting.
func BuildEnrichment(x *Index, kinds map[uint32]ASInfo, now time.Time) *Enrichment {
	e := &Enrichment{ccs: []string{""}, ases: []uint32{0}, srcs: []SourceRef{{}}, asi: map[uint32]*ASInfo{},
		Countries: map[string]*Aggregate{}, ASes: map[uint32]*Aggregate{}, Built: now}
	if x == nil {
		return e
	}
	var refs []*table
	for _, t := range x.tables {
		if t.kind == KindGeo || t.kind == KindASN {
			refs = append(refs, t)
		}
	}
	sort.SliceStable(refs, func(i, j int) bool {
		if refs[i].priority != refs[j].priority {
			return refs[i].priority < refs[j].priority
		}
		return refs[i].name < refs[j].name
	})
	ccIdx := map[string]uint32{"": 0}
	asIdx := map[uint32]uint32{0: 0}
	var ccRows, asRows []paint
	var hosting []paint
	for _, t := range refs {
		if len(e.srcs) == 255 {
			break
		}
		src := uint8(len(e.srcs))
		e.srcs = append(e.srcs, SourceRef{ID: t.id, Name: t.name})
		var cc, as []paint
		for _, s := range t.spans() {
			a := t.attrs[s.a]
			if a.Country != "" {
				i, ok := ccIdx[a.Country]
				if !ok {
					i = uint32(len(e.ccs))
					e.ccs = append(e.ccs, a.Country)
					ccIdx[a.Country] = i
				}
				cc = append(cc, paint{s.lo, s.hi, i, src, s.v4})
			}
			if a.ASN != 0 {
				i, ok := asIdx[a.ASN]
				if !ok {
					i = uint32(len(e.ases))
					e.ases = append(e.ases, a.ASN)
					asIdx[a.ASN] = i
				}
				as = append(as, paint{s.lo, s.hi, i, src, s.v4})
				if info := e.asi[a.ASN]; info == nil {
					e.asi[a.ASN] = &ASInfo{ASN: a.ASN, Org: a.Org, Country: a.Country}
				} else if info.Org == "" {
					info.Org = a.Org
				}
			}
			for _, tag := range a.Tags {
				if tag == "hosting" {
					hosting = append(hosting, paint{s.lo, s.hi, 1, src, s.v4})
				}
			}
		}
		ccRows = paintOver(ccRows, cc)
		asRows = paintOver(asRows, as)
	}
	sort.Slice(hosting, func(i, j int) bool { return hosting[i].lo.less(hosting[j].lo) })
	e.hosting = paintOver(nil, hosting)
	// Network kinds: what the caller knows (cloud, curated, PeeringDB),
	// else unknown.
	for asn, info := range e.asi {
		info.Kind = KindUnknown
		if k, ok := kinds[asn]; ok {
			info.Kind, info.KindBy = k.Kind, k.KindBy
		}
	}
	// One table with both facets: walk the two paintings together.
	toSpans := func(ps []paint) []struct {
		span
		a  uint32
		v4 bool
	} {
		out := make([]struct {
			span
			a  uint32
			v4 bool
		}, len(ps))
		for i, p := range ps {
			out[i].span, out[i].a, out[i].v4 = span{p.lo, p.hi}, p.v<<8|uint32(p.src), p.v4
		}
		return out
	}
	walk(toSpans(ccRows), toSpans(asRows), func(lo, hi u128, v4 bool, c, a int) {
		var cc, ccSrc, as, aSrc uint32
		if c >= 0 {
			cc, ccSrc = uint32(c)>>8, uint32(c)&0xff
		}
		if a >= 0 {
			as, aSrc = uint32(a)>>8, uint32(a)&0xff
		}
		if v4 {
			n := len(e.v4)
			if n > 0 && e.v4[n-1].hi+1 == uint32(lo.lo) && e.v4[n-1].cc == uint16(cc) && e.v4[n-1].as == as &&
				e.v4[n-1].ccSrc == uint8(ccSrc) && e.v4[n-1].aSrc == uint8(aSrc) {
				e.v4[n-1].hi = uint32(hi.lo)
			} else {
				e.v4 = append(e.v4, er4{uint32(lo.lo), uint32(hi.lo), as, uint16(cc), uint8(ccSrc), uint8(aSrc)})
			}
		} else {
			e.v6 = append(e.v6, er6{lo, hi, as, uint16(cc), uint8(ccSrc), uint8(aSrc)})
		}
		e.aggregate(lo, hi, v4, e.ccs[cc], e.ases[as], e.isHosting(lo))
	})
	e.finish()
	return e
}

// isHosting reports whether a licensed database flags the address as
// hosting.
func (e *Enrichment) isHosting(a u128) bool {
	i := sort.Search(len(e.hosting), func(i int) bool { return !e.hosting[i].hi.less(a) })
	return i < len(e.hosting) && !a.less(e.hosting[i].lo)
}

// SetUpdated tells the index when each source last changed, for the
// answers' attribution.
func (e *Enrichment) SetUpdated(at map[string]time.Time) {
	for i := range e.srcs {
		e.srcs[i].Updated = at[e.srcs[i].ID]
	}
}

// kindAt is the network kind of a stretch of an AS.
func (e *Enrichment) kindAt(asn uint32, hosting bool) NetKind {
	if info := e.asi[asn]; info != nil && info.Kind != KindUnknown {
		return info.Kind
	}
	if hosting {
		return KindHosting
	}
	return KindUnknown
}

func (e *Enrichment) aggregate(lo, hi u128, v4 bool, cc string, asn uint32, hosting bool) {
	n := size(lo, hi, v4)
	kind := e.kindAt(asn, hosting)
	add := func(key string, ag **Aggregate) {
		if *ag == nil {
			*ag = &Aggregate{Key: key, Kinds: map[NetKind]uint64{}}
		}
		a := *ag
		a.Ranges++
		if v4 {
			a.V4 += n
			a.Kinds[kind] += n
		} else {
			a.V6 += n
		}
	}
	if cc != "" {
		ag := e.Countries[cc]
		add("country:"+cc, &ag)
		e.Countries[cc] = ag
		if asn != 0 && v4 {
			ag.TopAS = addShare(ag.TopAS, asn, n)
		}
	}
	if asn != 0 {
		ag := e.ASes[asn]
		add("as:"+itoa(asn), &ag)
		e.ASes[asn] = ag
	}
}

func itoa(n uint32) string {
	var b [10]byte
	i := len(b)
	for {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			return string(b[i:])
		}
	}
}

// addShare counts an AS's addresses in a country; finish keeps the ten
// biggest.
func addShare(s []ASShare, asn uint32, n uint64) []ASShare {
	for i := range s {
		if s[i].ASN == asn {
			s[i].V4 += n
			return s
		}
	}
	return append(s, ASShare{ASN: asn, V4: n})
}

func (e *Enrichment) finish() {
	for _, ag := range e.Countries {
		sort.Slice(ag.TopAS, func(i, j int) bool {
			if ag.TopAS[i].V4 != ag.TopAS[j].V4 {
				return ag.TopAS[i].V4 > ag.TopAS[j].V4
			}
			return ag.TopAS[i].ASN < ag.TopAS[j].ASN
		})
		if len(ag.TopAS) > 10 {
			ag.TopAS = append([]ASShare(nil), ag.TopAS[:10]...)
		}
		for i := range ag.TopAS {
			if info := e.asi[ag.TopAS[i].ASN]; info != nil {
				ag.TopAS[i].Org, ag.TopAS[i].Kind = info.Org, info.Kind
			}
		}
	}
	for asn, ag := range e.ASes {
		ag.AS = e.asi[asn]
	}
	e.v4 = append([]er4(nil), e.v4...) // drop the slack of appends
	e.v6 = append([]er6(nil), e.v6...)
}

// Lookup tells what the reference sources say of an address.
func (e *Enrichment) Lookup(a netip.Addr) Enriched {
	out := Enriched{NetKind: KindUnknown}
	if e == nil || !a.IsValid() {
		return out
	}
	a = a.Unmap()
	v := toU128(a)
	var lo, hi u128
	var cc uint16
	var as uint32
	var ccSrc, aSrc uint8
	if a.Is4() {
		x := uint32(v.lo)
		i := sort.Search(len(e.v4), func(i int) bool { return e.v4[i].hi >= x })
		if i == len(e.v4) || e.v4[i].lo > x {
			return out
		}
		r := e.v4[i]
		lo, hi, cc, as, ccSrc, aSrc = u128{0, uint64(r.lo)}, u128{0, uint64(r.hi)}, r.cc, r.as, r.ccSrc, r.aSrc
	} else {
		i := sort.Search(len(e.v6), func(i int) bool { return !e.v6[i].hi.less(v) })
		if i == len(e.v6) || v.less(e.v6[i].lo) {
			return out
		}
		r := e.v6[i]
		lo, hi, cc, as, ccSrc, aSrc = r.lo, r.hi, r.cc, r.as, r.ccSrc, r.aSrc
	}
	out.Prefix = rangeText(lo, hi, a.Is4())
	if a.Is4() {
		out.Size = hi.lo - lo.lo + 1
	} else if hi.hi-lo.hi < 1<<62 {
		out.Size = hi.hi - lo.hi + 1 // /64s
	}
	if cc != 0 {
		out.Country = e.ccs[cc]
		s := e.srcs[ccSrc]
		out.CountryBy = &s
	}
	if as != 0 {
		asn := e.ases[as]
		info := *e.asi[asn]
		out.AS = &info
		s := e.srcs[aSrc]
		out.ASBy = &s
		out.NetKind, out.NetKindBy = info.Kind, info.KindBy
	}
	if out.NetKind == KindUnknown && e.isHosting(v) {
		out.NetKind, out.NetKindBy = KindHosting, "a licensed database"
	}
	return out
}

// Ranges is how many merged ranges the index holds.
func (e *Enrichment) Ranges() int {
	if e == nil {
		return 0
	}
	return len(e.v4) + len(e.v6)
}

// Networks are the merged ranges a filter of countries or AS numbers
// selects, for the reference sources that are stubs in tables: a filter
// that names a source selects the ranges where that source answered.
// Filters on other facets (service, category) select nothing here.
func (e *Enrichment) Networks(filters []Filter, tables []*table) []netip.Prefix {
	if e == nil {
		return nil
	}
	stubbed := map[string]bool{}
	for _, t := range tables {
		if t.stub() {
			stubbed[t.id], stubbed[t.name] = true, true
		}
	}
	if len(stubbed) == 0 {
		return nil
	}
	type want struct {
		cc, as uint32
		src    map[uint8]bool
	}
	var ws []want
	for _, f := range filters {
		if f.Service != "" || f.Category != "" || f.Region != "" || f.Country == "" && f.ASN == 0 {
			continue
		}
		w := want{}
		if f.Country != "" {
			i := slices.Index(e.ccs, strings.ToUpper(f.Country))
			if i <= 0 {
				continue
			}
			w.cc = uint32(i)
		}
		if f.ASN != 0 {
			i := slices.Index(e.ases, f.ASN)
			if i <= 0 {
				continue
			}
			w.as = uint32(i)
		}
		if len(f.Sources) > 0 {
			w.src = map[uint8]bool{}
			for i, s := range e.srcs {
				if i > 0 && (slices.Contains(f.Sources, s.ID) || slices.Contains(f.Sources, s.Name)) && stubbed[s.ID] {
					w.src[uint8(i)] = true
				}
			}
			if len(w.src) == 0 {
				continue
			}
		}
		ws = append(ws, w)
	}
	if len(ws) == 0 {
		return nil
	}
	hit := func(cc uint16, as uint32, ccSrc, aSrc uint8) bool {
		for _, w := range ws {
			if w.cc != 0 && (uint32(cc) != w.cc || w.src != nil && !w.src[ccSrc]) {
				continue
			}
			if w.as != 0 && (as != w.as || w.src != nil && !w.src[aSrc]) {
				continue
			}
			return true
		}
		return false
	}
	var out []netip.Prefix
	for _, r := range e.v4 {
		if hit(r.cc, r.as, r.ccSrc, r.aSrc) {
			out = append(out, RangePrefixes(fromU128(u128{0, uint64(r.lo)}, true), fromU128(u128{0, uint64(r.hi)}, true))...)
		}
	}
	for _, r := range e.v6 {
		if hit(r.cc, r.as, r.ccSrc, r.aSrc) {
			out = append(out, RangePrefixes(fromU128(r.lo, false), fromU128(r.hi, false))...)
		}
	}
	return out
}

// KindNetworks are the ranges of the networks of a kind (ADR 0032, E10):
// those of every AS of that kind, and for hosting the ranges a licensed
// database flags as hosting.
func (e *Enrichment) KindNetworks(kind NetKind) []netip.Prefix {
	if e == nil {
		return nil
	}
	of := map[uint32]bool{}
	for i, asn := range e.ases {
		if info := e.asi[asn]; info != nil && info.Kind == kind {
			of[uint32(i)] = true
		}
	}
	var out []netip.Prefix
	for _, r := range e.v4 {
		if of[r.as] {
			out = append(out, RangePrefixes(fromU128(u128{0, uint64(r.lo)}, true), fromU128(u128{0, uint64(r.hi)}, true))...)
		}
	}
	for _, r := range e.v6 {
		if of[r.as] {
			out = append(out, RangePrefixes(fromU128(r.lo, false), fromU128(r.hi, false))...)
		}
	}
	if kind == KindHosting {
		for _, h := range e.hosting {
			out = append(out, RangePrefixes(fromU128(h.lo, h.v4), fromU128(h.hi, h.v4))...)
		}
	}
	return out
}

// CloudServices are the services of the catalogue whose ranges anyone can
// rent compute in: they are cloud, exactly.
var CloudServices = []Filter{{Service: "aws"}, {Service: "google/cloud"}, {Service: "azure"}}
