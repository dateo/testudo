package intel

import (
	"context"
	"net/netip"
	"runtime"
	"strings"
	"testing"
	"time"
)

func tableOf(id string, kind Kind, priority int, recs ...Record) *table {
	b := newBuilder(id, id, kind, priority)
	for _, r := range recs {
		if err := r.Normalize(); err != nil {
			panic(err)
		}
		b.add(r)
	}
	return b.done()
}

func ref(v string, a Attrs) Record { return Record{Type: Network, Value: v, Attrs: a} }

// The sources are painted in priority order (the first wins where they
// overlap), country and AS come from different sources, and the
// aggregates count per country and AS with network kinds (E4, E5).
func TestEnrichment(t *testing.T) {
	geo := tableOf("dbip", KindGeo, 10,
		ref("192.0.2.0/24", Attrs{Country: "DE"}), ref("198.51.100.0/24", Attrs{Country: "NL"}), ref("2001:db8::/32", Attrs{Country: "DE"}))
	geo2 := tableOf("other", KindGeo, 20, ref("192.0.2.0/23", Attrs{Country: "FR"}))
	asn := tableOf("iptoasn", KindASN, 10,
		ref("192.0.2.0/25", Attrs{ASN: 3320, Org: "DTAG", Country: "DE"}), ref("192.0.2.128/25", Attrs{ASN: 24940, Org: "Hetzner", Country: "DE"}))
	mmdb := tableOf("licensed", KindGeo, 30, ref("198.51.100.0/25", Attrs{Country: "NL", Tags: []string{"hosting"}}))
	x := newIndex([]*table{asn, geo2, geo, mmdb})
	e := BuildEnrichment(x, map[uint32]ASInfo{3320: {Kind: KindAccess, KindBy: "peeringdb"}, 24940: {Kind: KindHosting, KindBy: "curated list"}}, time.Now())
	e.SetUpdated(map[string]time.Time{"dbip": time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)})

	got := e.Lookup(netip.MustParseAddr("192.0.2.200"))
	if got.Country != "DE" || got.CountryBy.Name != "dbip" || got.CountryBy.Updated.IsZero() || got.AS.ASN != 24940 ||
		got.ASBy.Name != "iptoasn" || got.NetKind != KindHosting || got.Prefix != "192.0.2.128/25" || got.Size != 128 {
		t.Errorf("192.0.2.200: %+v", got)
	}
	// Where only the second geo source knows: FR.
	if got := e.Lookup(netip.MustParseAddr("192.0.3.1")); got.Country != "FR" || got.AS != nil {
		t.Errorf("192.0.3.1: %+v", got)
	}
	// The licensed database's hosting flag refines an address of no known AS.
	if got := e.Lookup(netip.MustParseAddr("198.51.100.1")); got.NetKind != KindHosting || got.Country != "NL" {
		t.Errorf("198.51.100.1: %+v", got)
	}
	if got := e.Lookup(netip.MustParseAddr("2001:db8::1")); got.Country != "DE" {
		t.Errorf("v6: %+v", got)
	}
	if got := e.Lookup(netip.MustParseAddr("203.0.113.1")); got.Country != "" || got.NetKind != KindUnknown {
		t.Errorf("nothing: %+v", got)
	}
	de := e.Countries["DE"]
	if de.V4 != 256 || de.V6 == 0 || de.Kinds[KindAccess] != 128 || de.Kinds[KindHosting] != 128 || len(de.TopAS) != 2 || de.TopAS[0].Org == "" {
		t.Errorf("DE: %+v", de)
	}
	if fr := e.Countries["FR"]; fr.V4 != 256 {
		t.Errorf("FR: %+v", fr)
	}
	if h := e.ASes[24940]; h.V4 != 128 || h.AS.Kind != KindHosting {
		t.Errorf("AS24940: %+v", h)
	}
}

