package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/dateo/testudo/internal/anomaly"
)

// The anomalies (ADR O2): GET /api/v1/anomalies?state= lists them (open,
// seen, expected, closed; empty for all but closed, all for everything),
// GET /api/v1/anomalies/{id} answers one with its chart against the usual
// range, POST /api/v1/anomalies/{id}/{action} records a decision:
// acknowledge, expected, not-caused, useful, noise, assign, mute or undo,
// with {reason, change, value}. A decision needs write permission for the
// anomaly's area and is written to the audit log.

func (s *Server) handleAnomalies(w http.ResponseWriter, r *http.Request) {
	d := s.anomalyDetector()
	if d == nil {
		writeJSONResp(w, []anomaly.Anomaly{})
		return
	}
	// Only the anomalies of areas the caller may view.
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	writeJSONResp(w, s.visibleAnomalies(rec.principal, r.URL.Query().Get("state")))
}

// anomalyChart is the inspector's chart: the series around the anomaly
// and its usual band, hour by hour.
type anomalyChart struct {
	Lines []metricLine  `json:"lines"`
	Band  [][4]float64  `json:"band"` // [unix ms, low, median, high]
	From  int64         `json:"from"`
	To    int64         `json:"to"`
	Step  time.Duration `json:"step_ms"`
}

func (s *Server) handleAnomaly(w http.ResponseWriter, r *http.Request) {
	d := s.anomalyDetector()
	if d == nil {
		http.Error(w, "this node keeps no anomalies", http.StatusNotFound)
		return
	}
	a, ok := d.Get(r.PathValue("id"))
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if !ok || rec == nil || !s.mayViewAnomaly(rec.principal, a) {
		http.Error(w, "no such anomaly", http.StatusNotFound)
		return
	}
	out := map[string]any{"anomaly": a, "threshold": d.Threshold(a.Series, a.Labels)}
	if db := s.Engine.SeriesStore(); db != nil && a.Kind == "deviation" {
		end := a.End
		if end.IsZero() {
			end = time.Now()
		}
		from, to := a.Start.Add(-3*time.Hour), end.Add(time.Hour)
		if to.After(time.Now()) {
			to = time.Now()
		}
		lines, step, err := db.Query(a.Series, a.Labels, from, to, 5*time.Minute)
		if err == nil {
			ch := anomalyChart{Lines: metricLines(lines, 0), From: from.UnixMilli(), To: to.UnixMilli(), Step: step / time.Millisecond}
			for h := from.Truncate(time.Hour); h.Before(to); h = h.Add(time.Hour) {
				if b, ok, err := anomaly.BandAt(db, a.Series, a.Labels, h); err == nil && ok {
					ch.Band = append(ch.Band, [4]float64{float64(h.UnixMilli()), b.Low, b.Median, b.High})
				}
			}
			out["chart"] = ch
		}
	}
	writeJSONResp(w, out)
}

func (s *Server) handleAnomalyDecide(w http.ResponseWriter, r *http.Request) {
	d := s.anomalyDetector()
	if d == nil {
		http.Error(w, "this node keeps no anomalies", http.StatusNotFound)
		return
	}
	id, action := r.PathValue("id"), r.PathValue("action")
	a, ok := d.Get(id)
	if !ok {
		http.Error(w, "no such anomaly", http.StatusNotFound)
		return
	}
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	area := a.Area
	if area == "" {
		area = "logs"
	}
	if rec == nil || !(rec.principal.Can(area, "write") || rec.principal.Can("*", "write")) {
		http.Error(w, "deciding on this anomaly needs "+area+":write", http.StatusForbidden)
		return
	}
	var body struct {
		Reason string `json:"reason"`
		Change int64  `json:"change"`
		Value  string `json:"value"`
	}
	if r.ContentLength > 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
			http.Error(w, "the body is JSON: {reason, change, value}", http.StatusBadRequest)
			return
		}
	}
	// "Assign to me": an assignment without a name is the caller's.
	if action == "assign" && body.Value == "" {
		body.Value = rec.user
	}
	got, err := d.Decide(id, anomaly.Reason{Action: action, By: rec.user, Reason: body.Reason, Change: body.Change, Value: body.Value})
	args, _ := json.Marshal(map[string]any{"anomaly": id, "title": a.Title, "reason": body.Reason, "change": body.Change, "value": body.Value})
	s.Engine.Audit(rec.user, "anomaly."+action, string(args), err)
	if err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, anomaly.ErrNotFound) {
			code = http.StatusNotFound
		}
		http.Error(w, fmt.Sprint(err), code)
		return
	}
	writeJSONResp(w, got)
}
