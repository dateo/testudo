package web

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/push"
	"github.com/dateo/testudo/internal/storage"
)

type fakeSender struct {
	mu   sync.Mutex
	sent []string // handle|collapse
	acts []string // handle|state|ends|end
	gone map[string]bool
}

func (f *fakeSender) Send(_ context.Context, d push.Device, collapse string) push.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, d.Token+"|"+collapse)
	if f.gone[d.Token] {
		return push.Result{Status: 410, Reason: "Unregistered", Gone: true}
	}
	return push.Result{OK: true, Status: 200}
}

// Handle is the relay's: here the token with h- before it.
func (f *fakeSender) Handle(_ context.Context, token, _, _ string) (string, int, error) {
	return "h-" + token, 200, nil
}

func (f *fakeSender) SendActivity(_ context.Context, d push.Device, a push.Activity) push.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	ends := int64(0)
	if !a.EndsAt.IsZero() {
		ends = a.EndsAt.Unix()
	}
	f.acts = append(f.acts, fmt.Sprintf("%s|%s|%d|%v", d.Token, a.State, ends, a.End))
	return push.Result{OK: true, Status: 200}
}

func (f *fakeSender) takeActs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.acts
	f.acts = nil
	return out
}

func (f *fakeSender) take() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sent
	f.sent = nil
	return out
}

// TestPushRounds: a registered phone is told once about each new notice of
// its user, not about others' news, not at the first round after a start,
// and its registration goes when APNs says the token is gone.
func TestPushRounds(t *testing.T) {
	s, _ := mobileServer(t)
	ph, tok := pairedPhone(t, s, "alice-phone")
	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := accessFakes{res: storage.PAMResource{ID: "db1", Name: "prod-db", Kind: "host", CIDR: "10.0.0.5/32", Proto: "tcp"}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})
	snd := &fakeSender{gone: map[string]bool{}}
	on := true
	s.push.config = func() (string, bool, error) { return "https://relay.test", on, nil }
	s.push.newSender = func(context.Context, string) (pushSender, error) { return snd, nil }

	apns := strings.Repeat("ab", 32)
	handle := "h-" + apns
	_ = s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobilePushEnabled = true })
	if c := do(t, s, bearerJSON("PUT", "/api/v1/me/devices/current/push", tok, map[string]any{"apns_token": apns, "environment": "sandbox"}), nil); c != 204 {
		t.Fatalf("register: %d", c)
	}
	ctx := context.Background()
	event := func(id, user, action string) {
		t.Helper()
		if err := db.UpsertPAMGrant(ctx, storage.PAMGrant{ID: id, User: user, ResourceID: "db1", State: pam.StateDenied}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.AppendAccessEvent(ctx, storage.AccessEvent{TS: time.Now(), Actor: "root", Action: action, GrantID: id}); err != nil {
			t.Fatal(err)
		}
	}

	// Old news at the start: noted, not sent.
	event("g0", "alice", "denied")
	s.pushRound(ctx, time.Now())
	if got := snd.take(); len(got) != 0 {
		t.Fatalf("the first round sent %v", got)
	}
	// Bob's news is not alice's.
	time.Sleep(2 * time.Millisecond)
	event("g1", "bob", "denied")
	s.pushRound(ctx, time.Now())
	if got := snd.take(); len(got) != 0 {
		t.Fatalf("bob's news went to alice's phone: %v", got)
	}
	// Hers: once.
	time.Sleep(2 * time.Millisecond)
	event("g2", "alice", "denied")
	s.pushRound(ctx, time.Now())
	got := snd.take()
	if len(got) != 1 || !strings.HasPrefix(got[0], handle+"|") || !strings.HasSuffix(got[0], "-denied") {
		t.Fatalf("alice's news: %v", got)
	}
	s.pushRound(ctx, time.Now())
	if got := snd.take(); len(got) != 0 {
		t.Fatalf("told twice: %v", got)
	}
	// Push off: nothing.
	on = false
	time.Sleep(2 * time.Millisecond)
	event("g3", "alice", "denied")
	s.pushRound(ctx, time.Now())
	if got := snd.take(); len(got) != 0 {
		t.Fatalf("sent with push off: %v", got)
	}
	// On again, the token is gone: the registration goes.
	on = true
	snd.gone[handle] = true
	s.pushRound(ctx, time.Now())
	if got := snd.take(); len(got) != 1 {
		t.Fatalf("g3 after push came back: %v", got)
	}
	if s.Engine.LocalSecrets().Has(mobilePushEntry + ph.id) {
		t.Fatal("a gone token is still registered")
	}
}
