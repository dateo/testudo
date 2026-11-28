package ddns

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// world is a node for the runner: a clock, an address, a credential, a
// provider that answers what it is told, and a database.
type world struct {
	mu      sync.Mutex
	now     time.Time
	addr    Addrs
	addrErr error
	holder  bool
	credFP  string
	answer  Class
	sent    []Request
	asked   int
	db      map[string]State
	audits  []string
	alerts  []string
}

func newWorld() *world {
	return &world{now: time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC), addr: Addrs{V4: v4}, holder: true, credFP: "c1", answer: Good, db: map[string]State{}}
}

func (w *world) env() Env {
	return Env{
		Now:    func() time.Time { w.mu.Lock(); defer w.mu.Unlock(); return w.now },
		Holder: func(*model.DynamicDNS) (bool, string) { return w.holder, "the HA partner holds the addresses" },
		Address: func(context.Context, *model.DynamicDNS) (Addrs, string, error) {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.asked++
			return w.addr, "", w.addrErr
		},
		Secret: func(*model.DynamicDNS) (string, string, string, error) { return "alice", secret, w.credFP, nil },
		Send: func(_ context.Context, r Request) Answer {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.sent = append(w.sent, r)
			return Answer{Class: w.answer, Text: fmt.Sprintf("%s %s (token %s)", w.answer, r.Addrs, secret)}
		},
		Load: func(context.Context) (map[string]State, error) {
			out := map[string]State{}
			for k, v := range w.db {
				out[k] = v
			}
			return out, nil
		},
		Save:   func(_ context.Context, id string, st State) error { w.db[id] = st; return nil },
		Delete: func(_ context.Context, id string) error { delete(w.db, id); return nil },
		Audit: func(_ context.Context, actor string, e *model.DynamicDNS, old, now Addrs, a Answer) {
			w.audits = append(w.audits, fmt.Sprintf("%s %s %s→%s %s %s", actor, strings.Join(e.Hostnames, ","), old, now, a.Class, a.Text))
		},
		Alert: func(sev, msg string) { w.alerts = append(w.alerts, sev+" "+msg) },
	}
}

func (w *world) advance(d time.Duration) { w.mu.Lock(); w.now = w.now.Add(d); w.mu.Unlock() }

func entry() *model.DynamicDNS {
	return &model.DynamicDNS{Meta: model.Meta{ID: "e1", Name: "home"}, Enabled: true, Provider: "dyndns2", Server: "https://x/nic/update", Hostnames: []string{"home.example.org"}}
}

func TestRunnerUpdatesOncePerChange(t *testing.T) {
	w := newWorld()
	r := NewRunner(w.env())
	e := entry()
	ctx := context.Background()
	r.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 1 {
		t.Fatalf("first tick: %d updates", len(w.sent))
	}
	// Nothing changed: nothing sent, for a day less a minute.
	for range 60 {
		w.advance(time.Minute)
		r.Tick(ctx, []*model.DynamicDNS{e})
	}
	if len(w.sent) != 1 {
		t.Fatalf("no change made %d updates", len(w.sent)-1)
	}
	// The address changes: one update, at the next tick.
	w.addr = Addrs{V4: v4.Next()}
	w.advance(Every)
	r.Tick(ctx, []*model.DynamicDNS{e})
	r.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 2 || w.sent[1].Addrs.V4 != v4.Next() {
		t.Fatalf("after a change: %d updates", len(w.sent))
	}
	st := r.Status()["e1"]
	if st.Role != "updates" || st.Published != v4.Next().String() || st.Current != st.Published || st.Class != Good {
		t.Fatalf("%+v", st)
	}
	// Audited with the names and both addresses, never the secret.
	if len(w.audits) != 2 || !strings.Contains(w.audits[1], "system home.example.org 198.51.100.7→198.51.100.8 good") {
		t.Fatalf("%v", w.audits)
	}
	for _, a := range w.audits {
		if strings.Contains(a, secret) {
			t.Fatalf("secret in the audit: %s", a)
		}
	}
	if strings.Contains(st.Answer, secret) || strings.Contains(w.db["e1"].Answer, secret) {
		t.Fatal("secret in the state")
	}
}

func TestRunnerRefresh(t *testing.T) {
	w := newWorld()
	r := NewRunner(w.env())
	e := entry()
	e.Refresh = "2h"
	ctx := context.Background()
	r.Tick(ctx, []*model.DynamicDNS{e})
	w.advance(2*time.Hour - time.Second)
	r.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 1 {
		t.Fatal("refreshed early")
	}
	w.advance(time.Second)
	r.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 2 {
		t.Fatal("not refreshed")
	}
	if st := r.Status()["e1"]; !st.NextRefresh.Equal(w.now.Add(2 * time.Hour)) {
		t.Fatalf("next refresh %v", st.NextRefresh)
	}
}

