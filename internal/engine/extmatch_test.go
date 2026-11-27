package engine

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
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

// Rule counters count for the one external data object a rule matches on,
// from the second reading on, unless the rule logs (its log counts it).
func TestCountRules(t *testing.T) {
	ctx := context.Background()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	one, err := s.Create(ctx, "t", &model.FilterRule{Meta: model.Meta{Name: "from-de"}, Enabled: true, Action: "drop", Protocol: "any",
		FromLocations: &model.Locations{Mode: "include", Countries: []string{"DE"}}})
	if err != nil {
		t.Fatal(err)
	}
	two, _ := s.Create(ctx, "t", &model.FilterRule{Meta: model.Meta{Name: "de-fr"}, Enabled: true, Action: "drop", Protocol: "any",
		FromLocations: &model.Locations{Mode: "include", Countries: []string{"DE", "FR"}}})
	logged, _ := s.Create(ctx, "t", &model.FilterRule{Meta: model.Meta{Name: "logged"}, Enabled: true, Action: "accept", Protocol: "any", Log: true,
		FromLocations: &model.Locations{Mode: "include", Countries: []string{"NL"}}})
	e := &Engine{}
	e.conf.store = s
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	id1, id2, id3 := one.GetMeta().ID, two.GetMeta().ID, logged.GetMeta().ID
	e.countRules(map[string]uint64{id1: 100, id2: 50, id3: 10}, now)
	e.countRules(map[string]uint64{id1: 130, id2: 80, id3: 20}, now)
	e.countRules(map[string]uint64{id1: 5, id2: 80, id3: 20}, now) // reset: 5 since
	got := map[string]int64{}
	for _, m := range e.extMatch.counts {
		got[m.Key+"/"+m.Source] += m.Blocked + m.Allowed
	}
	if got["country:DE/rule_counters"] != 35 || len(got) != 1 {
		t.Errorf("%v", got)
	}
}

// A selector is about its source, else its category, country or AS; the
// early-drop lists' growth counts for their data objects.
func TestSelectorKeysAndEarlyDrops(t *testing.T) {
	ids := map[string]string{"feodo-tracker": "id-1"}
	for entry, want := range map[string]string{
		"source:feodo-tracker": "source:id-1", "category:c2&confidence:80": "category:c2", "country:de": "country:DE",
		"asn:AS3320": "as:3320", "category:c2&source:feodo-tracker": "source:id-1", "service:aws": "",
	} {
		if got := selectorKey(entry, ids); got != want {
			t.Errorf("%s: %q, want %q", entry, got, want)
		}
	}
	e := &Engine{}
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	e.countEarlyDrops(map[string]uint64{"category:c2": 10}, now)
	e.countEarlyDrops(map[string]uint64{"category:c2": 25, "country:DE": 4}, now)
	got := map[string]int64{}
	for _, m := range e.extMatch.counts {
		got[m.Key] += m.EarlyDropped
	}
	if got["category:c2"] != 15 || got["country:DE"] != 4 {
		t.Errorf("%v", got)
	}
}
