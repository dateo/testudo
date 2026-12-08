package web

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/overview"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// TestOverviewAccessFigures: the dashboard's zero-trust card counts the
// access manager's open requests the caller (an approver) may decide,
// which are not model grants yet, and only the grants in force as
// active, not one that waits for another under a policy that makes the
// two resources one at a time (#143, ADR 0045).
func TestOverviewAccessFigures(t *testing.T) {
	s, alice := mobileServer(t)
	ctx := context.Background()
	st := s.Engine.ConfigStore()
	id := func(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	ends := time.Now().Add(time.Hour)
	me := model.Ref[model.User]{ID: alice.ID}
	for _, e := range []model.Entity{
		&model.AccessResource{Meta: m(30, "web1"), Type: "network", Target: "10.50.0.30", Protocol: "tcp", Ports: "80"},
		&model.AccessResource{Meta: m(31, "git"), Type: "network", Target: "10.50.0.31", Protocol: "tcp", Ports: "22"},
		&model.AccessPolicy{Meta: m(40, "git-alone"), Resource: model.Ref[model.AccessResource]{ID: id(31)}, Steps: []model.AccessStep{
			{Type: model.StepWho, Everyone: true}, {Type: model.StepApproval},
			{Type: model.StepGrant, MaxDuration: "1h", ExclusiveWith: []model.Ref[model.AccessResource]{{ID: id(30)}}}}},
		&model.AccessGrant{Meta: m(50, "alice-web1"), Resource: model.Ref[model.AccessResource]{ID: id(30)}, User: me, Ends: &ends, ApprovedBy: "bob"},
	} {
		if _, err := st.Create(ctx, "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	time.Sleep(10 * time.Millisecond) // the git grant is made later and waits
	if _, err := st.Create(ctx, "test", &model.AccessGrant{Meta: m(51, "alice-git"), Resource: model.Ref[model.AccessResource]{ID: id(31)}, User: me, Duration: "1h", ApprovedBy: "bob"}); err != nil {
		t.Fatal(err)
	}

	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := accessFakes{res: storage.PAMResource{ID: id(30), Name: "web1", Kind: "host", CIDR: "10.50.0.30/32", Proto: "tcp"}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})
	if err := db.UpsertPAMGrant(ctx, storage.PAMGrant{ID: "g-carol", User: "carol", ResourceID: id(30), State: pam.StatePending,
		Justification: "INC-7", TTL: 3600, RequestedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}

	src := (&ovCtx{s: s, caller: pam.Subject{Name: "bob", Role: auth.RoleAdmin}}).sources()
	env := overview.Env{Ctx: ctx}
	if v, err := src.KPI["access.pending"](env); err != nil || v.Value != "1" {
		t.Errorf("access.pending: %+v %v, want 1", v, err)
	}
	if v, err := src.KPI["access.active"](env); err != nil || v.Value != "1" {
		t.Errorf("access.active: %+v %v, want 1 (one grant waits)", v, err)
	}
	q, err := src.Panel["access.queue"](env)
	items, _ := q.Data.(map[string]any)["items"].([]overview.Item)
	if err != nil || len(items) != 1 || items[0].Text != "carol → web1" || items[0].Context != "INC-7" {
		t.Errorf("access.queue: %+v %v", q, err)
	}
	att, err := src.Attention["access.waiting"](env)
	if err != nil || len(att) != 1 || att[0].Text != "1 access request waits" {
		t.Errorf("access.waiting: %+v %v", att, err)
	}
}
