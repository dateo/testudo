package web

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/identity"
)

// Alert notices (ADR 0042, M2): WARN and worse alerts of this node, for
// users who may view the alert's area, as the console's alert list is.
//
// The stored timeline keeps no source, so the web server keeps the alerts
// of the last seven days in memory with theirs, seeded from the timeline at
// start. The access manager's own alerts are left out: they name users, and
// the access notices tell their news to the people it concerns.

const (
	alertKeep      = 500
	alertRepeat    = 10 * time.Minute // the same alert again within this is no news
	alertBodyMax   = 180
	pamAlertPrefix = "access: "
)

// alertDefaultAreas are the areas of the console's alert list.
var alertDefaultAreas = []string{"interfaces", "firewall", "system"}

// alertSourceAreas narrow an alert to its area where its source says it.
var alertSourceAreas = map[string][]string{
	"firewall": {"firewall"}, "ips": {"firewall"}, "intel": {"firewall"}, "aliases": {"firewall"},
	"capture-control": {"firewall", "interfaces"},
	"ipsec":           {"vpn"},
	"nac":             {"nac"},
	"dns":             {"services"},
	"discovery":       {"discovery"},
	"uplink":          {"interfaces", "routing"},
	"ha":              {"cluster", "system"},
	"infra":           {"system"},
	"config":          {"system"},
	"credentials":     {"system", "settings"},
}

type alertEntry struct {
	seq      int64
	at       time.Time
	severity events.Severity
	source   string
	message  string
}

func (a alertEntry) areas() []string {
	if ar, ok := alertSourceAreas[a.source]; ok {
		return ar
	}
	return alertDefaultAreas
}

// alertLog is the ring of recent alerts.
type alertLog struct {
	mu      sync.Mutex
	seq     int64
	entries []alertEntry
}

// add keeps an alert if it is WARN or worse, not the access manager's, and
// not a repeat; it reports whether it kept it.
func (l *alertLog) add(at time.Time, sev events.Severity, source, message string) bool {
	message = strings.TrimSpace(message)
	if events.SeverityRank(sev) < events.SeverityRank(events.SevWarn) || source == "pam" ||
		strings.HasPrefix(message, pamAlertPrefix) || message == "" {
		return false
	}
	if at.IsZero() {
		at = time.Now()
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := len(l.entries) - 1; i >= 0; i-- {
		e := l.entries[i]
		if at.Sub(e.at) > alertRepeat {
			break
		}
		if e.source == source && e.message == message && e.severity == sev {
			return false
		}
	}
	l.seq++
	l.entries = append(l.entries, alertEntry{seq: l.seq, at: at, severity: sev, source: source, message: message})
	if len(l.entries) > alertKeep {
		l.entries = append([]alertEntry(nil), l.entries[len(l.entries)-alertKeep:]...)
	}
	return true
}

func (l *alertLog) snapshot() []alertEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]alertEntry(nil), l.entries...)
}

// alertNotices are the alerts of the last seven days the principal may see.
func (s *Server) alertNotices(p identity.Principal, now time.Time) []notice {
	var out []notice
	allowed := map[string]bool{}
	for _, e := range s.alerts.snapshot() {
		if now.Sub(e.at) > noticeWindow {
			continue
		}
		areas := e.areas()
		key := strings.Join(areas, ",")
		ok, seen := allowed[key]
		if !seen {
			ok = s.mayHere(p, "view", areas...)
			allowed[key] = ok
		}
		if !ok {
			continue
		}
		title := map[events.Severity]string{events.SevWarn: "Warning", events.SevError: "Error", events.SevCritical: "Critical"}[e.severity]
		if title == "" {
			title = "Alert"
		}
		body := e.message
		if r := []rune(body); len(r) > alertBodyMax {
			body = strings.TrimSpace(string(r[:alertBodyMax-1])) + "…"
		}
		out = append(out, notice{ID: noticeID(e.at, fmt.Sprintf("a%d", e.seq)), Kind: "alert", Title: title, Body: body, At: e.at.UTC()})
	}
	return out
}

// alertLoop fills the ring: first from the stored timeline, then from the
// bus. kick, if set, is told about every alert kept (for a push round).
func (s *Server) alertLoop(ctx context.Context, kick func()) {
	sub := s.Engine.Bus().SubscribeKinds(events.KindAnomaly)
	defer sub.Close()
	if st := s.Engine.Store(); st != nil {
		if rows, err := st.AnomaliesBySession(ctx, s.Engine.SessionID()); err == nil {
			for _, r := range rows {
				if time.Since(r.TS) <= noticeWindow {
					s.alerts.add(r.TS, events.Severity(r.Severity), "", r.Message)
				}
			}
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-sub.C():
			if !ok {
				return
			}
			p, ok := ev.Payload.(events.AnomalyPayload)
			if !ok {
				continue
			}
			if s.alerts.add(ev.Time, events.Severity(p.Severity), ev.Source, p.Message) && kick != nil {
				kick()
			}
		}
	}
}
