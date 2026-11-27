package extdata

import (
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
)

// The card names the one warning that matters, the most serious first;
// a country with more than 5 % data centres warns of them.
func TestPreviewWarnings(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	e := &intel.Enrichment{Countries: map[string]*intel.Aggregate{
		"DE": {V4: 1000, Kinds: map[intel.NetKind]uint64{intel.KindHosting: 80, intel.KindCloud: 20, intel.KindAccess: 900},
			TopAS: []intel.ASShare{{ASN: 3320, Org: "DTAG", V4: 600}}},
		"IS": {V4: 1000, Kinds: map[intel.NetKind]uint64{intel.KindHosting: 10}},
	}}
	de := MakePreview(Entry{Key: "country:DE", Name: "DE", Kind: KindCountry}, e, Today{Allowed: 4}, []Use{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}}, false, now)
	if de.Warning != "data_centres" || de.HostingShare != 10 || de.BiggestAS.ASN != 3320 || de.UsedBy != 4 || len(de.UsedByNames) != 3 || de.Allowed != 4 {
		t.Errorf("DE: %+v", de)
	}
	if is := MakePreview(Entry{Key: "country:IS", Kind: KindCountry}, e, Today{}, nil, false, now); is.Warning != "" {
		t.Errorf("IS: %+v", is)
	}
	src := Entry{Key: "source:x", Kind: KindThreatList, Interval: "1h", LastGood: now.Add(-4 * time.Hour)}
	if p := MakePreview(src, nil, Today{}, nil, false, now); p.Warning != "stale" {
		t.Errorf("stale: %+v", p)
	}
	src.Result, src.Error = "failed", "HTTP 503"
	if p := MakePreview(src, nil, Today{}, nil, false, now); p.Warning != "failed" {
		t.Errorf("failed: %+v", p)
	}
	if p := MakePreview(src, nil, Today{}, nil, true, now); p.Warning != "held_back" {
		t.Errorf("held back wins: %+v", p)
	}
}
