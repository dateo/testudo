package confapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
)

// memPrefs keeps preferences in memory; fail makes every save fail.
type memPrefs struct {
	mu   sync.Mutex
	m    map[string]map[string]json.RawMessage
	fail bool
}

func (p *memPrefs) LoadPrefs(user string) map[string]json.RawMessage {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := map[string]json.RawMessage{}
	for k, v := range p.m[user] {
		out[k] = v
	}
	return out
}

func (p *memPrefs) SavePrefs(user string, all map[string]json.RawMessage) error {
	if p.fail {
		return errors.New("store is read-only")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.m == nil {
		p.m = map[string]map[string]json.RawMessage{}
	}
	p.m[user] = all
	return nil
}

func prefRig(t *testing.T, prefs PrefStore) *rig {
	t.Helper()
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	api := &Server{Store: store, Heartbeat: 50 * time.Millisecond, Prefs: prefs,
		Identify: func(r *http.Request) (Identity, bool) { id, ok := users[r.Header.Get("X-User")]; return id, ok }}
	srv := httptest.NewServer(api)
	t.Cleanup(func() { srv.Close(); store.Close() })
	return &rig{t: t, srv: srv, store: store}
}

func TestPreferencesAreEachUsersOwn(t *testing.T) {
	r := prefRig(t, &memPrefs{})
	const cols = `{"hidden":["scope","version"],"order":["name","type"]}`
	if res := r.do("alice", "PUT", "/api/v1/preferences/table:alias", cols); res.status != 204 {
		t.Fatalf("put: %d %s", res.status, res.body)
	}
	if res := r.do("alice", "PUT", "/api/v1/preferences/dashboard", `{"layout":"security"}`); res.status != 204 {
		t.Fatalf("put: %d %s", res.status, res.body)
	}
	if res := r.do("alice", "GET", "/api/v1/preferences/table:alias", nil); res.status != 200 || strings.TrimSpace(string(res.body)) != cols {
		t.Fatalf("get: %d %s", res.status, res.body)
	}
	if all := r.do("alice", "GET", "/api/v1/preferences", nil).json(t); len(all) != 2 {
		t.Errorf("all: %v", all)
	}
	// A reader of the model may keep preferences too; they are no change.
	if res := r.do("viewer", "PUT", "/api/v1/preferences/density", `"compact"`); res.status != 204 {
		t.Errorf("viewer: %d %s", res.status, res.body)
	}
	if res := r.do("bob", "GET", "/api/v1/preferences/table:alias", nil); res.status != 404 {
		t.Errorf("bob reads alice's preference: %d", res.status)
	}
	if res := r.do("alice", "DELETE", "/api/v1/preferences/dashboard", nil); res.status != 204 {
		t.Fatalf("delete: %d", res.status)
	}
	if res := r.do("alice", "GET", "/api/v1/preferences/dashboard", nil); res.status != 404 {
		t.Errorf("deleted preference: %d", res.status)
	}
}

func TestPreferencesRefuseWhatTheyShouldNot(t *testing.T) {
	r := prefRig(t, &memPrefs{})
	for _, tc := range []struct {
		name, method, path, body string
		want                     int
	}{
		{"upper case key", "PUT", "/api/v1/preferences/Table", "1", 400},
		{"key too long", "PUT", "/api/v1/preferences/" + strings.Repeat("a", 65), "1", 400},
		{"not JSON", "PUT", "/api/v1/preferences/x", "{oops", 400},
		{"too large", "PUT", "/api/v1/preferences/x", `"` + strings.Repeat("a", prefMaxValue) + `"`, 413},
		{"write to all", "PUT", "/api/v1/preferences", "{}", 405},
	} {
		if res := r.do("alice", tc.method, tc.path, tc.body); res.status != tc.want {
			t.Errorf("%s: %d, want %d (%s)", tc.name, res.status, tc.want, res.body)
		}
	}
	if res := r.do("nobody", "GET", "/api/v1/preferences", nil); res.status != 401 {
		t.Errorf("no identity: %d", res.status)
	}
	full := prefRig(t, &memPrefs{fail: true})
	if res := full.do("alice", "PUT", "/api/v1/preferences/x", "1"); res.status != 503 || !strings.Contains(string(res.body), "read-only") {
		t.Errorf("store failure: %d %s", res.status, res.body)
	}
	none := prefRig(t, nil)
	if res := none.do("alice", "GET", "/api/v1/preferences", nil); res.status != 503 {
		t.Errorf("no store: %d", res.status)
	}
}
