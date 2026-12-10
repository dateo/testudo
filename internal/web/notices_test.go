package web

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// TestBuildNotices: each caller sees only their own grants' news, an
// approver also the pending requests of others; since cuts what was seen.
func TestBuildNotices(t *testing.T) {
	now := time.Unix(1796551200, 0)
	at := func(min int) time.Time { return now.Add(time.Duration(min) * time.Minute) }
	a := pam.Activity{
		Resources: map[string]string{"db1": "prod-db", "web": "web-1"},
		Grants: []storage.PAMGrant{
			{ID: "g1", User: "bob", ResourceID: "db1", State: pam.StatePending, TTL: 3600, Justification: "deploy", RequestedAt: at(-30)},
			{ID: "g2", User: "alice", ResourceID: "db1", State: pam.StateActive, StartsAt: at(-55), EndsAt: at(5)},
			{ID: "g3", User: "alice", ResourceID: "web", State: pam.StateDenied, EndReason: "not now"},
			{ID: "g4", User: "alice", ResourceID: "web", State: pam.StateRevoked, EndReason: "incident closed"},
			{ID: "g5", User: "carol", ResourceID: "web", State: pam.StateActive, EndsAt: at(3)},
			{ID: "g6", User: "bob", ResourceID: "web", State: pam.StateDenied},
		},
		Events: []storage.AccessEvent{
			{ID: 9, TS: at(-1), Actor: "root", Action: pam.StateRevoked, GrantID: "g4"},
			{ID: 8, TS: at(-10), Actor: "root", Action: "denied", GrantID: "g3"},
			{ID: 7, TS: at(-30), Actor: "bob", Action: "requested", GrantID: "g1"},
			{ID: 6, TS: at(-40), Actor: "bob", Action: "requested", GrantID: "g6"},
			{ID: 5, TS: at(-55), Actor: "root", Action: "activated", GrantID: "g2"},
			{ID: 4, TS: at(-55), Actor: "carol", Action: "activated", GrantID: "g5"},
			{ID: 1, TS: now.Add(-8 * 24 * time.Hour), Actor: "root", Action: "activated", GrantID: "g2"},
		},
	}
	kinds := func(ns []notice) string {
		var k []string
		for _, n := range ns {
			k = append(k, n.Kind+":"+n.GrantID)
		}
		return strings.Join(k, " ")
	}

	alice := buildNotices(a, pam.Subject{Name: "alice", Role: auth.RoleApprover}, "", now)
	// Newest first: ended (g4), ending (g2, from 10 min before its end),
	// denied (g3), the request of bob still pending (g1), granted (g2).
	// Not carol's grant, not bob's decided request, not the old event.
	if got, want := kinds(alice), "ended:g4 ending:g2 denied:g3 request:g1 granted:g2"; got != want {
		t.Fatalf("alice: %s, want %s", got, want)
	}
	if alice[0].Body != "web-1 was ended by root: incident closed" || alice[1].Body != "prod-db ends in 5 min" ||
		alice[2].Body != "web-1 was denied by root: not now" || alice[3].Body != "bob asks for prod-db for 1 h: deploy" || alice[4].Body != "prod-db is open for you, for 1 h" {
		t.Fatalf("bodies: %+v", alice)
	}
	// A viewer gets no requests of others.
	if got := kinds(buildNotices(a, pam.Subject{Name: "alice", Role: auth.RoleOperator}, "", now)); strings.Contains(got, "request") {
		t.Fatalf("an operator sees requests: %s", got)
	}
	// since: only what is newer.
	if got := kinds(buildNotices(a, pam.Subject{Name: "alice", Role: auth.RoleApprover}, alice[2].ID, now)); got != "ended:g4 ending:g2" {
		t.Fatalf("since %s: %s", alice[2].ID, got)
	}
	// Ending someone else's grant is no news for the one who ended it.
	if got := kinds(buildNotices(a, pam.Subject{Name: "root", Role: auth.RoleAdmin}, "", now)); strings.Contains(got, "ended") {
		t.Fatalf("root: %s", got)
	}
	// One's own revoke is news to one's phone: it ended in the browser,
	// and the phone has to drop the routes.
	own := a
	own.Events = append([]storage.AccessEvent{}, a.Events...)
	for i := range own.Events {
		if own.Events[i].GrantID == "g4" {
			own.Events[i].Actor = "alice"
		}
	}
	if ns := buildNotices(own, pam.Subject{Name: "alice", Role: auth.RoleApprover}, "", now); len(ns) == 0 || ns[0].Kind != "ended" || ns[0].Body != "web-1 was ended by you: incident closed" {
		t.Fatalf("alice's own revoke: %+v", ns)
	}
}

