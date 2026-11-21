package intel

import (
	"encoding/binary"
	"net/netip"
	"os"
	"runtime"
	"testing"
	"time"
)

// TestIndexAtScale: a country database's worth of ranges builds quickly,
// stays small and answers lookups fast.
func TestIndexAtScale(t *testing.T) {
	n := 200000
	if os.Getenv("TESTUDO_SCALE") != "" {
		n = 2000000
	}
	countries := []string{"DE", "US", "FR", "JP", "BR", "NL", "GB", "CN", "IN", "AU"}
	var before runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	b := newBuilder("geo", "geo", KindGeo, 0)
	for i := 0; i < n; i++ {
		var a [4]byte
		binary.BigEndian.PutUint32(a[:], uint32(i)<<11) // /21 blocks, disjoint
		b.add(Record{Type: Network, Value: netip.PrefixFrom(netip.AddrFrom4(a), 21).String(), Attrs: Attrs{Country: countries[i%len(countries)]}})
	}
	x := newIndex([]*table{b.done()})
	built := time.Since(start)
	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	held := int64(after.HeapAlloc) - int64(before.HeapAlloc)

	start = time.Now()
	const lookups = 1000000
	hits := 0
	for i := 0; i < lookups; i++ {
		var a [4]byte
		binary.BigEndian.PutUint32(a[:], uint32(i*2654435761)%uint32(n<<11))
		if x.Lookup(netip.AddrFrom4(a)).Country != "" {
			hits++
		}
	}
	per := time.Since(start) / lookups
	start = time.Now()
	de := x.Networks([]Filter{{Country: "DE"}})
	selected := time.Since(start)
	t.Logf("%d ranges: built in %v, %d MiB held (%d bytes a range); lookup %v; %d DE networks selected in %v",
		n, built, held>>20, held/int64(n), per, len(de), selected)
	if hits != lookups || len(de) != n/len(countries) {
		t.Errorf("hits %d, DE %d", hits, len(de))
	}
	if per > 20*time.Microsecond {
		t.Errorf("a lookup takes %v", per)
	}
	if held/int64(n) > 64 {
		t.Errorf("%d bytes a range", held/int64(n))
	}
	runtime.KeepAlive(x)
}
