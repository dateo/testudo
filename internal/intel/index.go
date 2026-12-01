package intel

import (
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// A table holds one source's records in a form made for lookups: address
// ranges sorted by their start, with the facets kept once per distinct
// value.
type table struct {
	id, name string
	kind     Kind
	priority int

	attrs   []Attrs
	v4      []r4
	v4max   []uint32 // the largest end among v4[0..i]
	v6      []r6
	v6max   []u128
	domains map[string]uint32
	urls    map[string]uint32
	hashes  map[string]uint32
	// netTypes are what a network source (PeeringDB) says each AS is, in
	// its own words (its network type).
	netTypes map[uint32]string
	count    int
}

type r4 struct{ lo, hi, a uint32 }
type r6 struct {
	lo, hi u128
	a      uint32
}

// builder collects a source's records into a table.
type builder struct {
	t     *table
	index map[string]uint32
}

func newBuilder(id, name string, kind Kind, priority int) *builder {
	return &builder{t: &table{id: id, name: name, kind: kind, priority: priority, domains: map[string]uint32{},
		urls: map[string]uint32{}, hashes: map[string]uint32{}}, index: map[string]uint32{}}
}

func attrKey(a Attrs) string {
	return a.Country + "\x00" + strconv.FormatUint(uint64(a.ASN), 10) + "\x00" + a.Org + "\x00" + a.Service + "\x00" +
		a.Region + "\x00" + string(a.Category) + "\x00" + strconv.Itoa(int(a.Confidence)) + "\x00" + strings.Join(a.Tags, ",")
}

func (b *builder) add(r Record) {
	k := attrKey(r.Attrs)
	ai, ok := b.index[k]
	if !ok {
		ai = uint32(len(b.t.attrs))
		b.t.attrs = append(b.t.attrs, r.Attrs)
		b.index[k] = ai
	}
	b.t.count++
	switch r.Type {
	case Network:
		p, err := netip.ParsePrefix(r.Value)
		if err != nil {
			return
		}
		lo := toU128(p.Addr())
		width := 128
		if p.Addr().Is4() {
			width = 32
		}
		hi := lo.lastOf(width - p.Bits())
		if width == 32 {
			b.t.v4 = append(b.t.v4, r4{uint32(lo.lo), uint32(hi.lo), ai})
		} else {
			b.t.v6 = append(b.t.v6, r6{lo, hi, ai})
		}
	case Domain:
		b.t.domains[r.Value] = ai
	case URL:
		b.t.urls[r.Value] = ai
	case SHA256:
		b.t.hashes[r.Value] = ai
	case ASNum:
		if b.t.netTypes == nil {
			b.t.netTypes = map[uint32]string{}
		}
		b.t.netTypes[r.ASN] = r.Extra["info_type"]
	}
}

func (b *builder) done() *table {
	t := b.t
	sort.Slice(t.v4, func(i, j int) bool { return t.v4[i].lo < t.v4[j].lo })
	sort.Slice(t.v6, func(i, j int) bool { return t.v6[i].lo.less(t.v6[j].lo) })
	t.v4max = make([]uint32, len(t.v4))
	for i, r := range t.v4 {
		t.v4max[i] = r.hi
		if i > 0 && t.v4max[i-1] > r.hi {
			t.v4max[i] = t.v4max[i-1]
		}
	}
	t.v6max = make([]u128, len(t.v6))
	for i, r := range t.v6 {
		t.v6max[i] = r.hi
		if i > 0 && r.hi.less(t.v6max[i-1]) {
			t.v6max[i] = t.v6max[i-1]
		}
	}
	return t
}

// match calls fn with the facets of every range of t that holds a.
func (t *table) match(a netip.Addr, fn func(Attrs)) {
	a = a.Unmap()
	v := toU128(a)
	if a.Is4() {
		x := uint32(v.lo)
		i := sort.Search(len(t.v4), func(i int) bool { return t.v4[i].lo > x }) - 1
		for ; i >= 0 && t.v4max[i] >= x; i-- {
			if t.v4[i].hi >= x {
				fn(t.attrs[t.v4[i].a])
			}
		}
		return
	}
	i := sort.Search(len(t.v6), func(i int) bool { return v.less(t.v6[i].lo) }) - 1
	for ; i >= 0 && !t.v6max[i].less(v); i-- {
		if !t.v6[i].hi.less(v) {
			fn(t.attrs[t.v6[i].a])
		}
	}
}

// Index is an immutable view of every source's records.
type Index struct {
	tables []*table // by priority, then name
	// enrich answers country and AS once the reference tables are only
	// stubs (ADR 0032, E4: one resident copy of the reference data).
	enrich *Enrichment
}

// stub is a reference table whose ranges live only in the enrichment.
func (t *table) stub() bool {
	return (t.kind == KindGeo || t.kind == KindASN) && t.v4 == nil && t.v6 == nil && t.count > 0
}

func newIndex(tables []*table) *Index {
	ts := slices.Clone(tables)
	sort.Slice(ts, func(i, j int) bool {
		if ts[i].priority != ts[j].priority {
			return ts[i].priority < ts[j].priority
		}
		return ts[i].name < ts[j].name
	})
	return &Index{tables: ts}
}

// Threat is a hostile record that matched.
type Threat struct {
	Source     string   `json:"source"`
	Category   Category `json:"category"`
	Confidence uint8    `json:"confidence,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

// Info is everything known about an address or a name.
type Info struct {
	Country  string   `json:"country,omitempty"`
	ASN      uint32   `json:"asn,omitempty"`
	Org      string   `json:"org,omitempty"`
	Services []string `json:"services,omitempty"`
	Region   string   `json:"region,omitempty"`
	Threats  []Threat `json:"threats,omitempty"`
}

// Empty reports whether nothing is known.
func (i Info) Empty() bool {
	return i.Country == "" && i.ASN == 0 && len(i.Services) == 0 && len(i.Threats) == 0
}

func (i *Info) merge(source string, a Attrs) {
	if i.Country == "" {
		i.Country = a.Country
	}
	if i.ASN == 0 && a.ASN != 0 {
		i.ASN, i.Org = a.ASN, a.Org
	}
	if i.Org == "" {
		i.Org = a.Org
	}
	if a.Service != "" && !slices.Contains(i.Services, a.Service) {
		i.Services = append(i.Services, a.Service)
		if i.Region == "" {
			i.Region = a.Region
		}
	}
	if a.Category != "" {
		i.Threats = append(i.Threats, Threat{Source: source, Category: a.Category, Confidence: a.Confidence, Tags: a.Tags})
	}
}

// Lookup tells what the sources know about an address. Where sources
// disagree on a country or an AS, the one with the lower priority wins.
func (x *Index) Lookup(a netip.Addr) Info {
	var info Info
	if x == nil || !a.IsValid() {
		return info
	}
	if x.enrich != nil {
		// The reference data, merged by priority.
		en := x.enrich.Lookup(a)
		info.Country = en.Country
		if en.AS != nil {
			info.ASN, info.Org = en.AS.ASN, en.AS.Org
		}
	}
	for _, t := range x.tables {
		t.match(a, func(at Attrs) { info.merge(t.name, at) })
	}
	return info
}

// LookupDomain tells what the sources know about a DNS name: records of
// the name and of the domains above it.
func (x *Index) LookupDomain(name string) Info {
	var info Info
	d, ok := NormalizeDomain(name)
	if x == nil || !ok {
		return info
	}
	for _, t := range x.tables {
		if len(t.domains) == 0 {
			continue
		}
		for n := d; ; {
			if ai, ok := t.domains[n]; ok {
				info.merge(t.name, t.attrs[ai])
			}
			_, rest, found := strings.Cut(n, ".")
			if !found || !strings.Contains(rest, ".") {
				break
			}
			n = rest
		}
	}
	return info
}

// Filter selects records by their facets. Empty fields match anything;
// Service matches the service and everything below it (aws matches
// aws/s3).
type Filter struct {
	Sources       []string // source names
	Country       string
	ASN           uint32
	Service       string
	Region        string
	Category      Category
	MinConfidence uint8
}

func (f Filter) matches(t *table, a Attrs) bool {
	// A source by its ID (source:<uuid>, ADR 0008) or, as written before,
	// its name.
	if len(f.Sources) > 0 && !slices.Contains(f.Sources, t.id) && !slices.Contains(f.Sources, t.name) {
		return false
	}
	if f.Country != "" && !strings.EqualFold(a.Country, f.Country) {
		return false
	}
	if f.ASN != 0 && a.ASN != f.ASN {
		return false
	}
	if f.Service != "" && a.Service != f.Service && !strings.HasPrefix(a.Service, f.Service+"/") {
		return false
	}
	if f.Region != "" && !strings.EqualFold(a.Region, f.Region) {
		return false
	}
	if f.Category != "" && a.Category != f.Category {
		return false
	}
	if f.MinConfidence > 0 && a.Confidence != 0 && a.Confidence < f.MinConfidence {
		return false
	}
	return true
}

// Networks returns the networks of the records any filter selects.
func (x *Index) Networks(filters []Filter) []netip.Prefix {
	if x == nil {
		return nil
	}
	var out []netip.Prefix
	if x.enrich != nil {
		out = append(out, x.enrich.Networks(filters, x.tables)...)
	}
	for _, t := range x.tables {
		if t.stub() {
			continue // in the enrichment
		}
		ok := make([]bool, len(t.attrs))
		any := false
		for i, a := range t.attrs {
			for _, f := range filters {
				if f.matches(t, a) {
					ok[i], any = true, true
					break
				}
			}
		}
		if !any {
			continue
		}
		for _, r := range t.v4 {
			if ok[r.a] {
				out = append(out, RangePrefixes(fromU128(u128{0, uint64(r.lo)}, true), fromU128(u128{0, uint64(r.hi)}, true))...)
			}
		}
		for _, r := range t.v6 {
			if ok[r.a] {
				out = append(out, RangePrefixes(fromU128(r.lo, false), fromU128(r.hi, false))...)
			}
		}
	}
	return out
}

// Domains returns the domains of the records any filter selects, sorted.
func (x *Index) Domains(filters []Filter) []string {
	if x == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, t := range x.tables {
		for d, ai := range t.domains {
			for _, f := range filters {
				if f.matches(t, t.attrs[ai]) {
					seen[d] = true
					break
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}

// IndexOf builds an index from records by source name, for tests and
// tools; the records are normalized first and those that are not valid
// left out.
func IndexOf(sources map[string][]Record) *Index {
	var ts []*table
	for name, recs := range sources {
		// The kind, as the records tell: threats, services, AS, countries.
		var kind Kind
		for _, r := range recs {
			switch {
			case r.Category != "":
				kind = KindThreat
			case r.Service != "" && kind != KindThreat:
				kind = KindService
			case r.ASN != 0 && kind == "":
				kind = KindASN
			case r.Country != "" && kind == "":
				kind = KindGeo
			}
		}
		b := newBuilder(name, name, kind, 0)
		for _, r := range recs {
			if r.Normalize() == nil {
				b.add(r)
			}
		}
		ts = append(ts, b.done())
	}
	return newIndex(ts)
}

// HasKind reports whether any source of that kind has records.
func (x *Index) HasKind(k Kind) bool {
	if x == nil {
		return false
	}
	for _, t := range x.tables {
		if t.kind == k && t.count > 0 {
			return true
		}
	}
	return false
}
