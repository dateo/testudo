package anomaly

import (
	"math"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/tsdb"
)

// The fixtures are synthetic: a weekday-hour shaped series with noise,
// made with a fixed seed, standing in for a recorded week of a
// healthy site (no addresses, no real traffic in the repository).

var start = time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC) // a Monday

// usual is a busy-hours shape: low at night, high in the afternoon,
// quieter at weekends.
func usual(t time.Time) float64 {
	h := float64(t.Hour()) + float64(t.Minute())/60
	v := 100 + 400*math.Max(0, math.Sin((h-6)/16*math.Pi))
	if wd := t.Weekday(); wd == time.Saturday || wd == time.Sunday {
		v *= 0.4
	}
	return v
}

type world struct {
	t   *testing.T
	db  *tsdb.DB
	now time.Time
	rng *rand.Rand
}

func newWorld(t *testing.T) *world {
	w := &world{t: t, now: start, rng: rand.New(rand.NewSource(7))}
	db, err := tsdb.Open(tsdb.Options{Dir: t.TempDir(), Now: func() time.Time { return w.now }})
	if err != nil {
		t.Fatal(err)
	}
	w.db = db
	return w
}

// fill records the series every 5 minutes from..to with the usual shape
// times (1 ± noise), plus extra(t).
func (w *world) fill(name string, l tsdb.Labels, from, to time.Time, noise float64, extra func(time.Time) float64) {
	var vals []tsdb.Value
	for t := from; t.Before(to); t = t.Add(5 * time.Minute) {
		v := usual(t) * (1 + noise*(w.rng.Float64()*2-1))
		if extra != nil {
			v += extra(t)
		}
		vals = append(vals, tsdb.Value{T: t, V: v})
	}
	if err := w.db.Import(name, l, vals); err != nil {
		w.t.Fatal(err)
	}
}

func TestBandFollowsTheWeekdayHour(t *testing.T) {
	w := newWorld(t)
	w.fill("x", nil, start, start.Add(28*24*time.Hour), 0.05, nil)
	w.now = start.Add(28 * 24 * time.Hour)
	afternoon := w.now.Add(14 * time.Hour) // a Monday, 14:00
	night := w.now.Add(3 * time.Hour)
	b1, ok1, _ := BandAt(w.db, "x", nil, afternoon)
	b2, ok2, _ := BandAt(w.db, "x", nil, night)
	if !ok1 || !ok2 {
		t.Fatal("no band after four weeks")
	}
	if b1.Median < 400 || b2.Median > 150 || b1.Low > b1.Median || b1.High < b1.Median {
		t.Fatalf("afternoon %+v night %+v", b1, b2)
	}
	// The afternoon's usual value is an anomaly at night, not in the
	// afternoon.
	v := usual(afternoon)
	if Deviation(v, b1, 1) != 0 || Deviation(v, b2, 1) < DefaultThreshold {
		t.Fatalf("deviation afternoon %v night %v", Deviation(v, b1, 1), Deviation(v, b2, 1))
	}
}

func TestColdStartHasNoBand(t *testing.T) {
	w := newWorld(t)
	w.fill("x", nil, start, start.Add(10*24*time.Hour), 0.05, nil)
	w.now = start.Add(10 * 24 * time.Hour)
	if _, ok, _ := BandAt(w.db, "x", nil, w.now); ok {
		t.Fatal("a band after ten days")
	}
}

// run checks every 5 minutes from..to and answers the anomalies opened.
func run(t *testing.T, w *world, d *Detector, watch []Watch, from, to time.Time) []Anomaly {
	t.Helper()
	for w.now = from; w.now.Before(to); w.now = w.now.Add(5 * time.Minute) {
		if err := d.Check(watch); err != nil {
			t.Fatal(err)
		}
	}
	return d.List("all")
}

func TestSpikeOpensOneAnomalyAndCloses(t *testing.T) {
	w := newWorld(t)
	weekStart := start.Add(28 * 24 * time.Hour)
	spikeAt := weekStart.Add(14 * time.Hour)
	l := tsdb.Labels{"zone": "wan"}
	w.fill("drops", l, start, weekStart.Add(24*time.Hour), 0.1, func(t time.Time) float64 {
		if !t.Before(spikeAt) && t.Before(spikeAt.Add(30*time.Minute)) {
			return 40 * usual(t)
		}
		return 0
	})
	d, _ := Open(w.db, "", func() time.Time { return w.now })
	watch := []Watch{{Name: "drops", Labels: l, Noun: "Blocked packets", Unit: "/s", MinDelta: 5, Area: "firewall"}}
	got := run(t, w, d, watch, weekStart, weekStart.Add(24*time.Hour))
	if len(got) != 1 {
		t.Fatalf("%d anomalies, want 1: %+v", len(got), got)
	}
	a := got[0]
	if a.State != "closed" || a.Severity != "critical" || !strings.Contains(a.Title, "× above usual") || a.Start.Before(spikeAt) {
		t.Fatalf("%+v", a)
	}
}

