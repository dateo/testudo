package web

import (
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/tsdb"
)

func TestMetricLinesNameAndShift(t *testing.T) {
	at := time.UnixMilli(1_800_000_000_000)
	lines := metricLines([]tsdb.Line{{
		Labels: tsdb.Labels{"site": "fra", "node": "fw1", "iface": "eth0", "zone": "lan"},
		Points: []tsdb.Point{{T: at, Avg: 2, Max: 5}},
	}}, time.Hour)
	if len(lines) != 1 || lines[0].Label != "eth0 lan" {
		t.Fatalf("label %+v", lines)
	}
	p := lines[0].Points[0]
	if p[0] != float64(at.Add(time.Hour).UnixMilli()) || p[1] != 2 || p[2] != 5 {
		t.Fatalf("point %v", p)
	}
	if got := metricLines(nil, 0); got == nil || len(got) != 0 {
		t.Fatalf("no lines must be an empty list, got %#v", got)
	}
}
