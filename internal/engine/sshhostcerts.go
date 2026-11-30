package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/health"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/sshca"
	"github.com/noahzmr/testudo/internal/storage"
)

// Renewal of SSH host certificates (issue #13). Testudo cannot install a
// certificate on a target, so it keeps what it issued and says when a
// resource's newest certificate is about to end, has ended, or no longer
// covers the resource (its names, addresses or host key changed).

const (
	hostCertSubsystem = "ssh-host-certs"
	hostCertRenewSoon = 30 * 24 * time.Hour
	hostCertTick      = time.Hour
)

// Host certificate states of a resource.
const (
	HostCertNone     = "none"     // a host key, nothing issued yet
	HostCertOK       = "ok"       //
	HostCertExpiring = "expiring" // ends within 30 days
	HostCertExpired  = "expired"  //
	HostCertStale    = "stale"    // no longer covers the resource
)

// HostCertStatus is the state of an ssh resource's newest host certificate.
type HostCertStatus struct {
	ResourceID string    `json:"id"`
	Name       string    `json:"name"`
	State      string    `json:"state"`
	Serial     string    `json:"serial,omitempty"`
	ValidUntil time.Time `json:"valid_until,omitzero"`
	// Missing are the names and addresses the certificate does not carry.
	Missing []string `json:"missing,omitempty"`
	// KeyChanged: the resource's host key is not the one signed.
	KeyChanged bool   `json:"key_changed,omitempty"`
	Message    string `json:"message,omitempty"`
}

// hostCertState says what a resource's newest certificate is worth now.
func hostCertState(r *model.AccessResource, c *storage.SSHHostCert, now time.Time) HostCertStatus {
	out := HostCertStatus{ResourceID: r.ID, Name: r.Name}
	if c == nil {
		out.State, out.Message = HostCertNone, "no host certificate issued yet"
		return out
	}
	out.Serial, out.ValidUntil = c.Serial, c.ValidUntil
	for _, p := range sshHostPrincipals(r) {
		if !slices.Contains(c.Principals, p) {
			out.Missing = append(out.Missing, p)
		}
	}
	out.KeyChanged = c.HostKeyFP != sshca.KeyFingerprint(r.HostKey)
	day := c.ValidUntil.Format("2006-01-02")
	switch {
	case !now.Before(c.ValidUntil):
		out.State, out.Message = HostCertExpired, "the host certificate ended on "+day
	case out.KeyChanged:
		out.State, out.Message = HostCertStale, "the host key changed since the certificate was issued"
	case len(out.Missing) > 0:
		out.State, out.Message = HostCertStale, "the certificate does not cover "+strings.Join(out.Missing, ", ")
	case c.ValidUntil.Sub(now) < hostCertRenewSoon:
		out.State, out.Message = HostCertExpiring, "the host certificate ends on "+day+"; renew it"
	default:
		out.State, out.Message = HostCertOK, "valid until "+day
	}
	return out
}

// hostCertWatch remembers what was alerted, so a state is told once.
type hostCertWatch struct {
	mu      sync.Mutex
	alerted map[string]string // resource id -> state alerted
	wake    chan struct{}
}

// HostCertStatuses are the states of the ssh resources with a host key.
func (e *Engine) HostCertStatuses(ctx context.Context) []HostCertStatus {
	st := e.conf.store.Current()
	if st == nil {
		return nil
	}
	return hostCertStates(st, e.newestHostCerts(ctx), time.Now())
}

