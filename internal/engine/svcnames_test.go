package engine

import (
	"context"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/model"
)

// TestFlowsAreNamedByTheModelsServices: a service bound to a host names
// the traffic to it, a service of the model its port elsewhere, and the
// catalogue the rest.
func TestFlowsAreNamedByTheModelsServices(t *testing.T) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	g := func(id, name string) model.Meta {
		return model.Meta{ID: "00000000-0000-4000-8000-0000000000" + id, Name: name, Scope: model.ScopeGlobal}
	}
	for _, o := range []model.Entity{
		&model.Host{Meta: g("01", "nas"), Addresses: []string{"10.0.0.10"}},
		&model.Service{Meta: g("02", "nas-admin"), Protocol: "tcp", Ports: []string{"443"}, Hosts: []model.ObjRef{{ID: g("01", "").ID}}},
		&model.Service{Meta: g("03", "app"), Protocol: "tcp+udp", Ports: []string{"9000-9010"}},
	} {
		if _, err := store.Create(context.Background(), "t", o); err != nil {
			t.Fatal(err)
		}
	}
	e := &Engine{}
	e.conf.store = store
	flow := func(a, b string, pa, pb uint16, proto string) flows.FlowStats {
		return flows.FlowStats{Key: flows.FlowKey{Proto: proto, A: flows.Endpoint{IP: a, Port: pa}, B: flows.Endpoint{IP: b, Port: pb}}, Service: "HTTPS"}
	}
	got := e.NameServices([]flows.FlowStats{
		flow("10.0.0.5", "10.0.0.10", 50000, 443, "tcp"),
		flow("10.0.0.5", "10.0.0.11", 50000, 443, "tcp"),
		flow("10.0.0.5", "10.0.0.11", 50000, 9005, "udp"),
	})
	for i, want := range []string{"nas-admin", "HTTPS", "app"} {
		if got[i].Service != want {
			t.Errorf("flow %d: %q, want %q", i, got[i].Service, want)
		}
	}
}
