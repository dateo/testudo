package engine

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/model"
)

// credBook notes, on this node, when each credential's value was last
// handed to something that uses it, and which expiry warning was raised
// today. Neither is part of the model: both are this node's own and change
// far too often to be committed.
type credBook struct {
	mu     sync.Mutex
	used   map[string]time.Time
	warned map[string]string
}

func (b *credBook) use(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.used == nil {
		b.used = map[string]time.Time{}
	}
	b.used[id] = time.Now().UTC()
}

// warn reports whether the warning key of a credential is new today.
func (b *credBook) warn(id, key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.warned == nil {
		b.warned = map[string]string{}
	}
	if b.warned[id] == key {
		return false
	}
	b.warned[id] = key
	return true
}

// forget drops what the book holds of credentials that are gone.
func (b *credBook) forget(keep map[string]bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for id := range b.used {
		if !keep[id] {
			delete(b.used, id)
		}
	}
	for id := range b.warned {
		if !keep[id] {
			delete(b.warned, id)
		}
	}
}

// credentialRuntime says when this node last used each credential.
func (e *Engine) credentialRuntime() map[string]any {
	e.conf.creds.mu.Lock()
	defer e.conf.creds.mu.Unlock()
	out := map[string]any{}
	for id, t := range e.conf.creds.used {
		out[id] = map[string]any{"last_used": t}
	}
	return out
}

// credentialDaysLeft is how many days a credential still works: its
// expires date is the last day it does (0 is today, below 0 expired).
func credentialDaysLeft(expires string, now time.Time) (int, bool) {
	day, err := time.ParseInLocation("2006-01-02", expires, now.Location())
	if err != nil {
		return 0, false
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return int(math.Round(day.Sub(today).Hours() / 24)), true
}

// credentialExpiry raises an alert for each credential in use that expires
// within two weeks (WARN) or by tomorrow (ERROR), once a day.
func (e *Engine) credentialExpiry(st *confstore.State, now time.Time) {
	if st == nil {
		return
	}
	e.conf.creds.forget(credentialIDs(st))
	for _, o := range st.List(model.KindCredential) {
		c := o.(*model.Credential)
		if c.Expires == "" {
			continue
		}
		left, ok := credentialDaysLeft(c.Expires, now)
		if !ok || left > 14 {
			continue
		}
		uses := st.UsedBy(model.KindCredential, c.ID)
		if len(uses) == 0 {
			continue
		}
		names := make([]string, 0, len(uses))
		for _, u := range uses {
			names = append(names, u.Name)
		}
		users := strings.Join(names, ", ")
		sev := events.SevWarn
		if left <= 1 {
			sev = events.SevError
		}
		if !e.conf.creds.warn(c.ID, string(sev)+"|"+now.Format("2006-01-02")) {
			continue
		}
		var msg string
		switch {
		case left < 0:
			msg = fmt.Sprintf("credential %s expired on %s; %s can no longer use it: replace its value and its expiry", c.Name, c.Expires, users)
		case left == 0:
			msg = fmt.Sprintf("credential %s expires today; used by %s", c.Name, users)
		case left == 1:
			msg = fmt.Sprintf("credential %s expires tomorrow; used by %s", c.Name, users)
		default:
			msg = fmt.Sprintf("credential %s expires in %d days (%s); used by %s", c.Name, left, c.Expires, users)
		}
		if e.bus != nil {
			e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "credentials",
				Payload: events.AnomalyPayload{Severity: string(sev), Message: msg}})
		}
	}
}
