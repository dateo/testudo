package confapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confapply"
	"github.com/noahzmr/testudo/internal/confstore"
)

// A change set that deletes the rule letting SSH in names the SSH
// connection it would stop, and not the web connection it leaves alone.
func TestImpactNamesTheConnectionsAChangeStops(t *testing.T) {
	dir := t.TempDir()
	store, err := confstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	conns := []Conn{
		{Proto: "tcp", Src: "10.0.0.5", Dst: "10.0.0.1", SrcPort: 50000, DstPort: 22, Direction: "in"},
		{Proto: "tcp", Src: "10.0.0.5", Dst: "10.0.0.1", SrcPort: 50001, DstPort: 443, Direction: "in"},
	}
	api := &Server{Store: store, Heartbeat: 50 * time.Millisecond, Connections: func() []Conn { return conns },
		Identify: func(r *http.Request) (Identity, bool) { id, ok := users[r.Header.Get("X-User")]; return id, ok }}
	eng, err := confapply.New(store, confapply.Options{Dir: dir, Window: time.Hour, Notify: api.Notice}, modelStage{})
	if err != nil {
		t.Fatal(err)
	}
	api.Engine = eng
	srv := httptest.NewServer(api)
	t.Cleanup(func() { srv.Close(); store.Close() })
	r := &rig{t: t, srv: srv, store: store, eng: eng}

	ssh := r.mustCreate("admin", "filter-rules", map[string]any{"name": "ssh", "action": "accept", "direction": "in",
		"protocol": "tcp", "ports": []string{"22"}, "enabled": true, "sequence": 10})
	r.mustCreate("admin", "filter-rules", map[string]any{"name": "web", "action": "accept", "direction": "in",
		"protocol": "tcp", "ports": []string{"443"}, "enabled": true, "sequence": 20})
	r.mustCreate("admin", "filter-rules", map[string]any{"name": "rest", "action": "drop", "direction": "in",
		"protocol": "any", "enabled": true, "sequence": 90})
	cs := r.do("admin", "POST", "/api/v1/changesets", map[string]any{"name": "close ssh"}).json(t)
	if res := r.do("admin", "DELETE", "/api/v1/filter-rules/"+ssh["id"].(string)+"?changeset="+cs["id"].(string), nil, `If-Match: "1"`); res.status != 202 {
		t.Fatalf("delete into the change set: %d %s", res.status, res.body)
	}
	res := r.do("admin", "POST", "/api/v1/impact", map[string]any{"changesets": []string{cs["id"].(string)}})
	if res.status != 200 {
		t.Fatalf("impact: %d %s", res.status, res.body)
	}
	out := res.json(t)
	stopped := out["stopped"].([]any)
	if out["checked"] != 2.0 || len(stopped) != 1 || len(out["opened"].([]any)) != 0 {
		t.Fatalf("impact: %s", res.body)
	}
	a := stopped[0].(map[string]any)
	if a["dst_port"] != 22.0 || a["before"] != "accept" || a["after"] != "drop" || a["was"].(map[string]any)["name"] != "ssh" || a["now"].(map[string]any)["name"] != "rest" {
		t.Errorf("the stopped connection: %v", a)
	}
	// Nothing was committed.
	if len(r.do("admin", "GET", "/api/v1/filter-rules", nil).body) == 0 || r.do("admin", "GET", "/api/v1/filter-rules/"+ssh["id"].(string), nil).status != 200 {
		t.Error("the preview deleted the rule")
	}
}
