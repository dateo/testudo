package web

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/noahzmr/testudo/internal/storage"
	"github.com/noahzmr/testudo/internal/tsdb"
)

// The dashboard's charts read the node's figures over time. Throughput,
// drops and the connection table are recorded here every 30 seconds;
// latency, loss and DNS come from the probes' samples (sample:<kind>).

const seriesEvery = 30 * time.Second

// recordSeries stores the figures every seriesEvery and drops what is
// older than storage.SeriesRetention once an hour.
func (s *Server) recordSeries(ctx context.Context) {
	st := s.Engine.Store()
	if st == nil {
		return
	}
	tick := time.NewTicker(seriesEvery)
	prune := time.NewTicker(time.Hour)
	defer tick.Stop()
	defer prune.Stop()
	var lastDrops uint64
	var lastAt time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-prune.C:
			if err := st.PruneSeries(ctx, now.Add(-storage.SeriesRetention)); err != nil {
				log.Printf("web: pruning series: %v", err)
			}
		case now := <-tick.C:
			var pts []storage.SeriesPoint
			add := func(name, label string, v float64) {
				pts = append(pts, storage.SeriesPoint{Name: name, Label: label, TS: now, Value: v})
			}
			if bw := s.Engine.Bandwidth(); bw != nil {
				for _, b := range bw.Snapshot() {
					if b.Iface == "lo" {
						continue
					}
					add("throughput_rx", b.Iface, b.CurrentRx*8)
					add("throughput_tx", b.Iface, b.CurrentTx*8)
				}
			}
			if nc := s.Engine.Neigh(); nc != nil {
				if n, max := nc.ConntrackCounts(); max > 0 {
					add("conntrack", "", float64(n))
					add("conntrack_pct", "", 100*float64(n)/float64(max))
				}
			}
			// Drops per second: the growth of the counters of the rules
			// that stop traffic since the last round.
			if nw := s.Engine.Netops(); nw != nil {
				if rules, err := nw.ListFirewallRules(); err == nil {
					var d uint64
					for _, r := range rules {
						if r.HasCounter && r.IsBlocking() {
							d += r.Packets
						}
					}
					if !lastAt.IsZero() && d >= lastDrops {
						add("drops", "", float64(d-lastDrops)/now.Sub(lastAt).Seconds())
					}
					lastDrops, lastAt = d, now
				}
			}
			if err := st.AppendSeries(ctx, pts); err != nil {
				log.Printf("web: recording series: %v", err)
			}
			// The same figures go to the overviews' store (ADR O1), with
			// their label named: throughput per interface.
			ext := make([]tsdb.Sample, 0, len(pts))
			for _, p := range pts {
				var l tsdb.Labels
				if p.Label != "" {
					l = tsdb.Labels{"iface": p.Label}
				}
				ext = append(ext, tsdb.Sample{Name: p.Name, Labels: l, Value: p.Value})
			}
			s.Engine.RecordSeries(now, ext...)
		}
	}
}

// seriesNames are the series a client may ask for.
var seriesNames = map[string]bool{
	"throughput_rx": true, "throughput_tx": true, "drops": true, "conntrack": true, "conntrack_pct": true,
	"sample:latency": true, "sample:packet_loss": true, "sample:dns": true,
}

// handleSeries answers GET /api/series?name=&from=&to=&step=[&baseline=]:
// from and to in unix milliseconds, step and baseline as Go durations
// ("30s", "24h"). With a baseline the same range that long before comes
// too, its times moved forward onto the asked range, to draw over it.
func (s *Server) handleSeries(w http.ResponseWriter, r *http.Request) {
	st := s.Engine.Store()
	if st == nil {
		http.Error(w, "this node keeps no history", http.StatusServiceUnavailable)
		return
	}
	q := r.URL.Query()
	name := q.Get("name")
	if !seriesNames[name] {
		http.Error(w, "unknown series "+strconv.Quote(name), http.StatusBadRequest)
		return
	}
	ms := func(k string) (time.Time, bool) {
		n, err := strconv.ParseInt(q.Get(k), 10, 64)
		return time.UnixMilli(n), err == nil
	}
	from, ok1 := ms("from")
	to, ok2 := ms("to")
	step, err := time.ParseDuration(q.Get("step"))
	if !ok1 || !ok2 || err != nil {
		http.Error(w, "from and to are unix milliseconds, step a duration such as 30s", http.StatusBadRequest)
		return
	}
	lines, err := st.QuerySeries(r.Context(), name, from, to, step)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	out := map[string]any{"name": name, "lines": orEmpty(lines)}
	if b := q.Get("baseline"); b != "" {
		shift, err := time.ParseDuration(b)
		if err != nil || shift <= 0 {
			http.Error(w, "baseline is a duration such as 24h", http.StatusBadRequest)
			return
		}
		base, err := st.QuerySeries(r.Context(), name, from.Add(-shift), to.Add(-shift), step)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for i := range base {
			for j := range base[i].Points {
				base[i].Points[j][0] += float64(shift.Milliseconds())
			}
		}
		out["baseline"] = orEmpty(base)
		out["baseline_shift"] = b
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(out)
}

func orEmpty(l []storage.SeriesLine) []storage.SeriesLine {
	if l == nil {
		return []storage.SeriesLine{}
	}
	return l
}
