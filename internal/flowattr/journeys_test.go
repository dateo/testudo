package flowattr

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/bindings"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

// The relations of §6 of docs/development/testing/journeys.md: a flow's ends are
// resolved to the model's objects as of the flow's start.

func endsState(t *testing.T) *confstore.Store {
	t.Helper()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	lan := model.Meta{ID: id(21), Name: "lan0", Scope: model.NodeScope(id(2))}
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(1, "hq")},
		&model.ClusterNode{Meta: meta(2, "fw1"), Site: model.Ref[model.Site]{ID: id(1)}, Hostname: "fw1", Address: "192.0.2.1"},
		&model.Zone{Meta: meta(11, "lan"), DefaultAction: "drop"},
		&model.Interface{Meta: lan, Device: "lan0", Zone: model.Ref[model.Zone]{ID: id(11)}, Enabled: true},
		&model.Host{Meta: meta(60, "nas"), Addresses: []string{"10.1.0.10"}, MAC: "52:54:00:aa:00:10"},
	} {
		if _, err := s.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	return s
}

// F1: a flow says which host of the model it is from, by the host's ID.
func TestJourneyFlowCarriesTheHost(t *testing.T) {
	x := Build(Input{State: endsState(t).Current(), SiteID: id(1), NodeID: id(2)})
	a := x.Apply([]flows.FlowStats{flow("lan0", "tcp", "10.1.0.10", 50000, "203.0.113.5", 443)})[0].Attrs
	if a.Ends == nil || a.Ends.A.HostID != id(60) || a.Ends.A.Name != "nas" || a.Ends.A.Quality != bindings.Exact {
		b, _ := json.Marshal(a)
		t.Fatalf("the flow from nas does not name the host: %s", b)
	}
}

// §6.4 NAT: an inbound port-forward flow shows the public address, the
// port forward and the internal host behind it.
func TestInboundPortForwardShowsTheHostBehind(t *testing.T) {
	x := Build(Input{State: endsState(t).Current(), SiteID: id(1), NodeID: id(2), Conntrack: []netops.ConntrackFlow{
		{Proto: "tcp", OrigSrc: "198.51.100.7", OrigSport: 40000, OrigDst: "192.0.2.1", OrigDport: 8443,
			ReplySrc: "10.1.0.10", ReplySport: 443, ReplyDst: "198.51.100.7", ReplyDport: 40000, NATed: true}}})
	a := x.Apply([]flows.FlowStats{flow("wan0", "tcp", "198.51.100.7", 40000, "192.0.2.1", 8443)})[0].Attrs
	if a.PreNAT == "" || !strings.Contains(a.PostNAT, "10.1.0.10:443") {
		t.Fatalf("NAT sides: %+v", a)
	}
	if a.Ends == nil || a.Ends.B.HostID != id(60) || a.Ends.B.Behind != "10.1.0.10" || a.Ends.A.Known() {
		t.Fatalf("ends: %+v", a.Ends)
	}
}

// §6.4 time correctness: the flow before the address moved belongs to A,
// the one after to B.
func TestFlowsAreResolvedAsOfTheirTime(t *testing.T) {
	h := bindings.New()
	t0 := time.Date(2026, 11, 26, 8, 0, 0, 0, time.UTC)
	h.Report(bindings.SourceDHCP, t0, []bindings.Binding{{Address: "10.1.0.50", DeviceID: "dev-a", MAC: "aa"}})
	h.Report(bindings.SourceDHCP, t0.Add(time.Hour), []bindings.Binding{{Address: "10.1.0.50", DeviceID: "dev-b", MAC: "bb"}})
	names := map[string]string{"dev-a": "laptop-a", "dev-b": "laptop-b"}
	x := Build(Input{State: endsState(t).Current(), SiteID: id(1), NodeID: id(2), Resolve: h.Resolve,
		Device: func(id string) (string, string, string, string) { return names[id], "sw1", "Gi1/0/" + id[4:], "staff" }})
	early, late := flow("lan0", "tcp", "10.1.0.50", 1000, "203.0.113.9", 443), flow("lan0", "tcp", "10.1.0.50", 1001, "203.0.113.9", 443)
	early.FirstSeen, late.FirstSeen = t0.Add(30*time.Minute), t0.Add(90*time.Minute)
	got := x.Apply([]flows.FlowStats{early, late})
	if e := got[0].Attrs.Ends.A; e.DeviceID != "dev-a" || e.Name != "laptop-a" || e.SwitchPort != "Gi1/0/a" {
		t.Errorf("before the move: %+v", e)
	}
	if e := got[1].Attrs.Ends.A; e.DeviceID != "dev-b" || e.Name != "laptop-b" {
		t.Errorf("after the move: %+v", e)
	}
}

