package engine

import (
	"context"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/anomaly"
)

// Anomalies is the node's anomaly detector (ADR O2); nil when the node
// keeps no storage.
func (e *Engine) Anomalies() *anomaly.Detector { return e.anomalies }

// openAnomalies opens <storage>/anomalies over the series store.
func (e *Engine) openAnomalies() {
	if e.tsdb == nil || e.cfg.StorageDir == "" {
		return
	}
	d, err := anomaly.Open(e.tsdb, filepath.Join(e.cfg.StorageDir, "anomalies"), nil)
	if err != nil {
		log.Printf("anomalies: %v", err)
		return
	}
	e.anomalies = d
}

// anomalyLoop checks the watched series and groups the analyzers' alerts
// once a minute.
func (e *Engine) anomalyLoop(ctx context.Context) {
	if e.anomalies == nil {
		return
	}
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := e.anomalies.Check(e.anomalyWatches()); err != nil {
				log.Printf("anomalies: %v", err)
			}
			if st := e.store; st != nil {
				if rows, err := st.AnomaliesBySession(ctx, e.SessionID()); err == nil {
					alerts := make([]anomaly.Alert, 0, len(rows))
					for _, r := range rows {
						alerts = append(alerts, anomaly.Alert{At: r.TS, Severity: r.Severity, Message: r.Message})
					}
					e.anomalies.Alerts(alerts)
				}
			}
			e.correlateAnomalies()
		}
	}
}

// anomalyWatches are the series watched for deviations: what the store
// holds of blocked packets, the session table, throughput per counted
// interface and the probes' latency and loss per target.
func (e *Engine) anomalyWatches() []anomaly.Watch {
	if e.tsdb == nil {
		return nil
	}
	var out []anomaly.Watch
	for name, sets := range e.tsdb.Names() {
		for _, l := range sets {
			w := anomaly.Watch{Name: name, Labels: l}
			switch name {
			case "drops":
				w.Noun, w.Unit, w.MinDelta, w.Area, w.Href = "Blocked packets", "/s", 5, "firewall", "#/live/logs"
			case "conntrack_pct":
				w.Noun, w.Unit, w.MinDelta, w.Area, w.Href = "Session table use", "%", 5, "sessions", "#/live/sessions"
			case "throughput_rx", "throughput_tx":
				if !countedIface(l["iface"]) {
					continue
				}
				dir := "received on "
				if name == "throughput_tx" {
					dir = "sent on "
				}
				w.Noun, w.Unit, w.MinDelta, w.Area, w.Href = "Traffic "+dir+l["iface"], "bit/s", 1e6, "traffic", "#/live/traffic"
			case "probe_latency_ms":
				w.Noun, w.Unit, w.MinDelta, w.Area, w.Href = "Latency to "+l["target"], "ms", 20, "health", "#/live/probes"
				w.MinDuration = 5 * time.Minute
			case "probe_loss_pct":
				w.Noun, w.Unit, w.MinDelta, w.Area, w.Href = "Packet loss to "+l["target"], "%", 2, "health", "#/live/probes"
				w.MinDuration = 2 * time.Minute
			default:
				continue
			}
			out = append(out, w)
		}
	}
	return out
}

// countedIface leaves out interfaces that carry the uplinks' bytes again.
func countedIface(iface string) bool {
	for _, p := range []string{"lo", "docker", "br-", "veth", "virbr", "cni", "flannel", "cilium", "kube"} {
		if strings.HasPrefix(iface, p) {
			return false
		}
	}
	return true
}

// correlateAnomalies finds the likely causes of open anomalies that have
// none yet among the recent changes (ADR O3). A cause someone marked "not
// caused by this" stays out.
func (e *Engine) correlateAnomalies() {
	st := e.conf.store
	if st == nil {
		return
	}
	var open []anomaly.Anomaly
	for _, a := range e.anomalies.List("") {
		if len(a.Causes) == 0 {
			open = append(open, a)
		}
	}
	if len(open) == 0 {
		return
	}
	hist, err := st.History(0, 200)
	if err != nil {
		return
	}
	recs := make([]anomaly.ChangeRec, 0, len(hist))
	for _, h := range hist {
		r := anomaly.ChangeRec{Index: h.Index, Actor: h.Actor, At: h.Time, Note: h.Note}
		for _, c := range h.Changes {
			text := string(c.After)
			if text == "" {
				text = string(c.Before)
			}
			r.Objects = append(r.Objects, anomaly.Obj{Kind: string(c.Kind), ID: c.ID, Name: c.Name, Text: text})
		}
		recs = append(recs, r)
	}
	for _, a := range open {
		skip := map[int64]bool{}
		for _, d := range a.Decided {
			if d.Action == "not-caused" && !d.Undone {
				skip[d.Change] = true
			}
		}
		causes := anomaly.Correlate(a, recs, anomaly.CorrelationWindow, skip)
		if len(causes) > 3 {
			causes = causes[:3]
		}
		if len(causes) > 0 {
			e.anomalies.SetCauses(a.ID, causes)
		}
	}
}