func TestRunnerBackoff(t *testing.T) {
	w := newWorld()
	w.answer = Retry
	r := NewRunner(w.env())
	e := entry()
	ctx := context.Background()
	// Ticks every 30 s for an hour: tries at 0, +1, +3, +8, +18, +48 min.
	var at []time.Duration
	start := w.now
	for i := 0; i <= 120; i++ {
		n := len(w.sent)
		r.Tick(ctx, []*model.DynamicDNS{e})
		if len(w.sent) > n {
			at = append(at, w.now.Sub(start))
		}
		w.advance(30 * time.Second)
	}
	want := []time.Duration{0, time.Minute, 3 * time.Minute, 8 * time.Minute, 18 * time.Minute, 48 * time.Minute}
	if fmt.Sprint(at) != fmt.Sprint(want) {
		t.Fatalf("tries at %v, want %v", at, want)
	}
	// WARN once, at the second failure; ERROR once the name has been
	// without the address for 15 minutes.
	if len(w.alerts) != 2 || !strings.HasPrefix(w.alerts[0], "WARN dynamic DNS home: two updates in a row failed") ||
		!strings.HasPrefix(w.alerts[1], "ERROR dynamic DNS home: home.example.org still point at no address of this site") {
		t.Fatalf("%v", w.alerts)
	}
	// It works again: the failures are forgotten.
	w.answer = Good
	w.advance(30 * time.Minute)
	r.Tick(ctx, []*model.DynamicDNS{e})
	if st := r.Status()["e1"]; st.Failures != 0 || st.Class != Good {
		t.Fatalf("%+v", st)
	}
	if ok, _, _ := r.Health(); !ok {
		t.Fatal("unhealthy after recovery")
	}
}

func TestRunnerStopsAndResumes(t *testing.T) {
	w := newWorld()
	w.answer = Stop
	r := NewRunner(w.env())
	e := entry()
	ctx := context.Background()
	r.Tick(ctx, []*model.DynamicDNS{e})
	// Neither time nor a new address sends again.
	w.addr = Addrs{V4: v4.Next()}
	for range 100 {
		w.advance(time.Hour)
		r.Tick(ctx, []*model.DynamicDNS{e})
	}
	if len(w.sent) != 1 {
		t.Fatalf("%d updates after a stop", len(w.sent))
	}
	if st := r.Status()["e1"]; !st.Stopped {
		t.Fatalf("%+v", st)
	}
	if ok, msg, _ := r.Health(); ok || !strings.Contains(msg, "stopped") {
		t.Fatalf("health %v %q", ok, msg)
	}
	if !strings.HasPrefix(w.alerts[0], "ERROR dynamic DNS home: the provider refused the update") {
		t.Fatalf("%v", w.alerts)
	}
	// The credential gets a new value: one update, and it works.
	w.answer = Good
	w.credFP = "c2"
	r.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 2 || r.Status()["e1"].Stopped {
		t.Fatalf("not resumed: %d", len(w.sent))
	}
	// So does a change of the entry.
	w.answer = Stop
	w.addr = Addrs{V4: v4}
	w.advance(time.Minute)
	r.Tick(ctx, []*model.DynamicDNS{e})
	w.answer = Good
	e.Hostnames = append(e.Hostnames, "nas.example.org")
	r.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 4 || r.Status()["e1"].Stopped {
		t.Fatalf("an entry change did not resume: %d", len(w.sent))
	}
}

func TestRunnerEntryChangeUpdatesOnce(t *testing.T) {
	w := newWorld()
	r := NewRunner(w.env())
	e := entry()
	ctx := context.Background()
	r.Tick(ctx, []*model.DynamicDNS{e})
	e2 := *e
	e2.TTL = 300
	e2.Meta.Version, e2.Meta.UpdatedBy = 7, "bob" // who and when do not count
	r.Tick(ctx, []*model.DynamicDNS{&e2})
	r.Tick(ctx, []*model.DynamicDNS{&e2})
	if len(w.sent) != 2 {
		t.Fatalf("%d updates", len(w.sent))
	}
	e3 := e2
	e3.Meta.Version = 8
	r.Tick(ctx, []*model.DynamicDNS{&e3})
	if len(w.sent) != 2 {
		t.Fatal("a version bump alone updated")
	}
}

