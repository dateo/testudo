package engine

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/metrics"
	"github.com/noahzmr/testudo/internal/storage"
	"github.com/noahzmr/testudo/internal/tsdb"
)

// SeriesStore is the node's series store for the overview dashboards (ADR O1,
// docs/decisions/0021-overview-dashboards.md); nil when the node keeps no
// storage.
func (e *Engine) SeriesStore() *tsdb.DB { return e.tsdb }

// openMetrics opens <storage>/tsdb. A store that cannot be opened leaves
// the charts that read it empty; it does not stop the engine.
func (e *Engine) openMetrics() {
	if e.cfg.StorageDir == "" {
		return
	}
	db, err := tsdb.Open(tsdb.Options{Dir: filepath.Join(e.cfg.StorageDir, "tsdb")})
	if err != nil {
		log.Printf("metrics: %v", err)
		return
	}
	e.tsdb = db
	go e.importSeries(context.Background())
}

// seriesSkip are Prometheus samples with no use as a series: constants
// and figures that only ever count up.
var seriesSkip = map[string]bool{
	"testudo_build_info": true, "testudo_config_model_index": true, "testudo_uptime_seconds": true,
}

// seriesRecorder turns counters into rates between two rounds.
type seriesRecorder struct {
	mu   sync.Mutex
	prev map[string]counterAt
	host hostResources
}

type counterAt struct {
	v  float64
	at time.Time
}

// RecordSeries stores one round of the node's figures (every 30 s): the
// state the Prometheus scrape reports, gauges as they are and counters as
// rates per second, the probe targets' latency, loss and jitter, and the
// samples the caller adds (throughput, the session table, drops).
func (e *Engine) RecordSeries(now time.Time, extra ...tsdb.Sample) {
	db := e.tsdb
	if db == nil {
		return
	}
	r := &e.seriesRec
	r.mu.Lock()
	if r.prev == nil {
		r.prev = map[string]counterAt{}
	}
	samples := append([]tsdb.Sample(nil), extra...)
	for _, s := range e.Metrics() {
		if seriesSkip[s.Name] {
			continue
		}
		name := strings.TrimPrefix(s.Name, "testudo_")
		if s.Type == "counter" {
			name = strings.TrimSuffix(name, "_total")
			k := tsdb.Labels(s.Labels).Key(name)
			p, seen := r.prev[k]
			r.prev[k] = counterAt{v: s.Value, at: now}
			// A first round has nothing to compare; a counter that went
			// down was reset (a restart, a reloaded rule set).
			if !seen || s.Value < p.v || !now.After(p.at) {
				continue
			}
			samples = append(samples, tsdb.Sample{Name: name + "_per_second", Labels: s.Labels, Value: (s.Value - p.v) / now.Sub(p.at).Seconds()})
			continue
		}
		samples = append(samples, tsdb.Sample{Name: name, Labels: s.Labels, Value: s.Value})
	}
	r.mu.Unlock()
	for _, t := range e.Aggregator().SnapshotTargets() {
		if !metrics.ClassifyTarget(t.Target).IsProbe() {
			continue
		}
		l := tsdb.Labels{"target": t.Target}
		samples = append(samples,
			tsdb.Sample{Name: "probe_latency_ms", Labels: l, Value: float64(t.RecentRTT.Microseconds()) / 1000},
			tsdb.Sample{Name: "probe_loss_pct", Labels: l, Value: t.WindowLossPct},
			tsdb.Sample{Name: "probe_jitter_ms", Labels: l, Value: t.JitterMs})
	}
	samples = append(samples, e.seriesRec.host.samples(e.cfg.StorageDir)...)
	if err := db.Record(now, samples...); err != nil {
		log.Printf("metrics: recording: %v", err)
	}
}

// seriesImports are the old series table's figures and their names in the
// overviews' store: label is the label key the old row's label becomes,
// scale converts the unit.
var seriesImports = []struct {
	from, to, label string
	scale           float64
}{
	{"throughput_rx", "throughput_rx", "iface", 1},
	{"throughput_tx", "throughput_tx", "iface", 1},
	{"drops", "drops", "", 1},
	{"conntrack", "conntrack", "", 1},
	{"conntrack_pct", "conntrack_pct", "", 1},
	{"sample:latency", "probe_latency_ms", "target", 1.0 / 1000},
}

// importSeries moves the old series table's history (15 days) into an
// empty store once, so charts keep their past when they move onto it. It
// runs in the background; a marker file says it was done.
func (e *Engine) importSeries(ctx context.Context) {
	db, st := e.tsdb, e.store
	if db == nil || st == nil {
		return
	}
	mark := filepath.Join(e.cfg.StorageDir, "tsdb", "imported")
	if _, err := os.Stat(mark); err == nil {
		return
	}
	to := time.Now()
	from := to.Add(-storage.SeriesRetention)
	n := 0
	for _, im := range seriesImports {
		// The old table answers at most 5,000 points a query: three days
		// of minutes at a time.
		var lines []storage.SeriesLine
		for c := from; c.Before(to); c = c.Add(72 * time.Hour) {
			end := c.Add(72 * time.Hour)
			if end.After(to) {
				end = to
			}
			part, err := st.QuerySeries(ctx, im.from, c, end, time.Minute)
			if err != nil {
				log.Printf("metrics: importing %s: %v", im.from, err)
				return
			}
			lines = append(lines, part...)
		}
		for _, l := range lines {
			var labels tsdb.Labels
			if im.label != "" && l.Label != "" {
				labels = tsdb.Labels{im.label: l.Label}
			}
			vals := make([]tsdb.Value, 0, len(l.Points))
			for _, p := range l.Points {
				vals = append(vals, tsdb.Value{T: time.UnixMilli(int64(p[0])), V: p[1] * im.scale})
			}
			if err := db.Import(im.to, labels, vals); err != nil {
				log.Printf("metrics: importing %s: %v", im.from, err)
				return
			}
			n += len(vals)
		}
	}
	if err := os.WriteFile(mark, []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o640); err != nil {
		log.Printf("metrics: %v", err)
	}
	if n > 0 {
		log.Printf("metrics: moved %d older points into the series store", n)
	}
}