// The budget (Q5): 2.2 million ranges stay under 64 MiB resident and a
// lookup takes under 5 µs.
func TestEnrichmentBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("scale test")
	}
	const n4, n6 = 1_500_000, 700_000
	geo := &table{id: "g", name: "g", kind: KindGeo}
	asn := &table{id: "a", name: "a", kind: KindASN}
	ccs := []string{"DE", "FR", "US", "NL", "GB", "JP", "BR", "IN"}
	for i, c := range ccs {
		geo.attrs = append(geo.attrs, Attrs{Country: c})
		_ = i
	}
	for i := 0; i < 5000; i++ {
		asn.attrs = append(asn.attrs, Attrs{ASN: uint32(64512 + i), Org: "Org"})
	}
	for i := 0; i < n4; i++ {
		lo := uint32(16<<24) + uint32(i)*256
		geo.v4 = append(geo.v4, r4{lo, lo + 255, uint32(i % len(ccs))})
		asn.v4 = append(asn.v4, r4{lo, lo + 255, uint32(i % 5000)})
	}
	for i := 0; i < n6; i++ {
		lo := u128{0x2001_0000_0000_0000 + uint64(i)<<16, 0}
		hi := u128{lo.hi | 0xffff, ^uint64(0)}
		geo.v6 = append(geo.v6, r6{lo, hi, uint32(i % len(ccs))})
	}
	for _, tb := range []*table{geo, asn} {
		tb.v4max = make([]uint32, len(tb.v4))
		tb.v6max = make([]u128, len(tb.v6))
	}
	x := newIndex([]*table{geo, asn})
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	e := BuildEnrichment(x, nil, time.Now())
	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	resident := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if e.Ranges() < n4+n6 || resident > 64<<20 {
		t.Errorf("%d ranges in %d MiB", e.Ranges(), resident>>20)
	}
	a := netip.MustParseAddr("16.10.20.30")
	start := time.Now()
	const lookups = 200_000
	for i := 0; i < lookups; i++ {
		if e.Lookup(a).Country == "" {
			t.Fatal("no country")
		}
	}
	if per := time.Since(start) / lookups; per > 5*time.Microsecond {
		t.Errorf("a lookup takes %v", per)
	}
	t.Logf("%d ranges, %d MiB, %v per lookup", e.Ranges(), resident>>20, time.Since(start)/lookups)
	runtime.KeepAlive(x)
}

// Network kinds: PeeringDB's type, corrected by the curated hosting list
// and the cloud providers' AS numbers; a type with no kind stays unknown.
func TestNetKinds(t *testing.T) {
	recs := parse(t, "peeringdb-net", "peeringdb.json")
	if len(recs) != 5 || recs[0].ASN != 3320 || recs[0].Extra["info_type"] != "NSP" || recs[3].Extra["info_type"] != "Educational/Research" {
		t.Fatalf("records: %+v", recs)
	}
	x := newIndex([]*table{tableOf("peeringdb", KindNetwork, 0, recs...)})
	k := x.NetKinds()
	for asn, want := range map[uint32]NetKind{3320: KindAccess, 24940: KindHosting, 16509: KindCloud, 64500: KindEducation} {
		if k[asn].Kind != want {
			t.Errorf("AS%d: %+v, want %s", asn, k[asn], want)
		}
	}
	if _, ok := k[64501]; ok {
		t.Errorf("a route server has no kind: %+v", k[64501])
	}
	if !strings.Contains(k[24940].KindBy, "curated") || !strings.Contains(k[3320].KindBy, "peeringdb: NSP") {
		t.Errorf("by: %+v %+v", k[24940], k[3320])
	}
}

// The store builds the enrichment after a reference source changes.
func TestStoreBuildsTheEnrichment(t *testing.T) {
	s := NewStore(t.TempDir())
	src := Source{ID: "geo", Name: "geo", Importer: "dbip-country-csv", Transport: "local", Entries: []string{"192.0.2.0,192.0.2.255,DE"}}
	s.Sync(context.Background(), []Source{src})
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if e := s.Enrichment(); e != nil && e.Lookup(netip.MustParseAddr("192.0.2.1")).Country == "DE" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no enrichment: %+v", s.Enrichment())
}