func TestRunnerHolderOnly(t *testing.T) {
	w := newWorld()
	w.holder = false
	r := NewRunner(w.env())
	e := entry()
	ctx := context.Background()
	r.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 0 || w.asked != 0 {
		t.Fatal("the partner updated or looked")
	}
	if st := r.Status()["e1"]; st.Role != "partner" {
		t.Fatalf("%+v", st)
	}
	if _, err := r.UpdateNow(ctx, e, "bob"); !errors.As(err, new(ErrNotHolder)) {
		t.Fatalf("update now on the partner: %v", err)
	}
	// Failover: this node holds the addresses now and updates.
	w.holder = true
	r.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 1 {
		t.Fatal("the new holder did not update")
	}
}

func TestRunnerRestartDoesNotUpdateAgain(t *testing.T) {
	w := newWorld()
	ctx := context.Background()
	e := entry()
	NewRunner(w.env()).Tick(ctx, []*model.DynamicDNS{e})
	w.advance(time.Hour)
	r2 := NewRunner(w.env())
	r2.Tick(ctx, []*model.DynamicDNS{e})
	if len(w.sent) != 1 {
		t.Fatalf("a restart updated again: %d", len(w.sent))
	}
	if st := r2.Status()["e1"]; st.Published != v4.String() {
		t.Fatalf("%+v", st)
	}
	// A deleted entry's state goes.
	r2.Tick(ctx, nil)
	if _, ok := w.db["e1"]; ok {
		t.Fatal("state of a deleted entry kept")
	}
}

func TestRunnerUpdateNow(t *testing.T) {
	w := newWorld()
	r := NewRunner(w.env())
	e := entry()
	ctx := context.Background()
	r.Tick(ctx, []*model.DynamicDNS{e})
	st, err := r.UpdateNow(ctx, e, "bob")
	if err != nil || len(w.sent) != 2 || st.Class != Good {
		t.Fatalf("%v %d", err, len(w.sent))
	}
	if !strings.HasPrefix(w.audits[1], "bob ") {
		t.Fatalf("not audited as bob: %v", w.audits)
	}
	e.Enabled = false
	if _, err := r.UpdateNow(ctx, e, "bob"); err == nil {
		t.Fatal("updated a disabled entry")
	}
}

func TestRunnerLookupEveryFiveMinutes(t *testing.T) {
	w := newWorld()
	r := NewRunner(w.env())
	e := entry()
	e.AddressFrom, e.LookupURL = "lookup", "https://ip.example/"
	ctx := context.Background()
	for range 10 {
		r.Tick(ctx, []*model.DynamicDNS{e})
		w.advance(Every)
	}
	if w.asked != 2 {
		t.Fatalf("asked %d times in 10 minutes", w.asked)
	}
}

func TestRunnerStaleIsAnError(t *testing.T) {
	w := newWorld()
	r := NewRunner(w.env())
	e := entry()
	ctx := context.Background()
	r.Tick(ctx, []*model.DynamicDNS{e})
	w.answer = Retry
	w.addr = Addrs{V4: v4.Next()}
	for range 20 {
		w.advance(Every)
		r.Tick(ctx, []*model.DynamicDNS{e})
	}
	var errs int
	for _, a := range w.alerts {
		if strings.HasPrefix(a, "ERROR dynamic DNS home: home.example.org still point at 198.51.100.7") {
			errs++
		}
	}
	if errs != 1 {
		t.Fatalf("%v", w.alerts)
	}
	if ok, _, any := r.Health(); ok || !any {
		t.Fatal("healthy while stale")
	}
}

func TestRunnerNoAddress(t *testing.T) {
	w := newWorld()
	w.addr = Addrs{}
	r := NewRunner(w.env())
	r.Tick(context.Background(), []*model.DynamicDNS{entry()})
	if len(w.sent) != 0 {
		t.Fatal("sent without an address")
	}
	if st := r.Status()["e1"]; st.Role != "no address" || st.Error == "" {
		t.Fatalf("%+v", st)
	}
}

func TestBackoff(t *testing.T) {
	for n, want := range map[int]time.Duration{1: time.Minute, 2: 2 * time.Minute, 3: 5 * time.Minute, 4: 10 * time.Minute, 5: 30 * time.Minute, 9: 30 * time.Minute} {
		if got := Backoff(n); got != want {
			t.Errorf("Backoff(%d) = %v", n, got)
		}
	}
}
