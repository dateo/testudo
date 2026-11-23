package confapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confapply"
	"github.com/noahzmr/testudo/internal/confstore"
)

// A change that alters nothing running is applied directly (ADR 0017):
// the answer says so instead of naming a deadline, nothing waits, and
// the plan says it before the commit.
func TestDirectApply(t *testing.T) {
	dir := t.TempDir()
	store, err := confstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	api := &Server{Store: store, Heartbeat: 50 * time.Millisecond,
		Identify: func(r *http.Request) (Identity, bool) { id, ok := users[r.Header.Get("X-User")]; return id, ok }}
	eng, err := confapply.New(store, confapply.Options{Dir: dir, Window: time.Hour, Notify: api.Notice})
	if err != nil {
		t.Fatal(err)
	}
	api.Engine = eng
	srv := httptest.NewServer(api)
	defer func() { srv.Close(); store.Close() }()
	r := &rig{t: t, srv: srv, store: store, eng: eng, api: api}

	res := r.do("admin", "POST", "/api/v1/zones", map[string]any{"name": "lan", "default_action": "accept"})
	if res.status != 201 || res.header.Get("Testudo-Applied-Directly") == "" || res.header.Get("Testudo-Pending") != "" {
		t.Fatalf("%d %v", res.status, res.header)
	}
	if _, pending := eng.Pending(); pending {
		t.Fatal("a direct change waits")
	}
	cs := r.do("admin", "POST", "/api/v1/changesets", map[string]any{"name": "more"}).json(t)
	r.do("admin", "POST", "/api/v1/zones?changeset="+cs["id"].(string), map[string]any{"name": "dmz", "default_action": "drop"})
	plan := r.do("admin", "POST", "/api/v1/plan", map[string]any{"changesets": []string{cs["id"].(string)}})
	var p struct {
		Impact confapply.Impact `json:"impact"`
	}
	if plan.status != 200 || json.Unmarshal(plan.body, &p) != nil || p.Impact.Confirm {
		t.Fatalf("plan: %d %s", plan.status, plan.body)
	}
	user := r.do("admin", "POST", "/api/v1/users", map[string]any{"name": "carol", "username": "carol", "source": "local", "roles": []string{}})
	if user.header.Get("Testudo-Pending") == "" {
		t.Fatalf("a user applied without confirmation: %d %v", user.status, user.header)
	}
}
