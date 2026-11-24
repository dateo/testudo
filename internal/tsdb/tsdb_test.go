package tsdb

import (
	"errors"
	"math"
	"os"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)

func open(t *testing.T, dir string, now *time.Time, max int) *DB {
	t.Helper()
	db, err := Open(Options{Dir: dir, MaxSeries: max, Now: func() time.Time { return *now }})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-3 }

func TestMinuteBucketsAverageAndMax(t *testing.T) {
	now := t0.Add(time.Hour)
	db := open(t, t.TempDir(), &now, 0)
	eth := Labels{"iface": "eth0"}
	// Two values in the 10:00 minute, one in 10:01.
	for _, s := range []struct {
		at time.Duration
		v  float64
	}{{0, 10}, {30 * time.Second, 30}, {time.Minute, 5}} {
		if err := db.Record(t0.Add(s.at), Sample{Name: "rx", Labels: eth, Value: s.v}); err != nil {
			t.Fatal(err)
		}
	}
	lines, step, err := db.Query("rx", nil, t0, t0.Add(2*time.Minute), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if step != time.Minute || len(lines) != 1 || len(lines[0].Points) != 2 {
		t.Fatalf("step %v lines %+v", step, lines)
	}
	p := lines[0].Points
	if !p[0].T.Equal(t0) || !near(p[0].Avg, 20) || !near(p[0].Max, 30) || !near(p[1].Avg, 5) {
		t.Fatalf("points %+v", p)
	}
}

func TestCoarserStepWeightsByCount(t *testing.T) {
	now := t0.Add(time.Hour)
	db := open(t, t.TempDir(), &now, 0)
	// 10:00 has three values of 10, 10:01 one value of 50: the 5-minute
	// point is (30+50)/4 = 20, not the mean of the minute averages (30).
	for i := range 3 {
		db.Record(t0.Add(time.Duration(i)*10*time.Second), Sample{Name: "x", Value: 10})
	}
	db.Record(t0.Add(time.Minute), Sample{Name: "x", Value: 50})
	lines, step, _ := db.Query("x", nil, t0, t0.Add(10*time.Minute), 5*time.Minute)
	if step != 5*time.Minute || len(lines[0].Points) != 1 || !near(lines[0].Points[0].Avg, 20) || !near(lines[0].Points[0].Max, 50) {
		t.Fatalf("step %v points %+v", step, lines[0].Points)
	}
}

func TestOldRangeReadsTheCoarserTier(t *testing.T) {
	now := t0
	db := open(t, t.TempDir(), &now, 0)
	db.Record(t0, Sample{Name: "x", Value: 7})
	// Three days later the minute ring no longer holds 10:00; the
	// 5-minute ring does.
	now = t0.Add(72 * time.Hour)
	tier, step := db.TierFor(t0, t0.Add(time.Hour), time.Minute)
	if tier != 1 || step != 5*time.Minute {
		t.Fatalf("tier %d step %v", tier, step)
	}
	lines, _, _ := db.Query("x", nil, t0, t0.Add(time.Hour), time.Minute)
	if len(lines) != 1 || len(lines[0].Points) != 1 || !near(lines[0].Points[0].Avg, 7) {
		t.Fatalf("%+v", lines)
	}
	// Two months later only the hour ring has it.
	now = t0.Add(60 * 24 * time.Hour)
	if tier, _ := db.TierFor(t0, t0.Add(time.Hour), time.Minute); tier != 2 {
		t.Fatalf("tier %d", tier)
	}
	lines, _, _ = db.Query("x", nil, t0, t0.Add(time.Hour), time.Minute)
	if len(lines[0].Points) != 1 {
		t.Fatalf("%+v", lines)
	}
}

func TestRingWrapLeavesNoStaleValues(t *testing.T) {
	now := t0
	db := open(t, t.TempDir(), &now, 0)
	db.Record(t0, Sample{Name: "x", Value: 1})
	// Exactly one ring later the same slot is reused; asking for the old
	// minute must not answer the new value.
	later := t0.Add(48 * time.Hour)
	db.Record(later, Sample{Name: "x", Value: 99})
	now = later
	lines, _, _ := db.Query("x", nil, t0.Add(-time.Minute), t0.Add(time.Minute), time.Minute)
	for _, l := range lines {
		for _, p := range l.Points {
			if p.Avg == 99 {
				t.Fatalf("stale slot answered: %+v", p)
			}
		}
	}
}

func TestRestartContinuesTheBucket(t *testing.T) {
	dir := t.TempDir()
	now := t0.Add(time.Hour)
	db := open(t, dir, &now, 0)
	db.Record(t0, Sample{Name: "x", Labels: Labels{"site": "fra"}, Value: 10})
	db2 := open(t, dir, &now, 0)
	db2.Record(t0.Add(20*time.Second), Sample{Name: "x", Labels: Labels{"site": "fra"}, Value: 30})
	lines, _, _ := db2.Query("x", Labels{"site": "fra"}, t0, t0.Add(time.Minute), time.Minute)
	if len(lines) != 1 || !near(lines[0].Points[0].Avg, 20) || !near(lines[0].Points[0].Max, 30) {
		t.Fatalf("%+v", lines)
	}
	if n, _ := db2.Stats(); n != 1 {
		t.Fatalf("series after restart: %d", n)
	}
}

func TestCapRefusesNewSeriesAndKeepsOld(t *testing.T) {
	now := t0
	db := open(t, t.TempDir(), &now, 2)
	db.Record(t0, Sample{Name: "a", Value: 1}, Sample{Name: "b", Value: 1})
	if err := db.Record(t0, Sample{Name: "c", Value: 1}, Sample{Name: "a", Value: 3}); err != nil {
		t.Fatal(err)
	}
	if n, refused := db.Stats(); n != 2 || refused != 1 {
		t.Fatalf("series %d refused %d", n, refused)
	}
	if _, err := db.get("d", nil, true); !errors.Is(err, ErrFull) {
		t.Fatalf("want ErrFull, got %v", err)
	}
	lines, _, _ := db.Query("a", nil, t0, t0.Add(time.Minute), time.Minute)
	if !near(lines[0].Points[0].Avg, 2) {
		t.Fatalf("%+v", lines)
	}
}

func TestLongRangeIsCappedAtMaxPoints(t *testing.T) {
	now := t0.Add(24 * time.Hour)
	db := open(t, t.TempDir(), &now, 0)
	for m := range 24 * 60 {
		db.Record(t0.Add(time.Duration(m)*time.Minute), Sample{Name: "x", Value: float64(m)})
	}
	lines, step, _ := db.Query("x", nil, t0, t0.Add(24*time.Hour), time.Minute)
	if len(lines[0].Points) > MaxPoints || step != 2*time.Minute {
		t.Fatalf("points %d step %v", len(lines[0].Points), step)
	}
}

func TestLabelsSelectSeries(t *testing.T) {
	now := t0.Add(time.Hour)
	db := open(t, t.TempDir(), &now, 0)
	db.Record(t0, Sample{Name: "rx", Labels: Labels{"iface": "eth0", "site": "fra"}, Value: 1},
		Sample{Name: "rx", Labels: Labels{"iface": "eth1", "site": "fra"}, Value: 2},
		Sample{Name: "rx", Labels: Labels{"iface": "eth0", "site": "muc"}, Value: 3})
	lines, _, _ := db.Query("rx", Labels{"site": "fra"}, t0, t0.Add(time.Minute), time.Minute)
	if len(lines) != 2 {
		t.Fatalf("%+v", lines)
	}
	if len(db.Names()["rx"]) != 3 {
		t.Fatalf("names %+v", db.Names())
	}
}

func TestFilesHaveFixedSize(t *testing.T) {
	now := t0
	dir := t.TempDir()
	db := open(t, dir, &now, 0)
	db.Record(t0, Sample{Name: "x", Value: 1})
	db.Record(t0.Add(300*24*time.Hour), Sample{Name: "x", Value: 1})
	for _, s := range db.byKey {
		fi, err := os.Stat(db.path(s))
		if err != nil || fi.Size() != db.fileSize() {
			t.Fatalf("size %v %v", fi.Size(), err)
		}
	}
}

func TestNaNIsSkipped(t *testing.T) {
	now := t0
	db := open(t, t.TempDir(), &now, 0)
	if err := db.Record(t0, Sample{Name: "x", Value: math.NaN()}); err != nil {
		t.Fatal(err)
	}
	if n, _ := db.Stats(); n != 0 {
		t.Fatalf("NaN made a series")
	}
}

func TestImportFillsEveryTier(t *testing.T) {
	now := t0.Add(10 * 24 * time.Hour)
	db := open(t, t.TempDir(), &now, 0)
	var vals []Value
	for m := range 3 * 24 * 60 {
		vals = append(vals, Value{T: t0.Add(time.Duration(m) * time.Minute), V: 4})
	}
	if err := db.Import("x", Labels{"iface": "eth0"}, vals); err != nil {
		t.Fatal(err)
	}
	// Ten days on, the minute ring no longer reaches back; the 5-minute
	// ring holds all three days.
	lines, step, _ := db.Query("x", nil, t0, t0.Add(72*time.Hour), time.Hour)
	if step != time.Hour || len(lines) != 1 || len(lines[0].Points) != 72 || !near(lines[0].Points[0].Avg, 4) {
		t.Fatalf("step %v points %d", step, len(lines[0].Points))
	}
}

// TestOwnTiers: a store made with its own tiers (the port traffic of the
// network devices: 5 minutes for 7 days, an hour for 90 days) sizes its
// files and answers queries by them.
func TestOwnTiers(t *testing.T) {
	now := t0
	tiers := []Tier{{Name: "5m", Step: 5 * time.Minute, Slots: 7 * 24 * 12}, {Name: "1h", Step: time.Hour, Slots: 90 * 24}}
	db, err := Open(Options{Dir: t.TempDir(), Now: func() time.Time { return now }, Tiers: tiers})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 24; i++ {
		db.Record(t0.Add(time.Duration(i)*5*time.Minute), Sample{Name: "port_in_bps", Labels: Labels{"port": "1"}, Value: float64(i)})
	}
	now = t0.Add(2 * time.Hour)
	for _, s := range db.byKey {
		fi, err := os.Stat(db.path(s))
		if err != nil || fi.Size() != (7*24*12+90*24)*slotSize {
			t.Fatalf("size %v %v", fi.Size(), err)
		}
	}
	lines, step, err := db.Query("port_in_bps", nil, t0, now, 0)
	if err != nil || step != 5*time.Minute || len(lines) != 1 || len(lines[0].Points) != 24 {
		t.Fatalf("query: step %v, %d lines, %v", step, len(lines), err)
	}
	if tier, _ := db.TierFor(t0.Add(-30*24*time.Hour), now, 0); tier != 1 {
		t.Errorf("30 days back reads tier %d, want the hourly one", tier)
	}
}