// §6.4 completeness: of the internal endpoints of the fixture, at least
// 95 % resolve to a device or host; the unresolved are listed with why.
func TestInternalEndpointsResolve(t *testing.T) {
	h := bindings.New()
	t0 := time.Date(2026, 11, 26, 8, 0, 0, 0, time.UTC)
	var bound []bindings.Binding
	for i := 20; i < 120; i++ {
		bound = append(bound, bindings.Binding{Address: fmt.Sprintf("10.1.0.%d", i), DeviceID: fmt.Sprintf("dev-%d", i)})
	}
	h.Report(bindings.SourceDevice, t0, bound)
	x := Build(Input{State: endsState(t).Current(), SiteID: id(1), NodeID: id(2), Resolve: h.Resolve})
	var fs []flows.FlowStats
	for i := 20; i < 122; i++ { // two addresses nobody has seen
		f := flow("lan0", "tcp", fmt.Sprintf("10.1.0.%d", i), 1000, "203.0.113.9", 443)
		f.FirstSeen = t0.Add(time.Minute)
		fs = append(fs, f)
	}
	resolved := 0
	var unresolved []string
	for _, f := range x.Apply(fs) {
		if f.Attrs.Ends != nil && f.Attrs.Ends.A.Known() {
			resolved++
		} else {
			unresolved = append(unresolved, f.Key.A.IP+": no source bound the address")
		}
	}
	if share := float64(resolved) / float64(len(fs)); share < 0.95 {
		t.Fatalf("%.1f %% resolved; unresolved:\n%s", share*100, strings.Join(unresolved, "\n"))
	}
	t.Logf("%d of %d internal endpoints resolved; unresolved: %v", resolved, len(fs), unresolved)
}

// §6.4 deletion: the name is stored with the flow, so a host deleted
// after the fact still shows in its old flows, from the snapshot.
func TestDeletedHostStaysInOldFlows(t *testing.T) {
	s := endsState(t)
	x := Build(Input{State: s.Current(), SiteID: id(1), NodeID: id(2)})
	stored, _ := json.Marshal(x.Apply([]flows.FlowStats{flow("lan0", "tcp", "10.1.0.10", 50000, "203.0.113.5", 443)})[0].Attrs)
	h, _ := s.Current().Get(model.KindHost, id(60))
	if err := s.Delete(context.Background(), "test", model.KindHost, id(60), h.GetMeta().Version); err != nil {
		t.Fatal(err)
	}
	var back flows.Attrs
	_ = json.Unmarshal(stored, &back)
	if back.Ends == nil || back.Ends.A.Name != "nas" || back.Ends.A.HostID != id(60) {
		t.Fatalf("the stored flow lost the host: %s", stored)
	}
	if _, ok := s.Current().Get(model.KindHost, id(60)); ok {
		t.Fatal("the host is still there")
	}
}

// §6.4 DNS name: a flow to a CDN address carries the name its client
// resolved just before (internal/dnstap joins it).
func TestFlowCarriesTheNameAskedFor(t *testing.T) {
	asked := func(client, server string, _ time.Time) string {
		if client == "10.1.0.10" && server == "20.190.151.68" {
			return "graph.microsoft.com"
		}
		return ""
	}
	x := Build(Input{State: endsState(t).Current(), SiteID: id(1), NodeID: id(2), Name: asked})
	got := x.Apply([]flows.FlowStats{flow("lan0", "tcp", "10.1.0.10", 50000, "20.190.151.68", 443), flow("lan0", "tcp", "10.1.0.10", 50001, "20.190.151.69", 443)})
	if got[0].Attrs.QName != "graph.microsoft.com" || got[1].Attrs.QName != "" {
		t.Fatalf("names: %q %q", got[0].Attrs.QName, got[1].Attrs.QName)
	}
}
