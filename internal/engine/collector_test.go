package engine

import (
	"context"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/flowattr"
	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/model"
)

// §6.4 external flow export: flows a switch exported are resolved like the
// node's own, and say who observed them.
func TestReceivedFlowsResolveAndSayWhoSawThem(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	h, _ := s.Create(context.Background(), "t", &model.Host{Meta: model.Meta{Name: "nas"}, Addresses: []string{"10.1.0.10"}})
	e := &Engine{}
	e.attrIndex.Store(flowattr.Build(flowattr.Input{State: s.Current()}))
	at := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	f := flows.FlowStats{Key: flows.FlowKey{Iface: "exporter:192.0.2.2", Proto: "tcp", A: flows.Endpoint{IP: "10.1.0.10", Port: 50000}, B: flows.Endpoint{IP: "203.0.113.5", Port: 443}},
		Bytes: 100, Packets: 2, FirstSeen: at, LastSeen: at}
	f.Attrs.Observer = "192.0.2.2"
	e.receiveExternal([]flows.FlowStats{f})
	f.Bytes, f.LastSeen = 50, at.Add(time.Minute)
	e.receiveExternal([]flows.FlowStats{f})
	got := e.ExternalFlows()
	if len(got) != 1 || got[0].Bytes != 150 || !got[0].FirstSeen.Equal(at) {
		t.Fatalf("kept: %+v", got)
	}
	a := got[0].Attrs
	if a.Observer != "192.0.2.2" || a.Ends == nil || a.Ends.A.HostID != h.GetMeta().ID {
		t.Fatalf("resolved: %+v %+v", a, a.Ends)
	}
}
