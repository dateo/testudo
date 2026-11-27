package engine

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/storage"
)

func TestRPZApplied(t *testing.T) {
	line := "[1764224000] unbound[812:0] info: rpz: applied [testudo-block] bad.example. nxdomain 10.0.0.5@53213 bad.example. A IN\n"
	if n, ok := rpzApplied(line); !ok || n != "bad.example" {
		t.Errorf("%q %v", n, ok)
	}
	if _, ok := rpzApplied("info: rpz: applied [other-zone] x.example. nxdomain"); ok {
		t.Error("another zone's policy counted")
	}
}

// Every list an address is on counts, with its category, country and AS.
func TestMatchKeys(t *testing.T) {
	info := intel.Info{Country: "NL", Threats: []intel.Threat{{Source: "drop", Category: "attacker"}, {Source: "feodo", Category: "c2"}, {Source: "unknown", Category: "c2"}}}
	en := intel.Enriched{Country: "DE", AS: &intel.ASInfo{ASN: 3320}}
	got := matchKeys(info, en, map[string]string{"drop": "id-1", "feodo": "id-2"})
	want := []string{"source:id-1", "category:attacker", "source:id-2", "category:c2", "country:DE", "as:3320"}
	if !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

// The RPZ log is followed from its end, a rotated log from its start, and
// counts land on the day they happened.
func TestReadRPZAndCount(t *testing.T) {
	e := &Engine{}
	path := filepath.Join(t.TempDir(), "unbound.log")
	_ = os.WriteFile(path, []byte("old line\n"), 0o600)
	off := e.readRPZ(path, -1)
	if off != int64(len("old line\n")) {
		t.Fatalf("first read starts at the end: %d", off)
	}
	e.count([]string{"category:c2"}, matchDNS, time.Date(2026, 11, 27, 23, 0, 0, 0, time.UTC), func(m *storage.ExtMatch) { m.DNSBlocked++ })
	e.count([]string{"category:c2"}, matchDNS, time.Date(2026, 11, 28, 1, 0, 0, 0, time.UTC), func(m *storage.ExtMatch) { m.DNSBlocked++ })
	if len(e.extMatch.counts) != 2 {
		t.Errorf("two days, two counts: %v", e.extMatch.counts)
	}
	_ = os.WriteFile(path, []byte(""), 0o600)
	if off := e.readRPZ(path, off); off != 0 {
		t.Errorf("a rotated log is read from its start: %d", off)
	}
}
