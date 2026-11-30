package ddns

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// Timings of the loop (ADR 0035, DD2 and DD3).
const (
	// Every is how often each entry's address is looked at.
	Every = 60 * time.Second
	// LookupEvery is how often a lookup URL is asked at most.
	LookupEvery = 5 * time.Minute
	// DefaultRefresh is the update of an unchanged address.
	DefaultRefresh = 24 * time.Hour
	// StaleAfter is how long the published address may differ from the
	// current one before it is an ERROR.
	StaleAfter = 15 * time.Minute
)

// backoff is the wait after the n-th failure in a row.
var backoff = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute, 30 * time.Minute}

// Backoff is the wait after n failures in a row (n ≥ 1).
func Backoff(n int) time.Duration {
	if n < 1 {
		return 0
	}
	return backoff[min(n, len(backoff))-1]
}

// State is what the runner keeps of an entry, in SQLite
// (dynamic_dns_state), so a restart does not update again. It never
// holds a secret.
type State struct {
	// Fingerprint is of the entry and its credential (not the secret's
	// value: when and by whom it was set); a change updates once more and
	// lifts a stop.
	Fingerprint string `json:"fingerprint"`
	// Published is the address the names were last set to.
	Published string `json:"published,omitempty"`
	// Answer is the provider's last answer and Class what it meant.
	Answer string `json:"answer,omitempty"`
	Class  Class  `json:"class,omitempty"`
	// UpdatedAt is the last update that worked; AttemptAt the last one.
	UpdatedAt time.Time `json:"updated_at,omitzero"`
	AttemptAt time.Time `json:"attempt_at,omitzero"`
	// Failures in a row, and when the next try is due.
	Failures int       `json:"failures,omitempty"`
	NextTry  time.Time `json:"next_try,omitzero"`
	// Stopped: the provider said not to try again.
	Stopped bool `json:"stopped,omitempty"`
	// DifferSince is since when the published address is not the current
	// one.
	DifferSince time.Time `json:"differ_since,omitzero"`
}

