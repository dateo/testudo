package web

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// exclusiveFakes: a policy makes db1 and db2 one at a time.
type exclusiveFakes struct{ accessFakes }

func (exclusiveFakes) Exclusivity() model.Exclusivity {
	return model.ExclusivityOf([]*model.AccessPolicy{{Meta: model.Meta{Name: "db-one-at-a-time"}, Resource: model.Ref[model.AccessResource]{ID: "db1"},
		Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepGrant, MaxDuration: "1h", ExclusiveWith: []model.Ref[model.AccessResource]{{ID: "db2"}}}}}})
}

// TestMyGrantsWaiting (ADR 0045): the app's grant list says why a grant
// waits and for what, and gives it no start or end, so the app shows no
// countdown; the grant in force keeps both.
func TestMyGrantsWaiting(t *testing.T) {
	s, _ := mobileServer(t)
	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := exclusiveFakes{accessFakes{res: storage.PAMResource{ID: "db1", Name: "prod-db", Kind: "host", CIDR: "10.0.0.5/32", Proto: "tcp"}}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})
	now := time.Now().UTC().Truncate(time.Second)
	for _, g := range []storage.PAMGrant{
		{ID: "g1", User: "alice", ResourceID: "db1", State: pam.StateActive, RequestedAt: now.Add(-time.Hour), DecidedAt: now.Add(-time.Hour),
			StartsAt: now.Add(-10 * time.Minute), EndsAt: now.Add(50 * time.Minute), TTL: 3600},
		{ID: "g2", User: "alice", ResourceID: "db2", State: pam.StateActive, RequestedAt: now.Add(-5 * time.Minute), DecidedAt: now.Add(-5 * time.Minute), TTL: 1800},
	} {
		if err := db.UpsertPAMGrant(context.Background(), g); err != nil {
			t.Fatal(err)
		}
	}
	_, tok := pairedPhone(t, s, "alice-phone")
	var list []map[string]any
	if c := do(t, s, bearer("GET", "/api/v1/me/access/grants", tok), &list); c != 200 || len(list) != 2 {
		t.Fatalf("grants: %d %+v", c, list)
	}
	by := map[string]map[string]any{}
	for _, g := range list {
		by[g["id"].(string)] = g
	}
	w, in := by["g2"], by["g1"]
	if w["waiting"] != true || w["waits_for"] != "g1" || w["waits_for_resource"] != "prod-db" ||
		!strings.Contains(w["wait_reason"].(string), "db-one-at-a-time") {
		t.Errorf("waiting grant: %+v", w)
	}
	if _, ok := w["ends_at"]; ok {
		t.Errorf("a waiting grant shows an end: %v", w["ends_at"])
	}
	if _, ok := w["starts_at"]; ok {
		t.Errorf("a waiting grant shows a start: %v", w["starts_at"])
	}
	if in["waiting"] != nil || in["ends_at"] == nil {
		t.Errorf("grant in force: %+v", in)
	}
}