func TestNoisyWeekRaisesNoStorm(t *testing.T) {
	w := newWorld(t)
	weekStart := start.Add(28 * 24 * time.Hour)
	end := weekStart.Add(7 * 24 * time.Hour)
	// A healthy throughput series with 15 % noise, and a noisy one (Wi-Fi
	// signal like) with 40 % noise and single 5-minute spikes.
	w.fill("rx", tsdb.Labels{"iface": "eth0"}, start, end, 0.15, nil)
	w.fill("signal", nil, start, end, 0.4, func(t time.Time) float64 {
		if t.Minute() == 0 && t.Hour()%5 == 0 {
			return 3 * usual(t)
		}
		return 0
	})
	d, _ := Open(w.db, "", func() time.Time { return w.now })
	watch := []Watch{
		{Name: "rx", Labels: tsdb.Labels{"iface": "eth0"}, Noun: "Traffic received on eth0", MinDelta: 10},
		{Name: "signal", Noun: "Wi-Fi signal", MinDelta: 10},
	}
	got := run(t, w, d, watch, weekStart, end)
	perDay := float64(len(got)) / 7
	if perDay > 3 {
		t.Fatalf("%.1f anomalies a day on a healthy week: %+v", perDay, got)
	}
	for _, a := range got {
		if a.Series == "signal" {
			t.Fatalf("the noisy series opened: %+v", a)
		}
	}
}

func TestAlertsAreGrouped(t *testing.T) {
	now := start
	d, _ := Open(nil, "", func() time.Time { return now })
	var alerts []Alert
	for i := range 18 {
		alerts = append(alerts, Alert{At: start.Add(time.Duration(i) * time.Minute), Severity: "WARN",
			Message: "latency spike on 1.1.1.1: " + strings.Repeat("1", i%3+1) + ".5ms"})
	}
	now = start.Add(20 * time.Minute)
	d.Alerts(alerts)
	got := d.List("")
	if len(got) != 1 || got[0].Count != 18 || !strings.Contains(got[0].Title, "18 alerts grouped") {
		t.Fatalf("%+v", got)
	}
	// The same alerts again count nothing twice; one an hour later opens
	// a new group and closes the old.
	d.Alerts(alerts)
	now = start.Add(2 * time.Hour)
	d.Alerts([]Alert{{At: now, Severity: "ERROR", Message: "latency spike on 1.1.1.1: 30ms"}})
	all := d.List("all")
	if len(all) != 2 || all[0].Count != 1 || all[0].Severity != "error" || all[1].State != "closed" || all[1].Count != 18 {
		t.Fatalf("%+v", all)
	}
}

func TestFeedbackTunesAndUndoes(t *testing.T) {
	dir := t.TempDir()
	now := start
	d, _ := Open(nil, dir, func() time.Time { return now })
	d.Alerts([]Alert{{At: start, Severity: "WARN", Message: "dns slow: 300ms"}})
	id := d.List("")[0].ID
	if _, err := d.Decide(id, Reason{Action: "noise", By: "anna"}); err != nil {
		t.Fatal(err)
	}
	key := "alerts:" + groupKey("dns slow: 300ms")
	if d.tune[key].Threshold != DefaultThreshold*1.5 {
		t.Fatalf("threshold %v", d.tune[key].Threshold)
	}
	if a, _ := d.Get(id); a.State != "seen" || len(a.Decided) != 1 || a.Decided[0].By != "anna" {
		t.Fatalf("%+v", a)
	}
	if _, err := d.Decide(id, Reason{Action: "undo", By: "anna", Value: "0"}); err != nil {
		t.Fatal(err)
	}
	if a, _ := d.Get(id); a.State != "open" || !a.Decided[0].Undone || d.tune[key].Threshold != DefaultThreshold {
		t.Fatalf("after undo %+v %v", a, d.tune[key].Threshold)
	}
	if _, err := d.Decide(id, Reason{Action: "expected", By: "ben", Reason: "backup window", Change: 128}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Decide(id, Reason{Action: "mute", Value: start.Add(-time.Hour).Format(time.RFC3339)}); err == nil {
		t.Fatal("a mute into the past was accepted")
	}
	// Everything survives a restart.
	d2, err := Open(nil, dir, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	a, ok := d2.Get(id)
	if !ok || a.State != "expected" || a.Expected == nil || a.Expected.Change != 128 || len(d2.tune[key].Quiet) != 1 {
		t.Fatalf("after restart %+v", a)
	}
}

func TestTitlesStateFactAndComparison(t *testing.T) {
	b := Band{Median: 200, Low: 150, High: 260}
	if got := title(Watch{Noun: "Blocked connections"}, 8200, b); got != "Blocked connections are 41× above usual" {
		t.Fatal(got)
	}
	if got := title(Watch{Noun: "Latency to 8.8.8.8", Unit: "ms"}, 300, Band{Median: 10, Low: 9, High: 14}); got != "Latency to 8.8.8.8 is 30× above usual" {
		t.Fatal(got)
	}
	if got := title(Watch{Noun: "Session table use", Unit: "%"}, 2, Band{Median: 40, Low: 35, High: 45}); got != "Session table use is 2 %, usual 35–45 %" {
		t.Fatal(got)
	}
}
