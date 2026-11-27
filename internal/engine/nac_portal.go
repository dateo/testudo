package engine

import (
	"fmt"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/logstore"
)

// The captive portal's quarantine page (docs/development/design-system/nac: "Quarantine ·
// remediation page only"): a device in quarantine that opens a web page
// is shown why, since when and what to do, and may ask for a check; it is
// never offered a sign-in.

// NACQuarantine is what the quarantine page says about a device.
type NACQuarantine struct {
	MAC, Endpoint, Reason string
	Since                 time.Time
}

// NACQuarantineOf says whether the device at addr is in quarantine (its
// MAC from this node's neighbour table).
func (e *Engine) NACQuarantineOf(addr string) (NACQuarantine, bool) {
	p := e.nac.plan.Load()
	if p == nil {
		return NACQuarantine{}, false
	}
	mac := e.nacMACOf(addr)
	if mac == "" {
		return NACQuarantine{}, false
	}
	ep, ok := p.Endpoints[mac]
	if !ok || !ep.Quarantined {
		return NACQuarantine{}, false
	}
	q := NACQuarantine{MAC: mac, Endpoint: ep.Name, Reason: ep.Reason}
	if ep.QuarantineAt != nil {
		q.Since = *ep.QuarantineAt
	}
	return q, true
}

// nacChecks remembers when a device last asked for a check.
type nacChecks struct {
	mu   sync.Mutex
	last map[string]time.Time
}

// nacCheckEvery is how often a device may ask.
const nacCheckEvery = 10 * time.Minute

// NACAskCheck records that a quarantined device asks for a check: a line
// in Logs › Network access and an alert for the admins. A device asks at
// most every ten minutes; false says it asked too soon.
func (e *Engine) NACAskCheck(q NACQuarantine, addr string) bool {
	e.nac.checks.mu.Lock()
	if t, ok := e.nac.checks.last[q.MAC]; ok && time.Since(t) < nacCheckEvery {
		e.nac.checks.mu.Unlock()
		return false
	}
	if e.nac.checks.last == nil {
		e.nac.checks.last = map[string]time.Time{}
	}
	e.nac.checks.last[q.MAC] = time.Now()
	e.nac.checks.mu.Unlock()
	msg := fmt.Sprintf("%s (%s) in quarantine asks for a check", q.Endpoint, q.MAC)
	if q.Reason != "" {
		msg += "; quarantined: " + q.Reason
	}
	if e.logs != nil {
		e.logs.Add(logstore.Record{Time: time.Now(), Category: "nac", Source: "portal", Action: "check requested",
			Src: q.MAC, Message: msg, Severity: "warning", Extra: map[string]any{"endpoint": q.Endpoint, "address": addr}})
	}
	if e.bus != nil {
		e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "nac",
			Payload: events.AnomalyPayload{Severity: string(events.SevWarn), Message: msg}})
	}
	e.Audit("portal:"+q.MAC, "nac.check.request", fmt.Sprintf(`{"endpoint":%q,"mac":%q,"address":%q}`, q.Endpoint, q.MAC, addr), nil)
	return true
}
