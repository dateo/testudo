package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Network access sessions are run-time records (docs/decisions/0026-nac.md
// R6): this node's own, from its decisions, and its HA partner's, handed
// over the way identity entries are (/cluster/v1/nac-sessions), so a
// failover keeps them and the next interim update confirms them. A Stop
// ends a session; a session neither decided nor reported for a day ends
// too. This node's own sessions are also kept in <storage>/nac/
// sessions.json, so a restart knows who is on: a revoked certificate's
// session is disconnected at once, not at its next sign-in. They hold
// user names, MACs and certificate fields, as the console shows them; no
// secret.

// nacSessionTTL is how long a session lives without a decision or an
// accounting report (switches re-authenticate every 8 h by default and
// report every few minutes).
const nacSessionTTL = 24 * time.Hour

// nacSessionOf is the session of a MAC: this node's, else the partner's;
// the newer when both have one.
func (e *Engine) nacSessionOf(mac string) (nacSession, bool) {
	e.nac.mu.Lock()
	defer e.nac.mu.Unlock()
	s, ok := e.nac.sessions[mac]
	p, pok := e.nac.partner[mac]
	switch {
	case ok && pok && p.Seen.After(s.Seen):
		return p, true
	case ok:
		return s, true
	}
	return p, pok
}

// nacAllSessions are this node's and the partner's sessions, one per MAC
// (the newer).
func (e *Engine) nacAllSessions() []nacSession {
	e.nac.mu.Lock()
	by := make(map[string]nacSession, len(e.nac.sessions)+len(e.nac.partner))
	for mac, s := range e.nac.partner {
		by[mac] = s
	}
	for mac, s := range e.nac.sessions {
		if p, ok := by[mac]; !ok || !p.Seen.After(s.Seen) {
			by[mac] = s
		}
	}
	e.nac.mu.Unlock()
	out := make([]nacSession, 0, len(by))
	for _, s := range by {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}

// nacSeen notes an accounting report for a MAC: Start and Interim-Update
// keep its session, Stop ends it, Accounting-On and -Off (the switch
// restarted) end every session of that client.
func (e *Engine) nacSeen(status, mac, acctID, client string) {
	e.nac.mu.Lock()
	defer e.nac.mu.Unlock()
	switch status {
	case "Start", "Interim-Update", "Alive":
		if s, ok := e.nac.sessions[mac]; ok {
			s.Seen = time.Now()
			if acctID != "" {
				s.AcctID = acctID
			}
			e.nac.sessions[mac] = s
		}
	case "Stop":
		s, ok := e.nac.sessions[mac]
		if !ok || stopsEarlier(s, acctID, time.Now()) {
			return
		}
		delete(e.nac.sessions, mac)
	case "Accounting-On", "Accounting-Off":
		for m, s := range e.nac.sessions {
			if client != "" && s.Decision.Client == client {
				delete(e.nac.sessions, m)
			}
		}
	}
}

// nacStopGrace is how long after a decision a Stop without the session's
// own accounting id is taken for the session before it: a change of
// authorization ends a session, the device authenticates again at once,
// and the switch's Stop of the old one can come after the new decision
// and before the new Start.
const nacStopGrace = 5 * time.Second

// stopsEarlier: the Stop belongs to an earlier session of the MAC than s.
func stopsEarlier(s nacSession, acctID string, now time.Time) bool {
	if acctID == "" {
		return false
	}
	if s.AcctID != "" {
		return s.AcctID != acctID
	}
	return now.Sub(s.At) < nacStopGrace
}

// expireNACSessions ends the sessions nobody confirmed for a day.
func (e *Engine) expireNACSessions(now time.Time) {
	e.nac.mu.Lock()
	defer e.nac.mu.Unlock()
	for m, s := range e.nac.sessions {
		if now.Sub(s.Seen) > nacSessionTTL {
			delete(e.nac.sessions, m)
		}
	}
}

// partnerNACSessions takes the sessions the HA partner decided: they
// replace what it sent before.
func (e *Engine) partnerNACSessions(from string, body []byte) error {
	if p := e.haPartner(e.cluster.id); p == "" || p != from {
		return fmt.Errorf("%s is not this member's HA partner", from)
	}
	var list []nacSession
	if err := json.Unmarshal(body, &list); err != nil {
		return err
	}
	e.takePartnerNACSessions(from, list)
	return nil
}

// takePartnerNACSessions replaces the partner's sessions with list.
func (e *Engine) takePartnerNACSessions(from string, list []nacSession) {
	m := make(map[string]nacSession, len(list))
	for _, s := range list {
		if s.Request.MAC != "" {
			s.From = from
			m[s.Request.MAC] = s
		}
	}
	e.nac.mu.Lock()
	e.nac.partner = m
	e.nac.mu.Unlock()
}

// sendNACSessions hands the HA partner this node's own sessions when they
// changed, or always with force (the partner may have restarted).
func (e *Engine) sendNACSessions(ctx context.Context, last *string, force bool) {
	mgr := e.cluster.mgr
	if mgr == nil {
		return
	}
	partner := e.haPartner(e.cluster.id)
	if partner == "" {
		return
	}
	e.nac.mu.Lock()
	local := make([]nacSession, 0, len(e.nac.sessions))
	for _, s := range e.nac.sessions {
		local = append(local, s)
	}
	e.nac.mu.Unlock()
	key := partner + "|" + nacSessionsKey(local)
	if !force && key == *last {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := mgr.SendTo(cctx, partner, "/cluster/v1/nac-sessions", local); err != nil {
		log.Printf("network access: sessions to the HA partner %s: %v", partner, err)
		*last = ""
		return
	}
	*last = key
}

// nacSessionsKey changes when a session came, went or was decided again;
// Seen moves with every interim update and goes with the forced send.
func nacSessionsKey(list []nacSession) string {
	sorted := append([]nacSession(nil), list...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Request.MAC < sorted[j].Request.MAC })
	h := sha256.New()
	for _, s := range sorted {
		fmt.Fprintf(h, "%s|%d|%s|%s\n", s.Request.MAC, s.At.UnixNano(), s.Decision.Result, s.Decision.Role)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// nacSessionsFile is where this node keeps its own sessions.
func (e *Engine) nacSessionsFile() string {
	if e.cfg.StorageDir == "" {
		return ""
	}
	return filepath.Join(e.cfg.StorageDir, "nac", "sessions.json")
}

// loadNACSessions takes back the sessions this node kept before it
// stopped, without those nobody confirmed for a day.
func (e *Engine) loadNACSessions(now time.Time) {
	f := e.nacSessionsFile()
	if f == "" {
		return
	}
	b, err := os.ReadFile(f)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("network access: sessions: %v", err)
		}
		return
	}
	var list []nacSession
	if err := json.Unmarshal(b, &list); err != nil {
		log.Printf("network access: sessions: %s: %v", f, err)
		return
	}
	e.nac.mu.Lock()
	defer e.nac.mu.Unlock()
	for _, s := range list {
		if s.Request.MAC == "" || s.From != "" || now.Sub(s.Seen) > nacSessionTTL {
			continue
		}
		if cur, ok := e.nac.sessions[s.Request.MAC]; !ok || s.Seen.After(cur.Seen) {
			e.nac.sessions[s.Request.MAC] = s
		}
	}
}

// saveNACSessions writes this node's own sessions when they changed, or
// always with force (Seen moves with every report).
func (e *Engine) saveNACSessions(last *string, force bool) {
	f := e.nacSessionsFile()
	if f == "" {
		return
	}
	e.nac.mu.Lock()
	local := make([]nacSession, 0, len(e.nac.sessions))
	for _, s := range e.nac.sessions {
		local = append(local, s)
	}
	e.nac.mu.Unlock()
	key := nacSessionsKey(local)
	if !force && key == *last {
		return
	}
	sort.Slice(local, func(i, j int) bool { return local[i].Request.MAC < local[j].Request.MAC })
	b, err := json.Marshal(local)
	if err == nil {
		err = writeFilePrivate(f, b)
	}
	if err != nil {
		log.Printf("network access: sessions: %v", err)
		*last = ""
		return
	}
	*last = key
}

// writeFilePrivate replaces f with b, readable by the owner only.
func writeFilePrivate(f string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(f), ".sessions-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), f)
}
