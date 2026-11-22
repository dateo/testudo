package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestSeriesBucketPruneAndSamples(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	t0 := time.UnixMilli(1_800_000_000_000)
	var pts []SeriesPoint
	for i := 0; i < 6; i++ {
		at := t0.Add(time.Duration(i) * 30 * time.Second)
		pts = append(pts, SeriesPoint{Name: "throughput_rx", Label: "eth0", TS: at, Value: float64(100 * (i + 1))},
			SeriesPoint{Name: "throughput_rx", Label: "wan1", TS: at, Value: 7})
	}
	pts = append(pts, SeriesPoint{Name: "drops", TS: t0, Value: 3})
	if err := st.AppendSeries(ctx, pts); err != nil {
		t.Fatal(err)
	}
	// Two minutes in one-minute buckets: two points per label, averaged.
	lines, err := st.QuerySeries(ctx, "throughput_rx", t0, t0.Add(2*time.Minute), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0].Label != "eth0" || len(lines[0].Points) != 2 {
		t.Fatalf("lines: %+v", lines)
	}
	if got := lines[0].Points[0][1]; got != 150 {
		t.Errorf("first minute of eth0: %v, want the average 150", got)
	}
	if got := lines[0].Points[1][0]; got != float64(t0.Add(time.Minute).UnixMilli()) {
		t.Errorf("second bucket starts at %v", got)
	}
	// Bad ranges are refused, not guessed.
	if _, err := st.QuerySeries(ctx, "drops", t0, t0, time.Minute); err == nil {
		t.Error("an empty range was accepted")
	}
	if _, err := st.QuerySeries(ctx, "drops", t0, t0.Add(24*time.Hour), time.Second); err == nil {
		t.Error("86400 points were accepted")
	}
	// The probes' samples read through the same query.
	if err := st.InsertSample(ctx, "s1", Sample{Kind: "latency", Label: "1.1.1.1", Value: 12, TS: t0}); err != nil {
		t.Fatal(err)
	}
	if err := st.InsertSample(ctx, "s1", Sample{Kind: "latency", Label: "1.1.1.1", Value: 999, TS: t0.Add(time.Second), Failed: true}); err != nil {
		t.Fatal(err)
	}
	if err := st.flushSamples(ctx); err != nil {
		t.Fatal(err)
	}
	lat, err := st.QuerySeries(ctx, "sample:latency", t0, t0.Add(time.Minute), time.Minute)
	if err != nil || len(lat) != 1 || lat[0].Points[0][1] != 12 {
		t.Fatalf("latency from samples (failed probes left out): %+v %v", lat, err)
	}
	if err := st.PruneSeries(ctx, t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	lines, _ = st.QuerySeries(ctx, "throughput_rx", t0, t0.Add(3*time.Minute), time.Minute)
	if len(lines) != 2 || len(lines[0].Points) != 2 {
		t.Errorf("after pruning the first minute: %+v", lines)
	}
}