// Once built, the enrichment is the one resident copy of the reference
// data: the tables are stubs, lookups and country lists still answer, and
// an update's history still compares against the version before.
func TestReferenceTablesBecomeStubs(t *testing.T) {
	s := NewStore(t.TempDir())
	var got []Update
	s.OnUpdate = func(u Update) { got = append(got, u) }
	src := Source{ID: "geo", Name: "geo", Importer: "dbip-country-csv", Transport: "local",
		Entries: []string{"192.0.2.0,192.0.2.255,DE", "198.51.100.0,198.51.100.255,NL"}}
	wait := func(cond func() bool) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if cond() {
				return
			}
		}
		t.Fatal("not in time")
	}
	s.Sync(context.Background(), []Source{src})
	wait(func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.tables["geo"].stub() && s.Index().enrich != nil
	})
	x := s.Index()
	if c := x.Lookup(netip.MustParseAddr("192.0.2.9")).Country; c != "DE" {
		t.Errorf("lookup through the enrichment: %q", c)
	}
	nets := x.Networks([]Filter{{Country: "NL"}})
	if len(nets) != 1 || nets[0].String() != "198.51.100.0/24" {
		t.Errorf("networks of NL: %v", nets)
	}
	if n := x.Networks([]Filter{{Country: "NL", Sources: []string{"other"}}}); len(n) != 0 {
		t.Errorf("another source's NL: %v", n)
	}
	if !x.HasKind(KindGeo) {
		t.Error("a stub still says what the node has")
	}
	// An update compares with the version on disk.
	src.Entries = []string{"192.0.2.0,192.0.2.255,FR", "198.51.100.0,198.51.100.255,NL"}
	s.mu.Lock()
	st := s.status["geo"]
	st.Next = st.Checked
	s.status["geo"] = st
	s.mu.Unlock()
	s.Sync(context.Background(), []Source{src})
	last := got[len(got)-1]
	if last.Result != ResultApplied || len(last.Moves) != 1 || last.Moves[0].From != "country:DE" || last.Moves[0].To != "country:FR" {
		t.Fatalf("history: %+v", last)
	}
	wait(func() bool { return s.Index().Lookup(netip.MustParseAddr("192.0.2.9")).Country == "FR" })
}

func TestEntriesAndRanges(t *testing.T) {
	s := NewStore(t.TempDir())
	src := Source{ID: "l", Name: "l", Importer: "addresses", Transport: "local", Defaults: Attrs{Category: "attacker"},
		Entries: []string{"192.0.2.1", "192.0.2.2", "198.51.100.7", "2001:db8::1"}}
	s.Sync(context.Background(), []Source{src})
	p, err := s.Entries("l", "192.0.2", "", 0, 1)
	if err != nil || p.Total != 2 || len(p.Entries) != 1 || p.Next != 1 {
		t.Fatalf("page: %+v %v", p, err)
	}
	if p, _ := s.Entries("l", "", Network, 3, 10); p.Total != 4 || len(p.Entries) != 1 || p.Next != -1 {
		t.Errorf("last page: %+v", p)
	}
	geo := tableOf("g", KindGeo, 0, ref("192.0.2.0/24", Attrs{Country: "DE"}), ref("198.51.100.0/24", Attrs{Country: "DE"}), ref("203.0.113.0/24", Attrs{Country: "FR"}))
	e := BuildEnrichment(newIndex([]*table{geo}), nil, time.Now())
	got, total, next := e.RangesOf("DE", 0, 0, 1)
	if total != 2 || len(got) != 1 || got[0] != "192.0.2.0/24" || next != 1 {
		t.Errorf("ranges: %v %d %d", got, total, next)
	}
}

func TestKindNetworks(t *testing.T) {
	asn := tableOf("a", KindASN, 0, ref("192.0.2.0/24", Attrs{ASN: 24940}), ref("198.51.100.0/24", Attrs{ASN: 3320}))
	geo := tableOf("g", KindGeo, 0, ref("203.0.113.0/24", Attrs{Country: "DE", Tags: []string{"hosting"}}))
	e := BuildEnrichment(newIndex([]*table{asn, geo}), map[uint32]ASInfo{24940: {Kind: KindHosting}, 3320: {Kind: KindAccess}}, time.Now())
	got := e.KindNetworks(KindHosting)
	if len(got) != 2 || got[0].String() != "192.0.2.0/24" || got[1].String() != "203.0.113.0/24" {
		t.Errorf("hosting: %v", got)
	}
	if got := e.KindNetworks(KindAccess); len(got) != 1 {
		t.Errorf("access: %v", got)
	}
}
