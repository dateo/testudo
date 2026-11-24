package web

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/tsdb"
)

// handleMetricSeries answers GET /api/v1/metrics?series=&from=&to=&step=
// [&label.<name>=<value>…][&baseline=] from the overviews' series store
// (ADR O1): from and to in unix milliseconds, step a Go duration. The
// server picks the tier and raises the step so no line carries more than
// tsdb.MaxPoints points; the answer says which step it used. Points are
// [unix ms, average, maximum]. With a baseline the same range that long
// before comes too, moved onto the asked range.
func (s *Server) handleMetricSeries(w http.ResponseWriter, r *http.Request) {
	db := s.Engine.SeriesStore()
	if db == nil {
		http.Error(w, "this node keeps no history", http.StatusServiceUnavailable)
		return
	}
	q := r.URL.Query()
	name := q.Get("series")
	if name == "" {
		writeMetricNames(w, db)
		return
	}
	ms := func(k string) (time.Time, bool) {
		n, err := strconv.ParseInt(q.Get(k), 10, 64)
		return time.UnixMilli(n), err == nil
	}
	from, ok1 := ms("from")
	to, ok2 := ms("to")
	step, err := time.ParseDuration(q.Get("step"))
	if q.Get("step") == "" {
		step, err = 0, nil
	}
	if !ok1 || !ok2 || err != nil || !to.After(from) {
		http.Error(w, "from and to are unix milliseconds (from before to), step a duration such as 1m", http.StatusBadRequest)
		return
	}
	match := tsdb.Labels{}
	for k, v := range q {
		if l, ok := strings.CutPrefix(k, "label."); ok && len(v) > 0 {
			match[l] = v[0]
		}
	}
	lines, used, err := db.Query(name, match, from, to, step)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	out := map[string]any{"series": name, "step": used.String(), "step_ms": used.Milliseconds(), "lines": metricLines(lines, 0)}
	if b := q.Get("baseline"); b != "" {
		shift, err := time.ParseDuration(b)
		if err != nil || shift <= 0 {
			http.Error(w, "baseline is a duration such as 24h", http.StatusBadRequest)
			return
		}
		base, _, err := db.Query(name, match, from.Add(-shift), to.Add(-shift), used)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		out["baseline"] = metricLines(base, shift)
		out["baseline_shift"] = b
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(out)
}

type metricLine struct {
	Labels tsdb.Labels  `json:"labels"`
	Label  string       `json:"label"`
	Points [][3]float64 `json:"points"`
}

// metricLines shapes lines for the browser; label is the line's name in a
// legend: its label values other than site and node, joined.
func metricLines(lines []tsdb.Line, shift time.Duration) []metricLine {
	out := make([]metricLine, 0, len(lines))
	for _, l := range lines {
		var parts []string
		ks := make([]string, 0, len(l.Labels))
		for k := range l.Labels {
			if k != "site" && k != "node" {
				ks = append(ks, k)
			}
		}
		sort.Strings(ks)
		for _, k := range ks {
			parts = append(parts, l.Labels[k])
		}
		ml := metricLine{Labels: l.Labels, Label: strings.Join(parts, " "), Points: make([][3]float64, 0, len(l.Points))}
		for _, p := range l.Points {
			ml.Points = append(ml.Points, [3]float64{float64(p.T.Add(shift).UnixMilli()), p.Avg, p.Max})
		}
		out = append(out, ml)
	}
	return out
}

// writeMetricNames lists what the store holds: each metric with its label
// sets, and how many series it holds and refused at its cap.
func writeMetricNames(w http.ResponseWriter, db *tsdb.DB) {
	n, refused := db.Stats()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"metrics": db.Names(), "series": n, "refused": refused, "max_points": tsdb.MaxPoints})
}
