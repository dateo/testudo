package anomaly

import (
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/tsdb"
)

func TestCorrelateRanksByOverlap(t *testing.T) {
	t0 := time.Date(2026, 11, 23, 14, 2, 0, 0, time.UTC)
	a := Anomaly{Start: t0, Area: "firewall", Labels: tsdb.Labels{"zone": "wan"}}
	recs := []ChangeRec{
		{Index: 126, Actor: "anna", At: t0.Add(-40 * time.Minute), Objects: []Obj{{Kind: "filter_rule", ID: "r1", Name: "web"}}},
		{Index: 127, Actor: "ben", At: t0.Add(-10 * time.Minute), Objects: []Obj{{Kind: "host", ID: "h1", Name: "printer"}}},
		{Index: 128, Actor: "m.koch", At: t0.Add(-3 * time.Minute), Note: "rule 12 narrowed",
			Objects: []Obj{{Kind: "filter_rule", ID: "r12", Name: "geo-block", Text: `{"source_zone":"wan"}`}}},
		{Index: 129, Actor: "ben", At: t0.Add(time.Minute), Objects: []Obj{{Kind: "filter_rule", ID: "r12", Name: "geo-block"}}},
	}
	got := Correlate(a, recs, 0, nil)
	// 126 is too early, 129 after the start; 127 (a host) shares only the
	// area with a firewall anomaly, which is enough; 128 names its zone.
	if len(got) != 2 {
		t.Fatalf("%d candidates, want 2: %+v", len(got), got)
	}
	if got[0].Index != 128 || got[0].Score <= got[1].Score || len(got[0].Overlap) == 0 {
		t.Fatalf("ranking %+v", got)
	}
	// 129 changed rule 12 again after 128: rolling 128 back is not just 128.
	if got[0].Latest {
		t.Fatal("128 is not the latest change of its rule")
	}
	if !got[1].Latest {
		t.Fatal("127 is the latest change of its host")
	}
	if c := Correlate(a, recs, 0, map[int64]bool{128: true}); len(c) != 1 || c[0].Index != 127 {
		t.Fatalf("a set-aside cause came back: %+v", c)
	}
	// An alert group about something else (area logs) has no likely cause
	// in a change that only happened at the same time.
	if c := Correlate(Anomaly{Start: t0, Area: "logs"}, recs, 0, nil); len(c) != 0 {
		t.Fatalf("time alone made a cause: %+v", c)
	}
}
