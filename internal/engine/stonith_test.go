package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/model"
)

// TestStonith: a node of a pair with STONITH whose partner does not answer
// powers it off through the partner's fence device, once, and says so; a
// pair without STONITH, or a partner without a device, is not fenced.
func TestStonith(t *testing.T) {
	var mu sync.Mutex
	var resets []string
	state := "On"
	bmc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == "GET" && r.URL.Path == "/redfish/v1/Systems":
			json.NewEncoder(w).Encode(map[string]any{"Members": []map[string]string{{"@odata.id": "/redfish/v1/Systems/1"}}})
		case r.Method == "GET":
			json.NewEncoder(w).Encode(map[string]string{"PowerState": state})
		default:
			resets = append(resets, r.URL.Path)
			state = "Off"
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer bmc.Close()
	store, err := confstore.Open(filepath.Join(t.TempDir(), "config"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	mk := func(n int, name string) model.Meta {
		return model.Meta{ID: "00000000-0000-4000-8000-00000000000" + string(rune('0'+n)), Name: name}
	}
	site := mk(1, "hq")
	fw1, fw2 := mk(2, "fw1"), mk(3, "fw2")
	pair := &model.HAPair{Meta: mk(4, "edge"), Enabled: true, Stonith: true, SyncInterface: model.Ref[model.Interface]{ID: "eth1"},
		Nodes:     []model.Ref[model.ClusterNode]{{ID: fw1.ID}, {ID: fw2.ID}},
		Instances: []model.VRRPInstance{{VRID: 10, Interface: model.Ref[model.Interface]{ID: "eth0"}, VirtualIPs: []string{"192.0.2.1/24"}}}}
	pair.Scope = model.SiteScope(site.ID)
	for _, e := range []model.Entity{
		&model.Site{Meta: site},
		&model.ClusterNode{Meta: fw1, Site: model.Ref[model.Site]{ID: site.ID}, Hostname: "fw1", Address: "10.0.0.1", SyncAddress: "10.9.0.1"},
		&model.ClusterNode{Meta: fw2, Site: model.Ref[model.Site]{ID: site.ID}, Hostname: "fw2", Address: "10.0.0.2", SyncAddress: "10.9.0.2"},
		pair,
	} {
		if _, err := store.Create(ctx, "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	e := &Engine{bus: events.NewBus(16)}
	e.conf.store, e.cluster.id = store, "fw1"
	stonithLast = time.Time{}

	if _, err := e.Stonith(ctx); err == nil || !strings.Contains(err.Error(), "no fence device") {
		t.Errorf("a partner without a device: %v", err)
	}
	if _, err := store.Create(ctx, "test", &model.FenceDevice{Meta: mk(5, "fw2-bmc"), Enabled: true, Node: model.Ref[model.ClusterNode]{ID: fw2.ID},
		Type: "redfish", Address: bmc.URL, Username: "admin", Password: "x"}); err != nil {
		t.Fatal(err)
	}
	if st, err := e.FenceStatus(ctx, mk(5, "").ID); err != nil || st != "On" {
		t.Errorf("status: %q %v", st, err)
	}
	did, err := e.Stonith(ctx)
	if err != nil || !strings.Contains(did, "powered off") || len(resets) != 1 {
		t.Fatalf("stonith: %q %v %v", did, err, resets)
	}
	if did, _ := e.Stonith(ctx); !strings.Contains(did, "not again") || len(resets) != 1 {
		t.Errorf("a second takeover: %q %v", did, resets)
	}
	// The other node of the pair fences fw1, which has no device.
	e.cluster.id = "fw2"
	if _, err := e.Stonith(ctx); err == nil {
		t.Error("fw1 has no device and was fenced")
	}
	e.cluster.id = "fw3"
	if did, _ := e.Stonith(ctx); !strings.Contains(did, "not in the model") {
		t.Errorf("a node outside the model: %q", did)
	}
}
