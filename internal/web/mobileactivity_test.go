package web

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/push"
	"github.com/dateo/testudo/internal/storage"
)

// activitySenderFake records Live Activity pushes as token|state|ends|end.
type activitySenderFake struct {
	fakeSender
	acts []string
}

func (f *activitySenderFake) SendActivity(_ context.Context, d push.Device, a push.Activity) push.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	ends := int64(0)
	if !a.EndsAt.IsZero() {
		ends = a.EndsAt.Unix()
	}
	f.acts = append(f.acts, fmt.Sprintf("%s|%s|%d|%v", d.Token, a.State, ends, a.End))
	return push.Result{OK: true, Status: 200}
}

func (f *activitySenderFake) takeActs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.acts
	f.acts = nil
	return out
}

// TestLiveActivityPushes: a phone registers its Live Activity for its own
// grant only; the node pushes the grant's state once per change, ends the
// activity when the grant ends and then forgets the registration. A push
// names no resource.
func TestLiveActivityPushes(t *testing.T) {
	s, _ := mobileServer(t)
	ph, tok := pairedPhone(t, s, "alice-phone")
	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := accessFakes{res: storage.PAMResource{ID: "db1", Name: "prod-db", Kind: "host", CIDR: "10.0.0.5/32", Proto: "tcp"}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})
	snd := &activitySenderFake{fakeSender: fakeSender{gone: map[string]bool{}}}
	s.push.config = func() (push.Config, bool, error) { return push.Config{KeyID: "K", TeamID: "T"}, true, nil }
	s.push.newSender = func(push.Config) (pushSender, error) { return snd, nil }
	ctx := context.Background()

	start := time.Now().Add(-time.Minute).UTC().Truncate(time.Second)
	end := start.Add(time.Hour)
	grant := func(id, user, state string) {
		t.Helper()
		if err := db.UpsertPAMGrant(ctx, storage.PAMGrant{ID: id, User: user, ResourceID: "db1", State: state, StartsAt: start, EndsAt: end}); err != nil {
			t.Fatal(err)
		}
	}
	grant("ga", "alice", pam.StateActive)
	grant("gb", "bob", pam.StateActive)

	tokenA := strings.Repeat("cd", 32)
	register := func(grantID string) int {
		return do(t, s, bearerJSON("PUT", "/api/v1/me/devices/current/activity", tok,
			map[string]any{"push_token": tokenA, "environment": "sandbox", "grant_id": grantID}), nil)
	}
	if c := register("ga"); c != 409 {
		t.Fatalf("register with push off: %d, want 409", c)
	}
	_ = s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobilePushEnabled = true })
	if c := register("gb"); c != 404 {
		t.Fatalf("register for bob's grant: %d, want 404", c)
	}
	if c := register("ga"); c != 204 {
		t.Fatalf("register: %d", c)
	}
	raw, err := s.Engine.LocalSecrets().Get(mobileActivityEntry + ph.id)
	if err != nil {
		t.Fatal("the registration is not in the secret store")
	}
	var doc mobileActivityDoc
	if json.Unmarshal(raw, &doc) != nil || doc.GrantID != "ga" || doc.Token != tokenA {
		t.Fatalf("kept %s", raw)
	}

	s.pushRound(ctx, time.Now())
	want := fmt.Sprintf("%s|active|%d|false", tokenA, end.Unix())
	if got := snd.takeActs(); len(got) != 1 || got[0] != want {
		t.Fatalf("in force: %v, want [%s]", got, want)
	}
	s.pushRound(ctx, time.Now())
	if got := snd.takeActs(); len(got) != 0 {
		t.Fatalf("pushed twice without a change: %v", got)
	}

	grant("ga", "alice", pam.StateRevoked)
	s.pushRound(ctx, time.Now())
	if got := snd.takeActs(); len(got) != 1 || !strings.Contains(got[0], "|ended|") || !strings.HasSuffix(got[0], "|true") {
		t.Fatalf("ended: %v", got)
	}
	if s.Engine.LocalSecrets().Has(mobileActivityEntry + ph.id) {
		t.Fatal("an ended activity is still registered")
	}
	s.pushRound(ctx, time.Now())
	if got := snd.takeActs(); len(got) != 0 {
		t.Fatalf("pushed after the end: %v", got)
	}

	// Unregistering works with push off, too.
	if c := register("gb"); c != 404 {
		t.Fatalf("bob's grant again: %d", c)
	}
	if c := do(t, s, bearerJSON("DELETE", "/api/v1/me/devices/current/activity", tok, nil), nil); c != 204 {
		t.Fatalf("unregister: %d", c)
	}
}

// TestActivityPayloadNamesNothing: the push is the state, the end and the
// APNs fields; an ended activity leaves the lock screen later.
func TestActivityPayloadNamesNothing(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	end := now.Add(30 * time.Minute)
	p := push.ActivityPayload(push.Activity{State: "active", EndsAt: end}, now)
	b, _ := json.Marshal(p)
	want := fmt.Sprintf(`{"aps":{"content-state":{"ends_at":%d,"state":"active"},"event":"update","stale-date":%d,"timestamp":%d}}`, end.Unix(), end.Unix(), now.Unix())
	if string(b) != want {
		t.Fatalf("active:\n got %s\nwant %s", b, want)
	}
	p = push.ActivityPayload(push.Activity{State: "ended", End: true}, now)
	aps := p["aps"].(map[string]any)
	if aps["event"] != "end" || aps["dismissal-date"] != now.Add(15*time.Minute).Unix() {
		t.Fatalf("ended: %v", aps)
	}
}