func hostCertStates(st *confstore.State, newest map[string]storage.SSHHostCert, now time.Time) []HostCertStatus {
	var out []HostCertStatus
	for _, obj := range st.List(model.KindAccessResource) {
		r := obj.(*model.AccessResource)
		if r.Type != "ssh" || r.HostKey == "" {
			continue
		}
		var c *storage.SSHHostCert
		if x, ok := newest[r.ID]; ok {
			c = &x
		}
		out = append(out, hostCertState(r, c, now))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// hostCertsChanged has the loop look again now (after an issue).
func (e *Engine) hostCertsChanged() {
	if w := e.hostCerts; w != nil {
		select {
		case w.wake <- struct{}{}:
		default:
		}
	}
}

// hostCertLoop checks every hour: a WARN when a certificate is about to
// end or no longer covers its resource, an ERROR when it ended, each once
// per state; System › Health has the subsystem once there is a resource.
func (e *Engine) hostCertLoop(ctx context.Context) {
	tick := time.NewTicker(hostCertTick)
	defer tick.Stop()
	for {
		e.checkHostCerts(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-e.hostCerts.wake:
		}
	}
}

func (e *Engine) checkHostCerts(ctx context.Context) {
	statuses := e.HostCertStatuses(ctx)
	alerts, bad := e.hostCerts.update(statuses)
	if e.bus != nil {
		for _, a := range alerts {
			e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: hostCertSubsystem, Payload: a})
		}
	}
	if len(statuses) == 0 {
		return
	}
	if len(bad) == 0 {
		e.MarkSubsystem(hostCertSubsystem, false, health.StateOK, "", "")
		return
	}
	e.MarkSubsystem(hostCertSubsystem, false, health.StateDegraded, strings.Join(bad, "; "), "")
}

// update returns the alerts of the states that are new since the last
// look (each state once), and what is wrong now.
func (w *hostCertWatch) update(statuses []HostCertStatus) (alerts []events.AnomalyPayload, bad []string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	seen := map[string]bool{}
	for _, s := range statuses {
		seen[s.ResourceID] = true
		if s.State != HostCertOK && s.State != HostCertNone {
			bad = append(bad, s.Name+": "+s.Message)
		}
		if w.alerted[s.ResourceID] == s.State {
			continue
		}
		w.alerted[s.ResourceID] = s.State
		msg := fmt.Sprintf("ssh host certificate of %s: %s", s.Name, s.Message)
		switch s.State {
		case HostCertExpiring, HostCertStale:
			alerts = append(alerts, events.AnomalyPayload{Severity: string(events.SevWarn), Message: msg})
		case HostCertExpired:
			alerts = append(alerts, events.AnomalyPayload{Severity: string(events.SevError), Message: msg})
		}
	}
	for id := range w.alerted {
		if !seen[id] {
			delete(w.alerted, id)
		}
	}
	return alerts, bad
}

// hostCertEntry starts the secret-store entries that record issued host
// certificates (issue #21): the store is replicated, so every member sees
// what any member issued. The certificate is public; nothing secret is in
// the entry.
const hostCertEntry = "ssh-hc-"

func (e *Engine) recordHostCert(c storage.SSHHostCert) error {
	if e.conf.secrets.Dir == "" {
		if e.store == nil {
			return nil
		}
		return e.store.RecordSSHHostCert(context.Background(), c)
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return e.conf.secrets.Put(hostCertEntry+c.Serial, b)
}

// newestHostCerts is the newest certificate of each resource, from the
// shared entries and this member's records of before.
func (e *Engine) newestHostCerts(ctx context.Context) map[string]storage.SSHHostCert {
	out := map[string]storage.SSHHostCert{}
	if e.store != nil {
		old, err := e.store.NewestSSHHostCerts(ctx)
		if err != nil {
			log.Printf("access: host certificates: %v", err)
		}
		for id, c := range old {
			out[id] = c
		}
	}
	if e.conf.secrets.Dir == "" {
		return out
	}
	names, err := e.conf.secrets.List()
	if err != nil {
		log.Printf("access: host certificates: %v", err)
		return out
	}
	for _, n := range names {
		if !strings.HasPrefix(n, hostCertEntry) {
			continue
		}
		b, err := e.conf.secrets.Get(n)
		var c storage.SSHHostCert
		if err != nil || json.Unmarshal(b, &c) != nil {
			continue
		}
		if cur, ok := out[c.ResourceID]; !ok || c.ValidUntil.After(cur.ValidUntil) {
			out[c.ResourceID] = c
		}
	}
	return out
}