// Status is an entry as the console shows it.
type Status struct {
	State
	// Role: "updates" (this node does), "partner" (the HA partner holds
	// the address and updates), "disabled", or "no address".
	Role string `json:"role"`
	// Current is the address the site has now.
	Current string `json:"current,omitempty"`
	// NextRefresh is when an unchanged address is updated again.
	NextRefresh time.Time `json:"next_refresh,omitzero"`
	// Warning says the address cannot be reached from outside (private,
	// CGNAT); Error why there is no address or no secret.
	Warning string `json:"warning,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Env is what the runner needs of the node.
type Env struct {
	Now func() time.Time
	// Holder says whether this node updates the entry: outside an HA pair
	// always, in one only the node that holds the addresses; why says
	// why not.
	Holder func(e *model.DynamicDNS) (holds bool, why string)
	// Address is the address the entry publishes now.
	Address func(ctx context.Context, e *model.DynamicDNS) (a Addrs, warn string, err error)
	// Secret is the entry's credential: its user name and value, and a
	// fingerprint of the credential object (not of the value).
	Secret func(e *model.DynamicDNS) (username, secret, fingerprint string, err error)
	// Send sends an update (Client.Update).
	Send func(ctx context.Context, r Request) Answer
	// Load, Save and Delete keep the states.
	Load   func(ctx context.Context) (map[string]State, error)
	Save   func(ctx context.Context, id string, st State) error
	Delete func(ctx context.Context, id string) error
	// Audit records one update; it never gets the secret.
	Audit func(ctx context.Context, actor string, e *model.DynamicDNS, old, now Addrs, a Answer)
	// Alert raises an alert (WARN, ERROR).
	Alert func(severity, msg string)
}

type lookupCache struct {
	at    time.Time
	addrs Addrs
	warn  string
	err   error
}

// Runner decides when each entry is updated and keeps its state.
type Runner struct {
	env Env
	// run is held while an update is decided and sent: by the loop and
	// by "Update now".
	run sync.Mutex

	mu      sync.Mutex
	loaded  bool
	states  map[string]State
	status  map[string]Status
	lookups map[string]lookupCache
	alerted map[string]string
}

// NewRunner is a runner on env.
func NewRunner(env Env) *Runner {
	if env.Now == nil {
		env.Now = time.Now
	}
	return &Runner{env: env, states: map[string]State{}, status: map[string]Status{}, lookups: map[string]lookupCache{}, alerted: map[string]string{}}
}

// Refresh is the entry's refresh interval.
func Refresh(e *model.DynamicDNS) time.Duration {
	if d, err := time.ParseDuration(e.Refresh); err == nil && d > 0 {
		return d
	}
	return DefaultRefresh
}

// Fingerprint is of the entry's configuration and its credential's
// fingerprint.
func Fingerprint(e *model.DynamicDNS, cred string) string {
	c := *e
	// What says when and by whom the entry was changed is not part of it.
	c.Meta = model.Meta{ID: e.ID}
	b, _ := json.Marshal(c)
	h := sha256.Sum256(append(b, []byte("\x00"+cred)...))
	return hex.EncodeToString(h[:12])
}

// Due says whether an entry is updated now, and why.
func Due(st State, fp string, cur Addrs, refresh time.Duration, now time.Time) (bool, string) {
	switch {
	case fp != st.Fingerprint:
		if st.Fingerprint == "" {
			return true, "first update"
		}
		return true, "the entry or its credential changed"
	case st.Stopped:
		return false, ""
	case st.Failures > 0:
		if now.Before(st.NextTry) {
			return false, ""
		}
		return true, "retry"
	case cur.String() != st.Published:
		return true, "the address changed"
	case now.Sub(st.UpdatedAt) >= refresh:
		return true, "refresh"
	}
	return false, ""
}

func (r *Runner) load(ctx context.Context) {
	if r.loaded || r.env.Load == nil {
		r.loaded = true
		return
	}
	m, err := r.env.Load(ctx)
	if err != nil {
		return // tried again on the next tick
	}
	r.mu.Lock()
	maps.Copy(r.states, m)
	r.mu.Unlock()
	r.loaded = true
}

// Tick looks at every entry once and updates those that are due.
func (r *Runner) Tick(ctx context.Context, entries []*model.DynamicDNS) {
	r.run.Lock()
	defer r.run.Unlock()
	r.load(ctx)
	keep := map[string]bool{}
	for _, e := range entries {
		keep[e.ID] = true
		r.tickOne(ctx, e, "system", false)
	}
	r.mu.Lock()
	var gone []string
	for id := range r.states {
		if !keep[id] {
			gone = append(gone, id)
		}
	}
	for _, id := range gone {
		delete(r.states, id)
		delete(r.lookups, id)
		delete(r.alerted, id)
	}
	for id := range r.status {
		if !keep[id] {
			delete(r.status, id)
		}
	}
	r.mu.Unlock()
	for _, id := range gone {
		if r.env.Delete != nil {
			_ = r.env.Delete(ctx, id)
		}
	}
}

// ErrNotHolder is "Update now" on a node that does not update the entry.
type ErrNotHolder struct{ Why string }

func (e ErrNotHolder) Error() string { return "this node does not update the entry: " + e.Why }

// UpdateNow updates an entry at once, whatever is due; actor is who asked.
func (r *Runner) UpdateNow(ctx context.Context, e *model.DynamicDNS, actor string) (Status, error) {
	r.run.Lock()
	defer r.run.Unlock()
	r.load(ctx)
	if !e.Enabled {
		return r.Status()[e.ID], fmt.Errorf("the entry is disabled")
	}
	if ok, why := r.env.Holder(e); !ok {
		return r.Status()[e.ID], ErrNotHolder{why}
	}
	r.tickOne(ctx, e, actor, true)
	st := r.Status()[e.ID]
	if st.Error != "" {
		return st, fmt.Errorf("%s", st.Error)
	}
	return st, nil
}

func (r *Runner) setStatus(id string, s Status) {
	r.mu.Lock()
	r.status[id] = s
	r.mu.Unlock()
}

func (r *Runner) tickOne(ctx context.Context, e *model.DynamicDNS, actor string, force bool) {
	now := r.env.Now()
	r.mu.Lock()
	st := r.states[e.ID]
	r.mu.Unlock()
	status := Status{State: st}
	if st.UpdatedAt.IsZero() {
		status.NextRefresh = time.Time{}
	} else {
		status.NextRefresh = st.UpdatedAt.Add(Refresh(e))
	}
	if !e.Enabled {
		status.Role = "disabled"
		r.setStatus(e.ID, status)
		return
	}
	if ok, why := r.env.Holder(e); !ok {
		status.Role, status.Error = "partner", why
		r.setStatus(e.ID, status)
		return
	}
	cur, warn, err := r.address(ctx, e, now)
	status.Warning = warn
	if err == nil && cur.Empty() {
		err = fmt.Errorf("the source has no %s address", familyWord(e.Family))
	}
	if err != nil {
		status.Role, status.Error = "no address", err.Error()
		r.setStatus(e.ID, status)
		return
	}
	status.Role, status.Current = "updates", cur.String()
	user, secret, credFP, err := r.env.Secret(e)
	if err != nil {
		status.Error = err.Error()
		r.setStatus(e.ID, status)
		return
	}
	fp := Fingerprint(e, credFP)
	due, _ := Due(st, fp, cur, Refresh(e), now)
	if fp != st.Fingerprint {
		st.Failures, st.Stopped, st.NextTry = 0, false, time.Time{}
	}
	if due || force {
		old := ParseAddrs(st.Published)
		a := r.env.Send(ctx, Request{Entry: e, Addrs: cur, Username: user, Secret: secret})
		a.Text = Redact(a.Text, user, secret, BasicAuth(user, secret))
		st.Fingerprint, st.AttemptAt, st.Answer, st.Class = fp, now, a.Text, a.Class
		switch {
		case a.Class.OK():
			st.Published, st.UpdatedAt = cur.String(), now
			st.Failures, st.NextTry, st.Stopped = 0, time.Time{}, false
		case a.Class == Stop:
			st.Failures++
			st.Stopped, st.NextTry = true, time.Time{}
		default:
			st.Failures++
			st.NextTry = now.Add(Backoff(st.Failures))
		}
		if r.env.Audit != nil {
			r.env.Audit(ctx, actor, e, old, cur, a)
		}
		r.alertAnswer(e, st)
	}
	if cur.String() != st.Published {
		if st.DifferSince.IsZero() {
			st.DifferSince = now
		}
	} else {
		st.DifferSince = time.Time{}
	}
	if !st.DifferSince.IsZero() && now.Sub(st.DifferSince) > StaleAfter {
		r.alertOnce(e.ID, "stale|"+st.DifferSince.String(), "ERROR",
			fmt.Sprintf("dynamic DNS %s: %s still point at %s; the address is %s since %s", e.Name, names(e), orNothing(st.Published), cur, st.DifferSince.Format(time.TimeOnly)))
	}
	r.mu.Lock()
	changed := r.states[e.ID] != st
	r.states[e.ID] = st
	r.mu.Unlock()
	if changed && r.env.Save != nil {
		_ = r.env.Save(ctx, e.ID, st)
	}
	status.State = st
	if !st.UpdatedAt.IsZero() {
		status.NextRefresh = st.UpdatedAt.Add(Refresh(e))
	}
	r.setStatus(e.ID, status)
}

// address is the entry's address now; a lookup is asked at most every
// LookupEvery.
func (r *Runner) address(ctx context.Context, e *model.DynamicDNS, now time.Time) (Addrs, string, error) {
	if e.AddressFrom != "lookup" {
		return r.env.Address(ctx, e)
	}
	r.mu.Lock()
	c, ok := r.lookups[e.ID]
	r.mu.Unlock()
	if ok && now.Sub(c.at) < LookupEvery {
		return c.addrs, c.warn, c.err
	}
	a, warn, err := r.env.Address(ctx, e)
	r.mu.Lock()
	r.lookups[e.ID] = lookupCache{at: now, addrs: a, warn: warn, err: err}
	r.mu.Unlock()
	return a, warn, err
}

// alertAnswer raises the alerts an answer calls for: WARN at the second
// failure in a row, ERROR on a stop.
func (r *Runner) alertAnswer(e *model.DynamicDNS, st State) {
	switch {
	case st.Stopped:
		r.alertOnce(e.ID, "stop|"+st.AttemptAt.String(), "ERROR",
			fmt.Sprintf("dynamic DNS %s: the provider refused the update (%s); nothing is sent until the entry or its credential changes", e.Name, st.Answer))
	case st.Failures == 2:
		r.alertOnce(e.ID, "fail2|"+st.AttemptAt.String(), "WARN",
			fmt.Sprintf("dynamic DNS %s: two updates in a row failed (%s); the next try is at %s", e.Name, st.Answer, st.NextTry.Format(time.TimeOnly)))
	}
}

func (r *Runner) alertOnce(id, key, sev, msg string) {
	r.mu.Lock()
	seen := r.alerted[id] == key
	r.alerted[id] = key
	r.mu.Unlock()
	if !seen && r.env.Alert != nil {
		r.env.Alert(sev, msg)
	}
}

// Status is every entry's status, by id.
func (r *Runner) Status() map[string]Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]Status, len(r.status))
	maps.Copy(out, r.status)
	return out
}

// Health is the subsystem's state: whether any entry is in trouble and
// which. any says there is an entry at all.
func (r *Runner) Health() (ok bool, msg string, any bool) {
	now := r.env.Now()
	var bad []string
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.status {
		any = true
		if s.Role != "updates" && s.Role != "no address" {
			continue
		}
		switch {
		case s.Stopped:
			bad = append(bad, "stopped: "+s.Answer)
		case s.Role == "no address":
			bad = append(bad, s.Error)
		case s.Failures >= 2:
			bad = append(bad, fmt.Sprintf("%d updates failed: %s", s.Failures, s.Answer))
		case !s.DifferSince.IsZero() && now.Sub(s.DifferSince) > StaleAfter:
			bad = append(bad, "the published address is stale")
		}
	}
	return len(bad) == 0, strings.Join(bad, "; "), any
}

func names(e *model.DynamicDNS) string { return strings.Join(e.Hostnames, ", ") }

func orNothing(s string) string {
	if s == "" {
		return "no address of this site"
	}
	return s
}

func familyWord(f string) string {
	switch f {
	case "ipv6":
		return "IPv6"
	case "both":
		return "IPv4 or IPv6"
	}
	return "IPv4"
}