// TestPostureNotices (ADR 0043): a grant paused because the phone fell
// below the policy's device step is news for its user, with the reason;
// when it resumes, that is news too; nobody else hears of it.
func TestPostureNotices(t *testing.T) {
	now := time.Unix(1796551200, 0)
	a := pam.Activity{
		Resources: map[string]string{"db1": "prod-db"},
		Grants:    []storage.PAMGrant{{ID: "g1", User: "alice", ResourceID: "db1", State: pam.StateActive, EndsAt: now.Add(time.Hour)}},
		Events: []storage.AccessEvent{
			{ID: 3, TS: now.Add(-time.Minute), Actor: "system", Action: "resumed", GrantID: "g1"},
			{ID: 2, TS: now.Add(-5 * time.Minute), Actor: "system", Action: "paused", GrantID: "g1", Detail: "ios 16.7 is older than 17.4"},
		},
	}
	ns := buildNotices(a, pam.Subject{Name: "alice", Role: auth.RoleOperator}, "", now)
	if len(ns) != 2 || ns[0].Kind != "resumed" || ns[1].Kind != "paused" || ns[1].Title != "Access paused" ||
		ns[1].Body != "prod-db is paused: ios 16.7 is older than 17.4. It comes back on its own once the policy lets you in again." {
		t.Fatalf("alice: %+v", ns)
	}
	if ns := buildNotices(a, pam.Subject{Name: "bob", Role: auth.RoleApprover}, "", now); len(ns) != 0 {
		t.Fatalf("bob hears of alice's pause: %+v", ns)
	}
}

// TestNoticesRoute: a phone reads its notices; since is checked.
func TestNoticesRoute(t *testing.T) {
	s, _ := mobileServer(t)
	_, tok := pairedPhone(t, s, "alice-phone")
	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := accessFakes{res: storage.PAMResource{ID: "db1", Name: "prod-db", Kind: "host", CIDR: "10.0.0.5/32", Proto: "tcp"}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})
	ctx := context.Background()
	if err := db.UpsertPAMGrant(ctx, storage.PAMGrant{ID: "g1", User: "alice", ResourceID: "db1", State: pam.StateDenied, EndReason: "no"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AppendAccessEvent(ctx, storage.AccessEvent{TS: time.Now(), Actor: "root", Action: "denied", GrantID: "g1"}); err != nil {
		t.Fatal(err)
	}
	var list []notice
	if c := do(t, s, bearer("GET", "/api/v1/me/notices", tok), &list); c != 200 || len(list) != 1 || list[0].Kind != "denied" || list[0].Body != "prod-db was denied by root: no" {
		t.Fatalf("notices: %d %+v", c, list)
	}
	if c := do(t, s, bearer("GET", "/api/v1/me/notices?since="+list[0].ID, tok), &list); c != 200 || list == nil || len(list) != 0 {
		t.Fatalf("since the newest: %d %+v", c, list)
	}
	if c := do(t, s, bearer("GET", "/api/v1/me/notices?since=yesterday", tok), nil); c != 400 {
		t.Fatalf("a bad since: %d", c)
	}
}

// TestStartedNotice (ADR 0045): a grant that waited and comes into force
// is news for its user, as a grant, so the app refreshes its tunnel; a
// grant that has to wait says so with its time.
func TestStartedNotice(t *testing.T) {
	now := time.Unix(1796551200, 0)
	a := pam.Activity{
		Resources: map[string]string{"db1": "prod-db"},
		Grants:    []storage.PAMGrant{{ID: "g1", User: "alice", ResourceID: "db1", State: pam.StateActive, TTL: 3600, StartsAt: now, EndsAt: now.Add(time.Hour)}},
		Events: []storage.AccessEvent{
			{ID: 2, TS: now, Actor: "system", Action: "started", GrantID: "g1"},
			{ID: 1, TS: now.Add(-time.Minute), Actor: "system", Action: "waiting", GrantID: "g1"},
		},
	}
	got := buildNotices(a, pam.Subject{Name: "alice", Role: auth.RoleOperator}, "", now)
	if len(got) != 2 || got[0].Kind != "granted" || got[0].Body != "prod-db is open for you now, for 1 h" ||
		got[1].Kind != "waiting" || !strings.Contains(got[1].Body, "its 1 h start then") {
		t.Fatalf("notices: %+v", got)
	}
}

// A revoke without a reason does not name the revoker twice (#147).
func TestRevokeNoticeWithoutReason(t *testing.T) {
	now := time.Unix(1796551200, 0)
	a := pam.Activity{
		Resources: map[string]string{"web": "web-1"},
		Grants:    []storage.PAMGrant{{ID: "g1", User: "alice", ResourceID: "web", State: pam.StateRevoked, EndReason: "revoked by bob"}},
		Events:    []storage.AccessEvent{{ID: 1, TS: now.Add(-time.Minute), Actor: "bob", Action: pam.StateRevoked, GrantID: "g1"}},
	}
	ns := buildNotices(a, pam.Subject{Name: "alice", Role: auth.RoleViewer}, "", now)
	if len(ns) != 1 || ns[0].Body != "web-1 was ended by bob" {
		t.Fatalf("notices: %+v", ns)
	}
}
