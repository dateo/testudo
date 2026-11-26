package flowattr

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/testutil"
)

// §6 of docs/integration/journeys.md: a flow says which host of the model
// it is from, by the host's ID, so a filter on the host finds its flows
// after a rename and a deleted host's flows still say what it was. Flows
// carry zone, user, NAT and the far end's country today, not the host.
// Expected to fail until the journey is built.
func TestJourneyFlowCarriesTheHost(t *testing.T) {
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
	x := Build(Input{State: s.Current(), SiteID: id(1), NodeID: id(2)})
	testutil.KnownBroken(t, "F1", func(t testing.TB) {
		a := x.Apply([]flows.FlowStats{flow("lan0", "tcp", "10.1.0.10", 50000, "203.0.113.5", 443)})[0].Attrs
		b, _ := json.Marshal(a)
		if !strings.Contains(string(b), id(60)) {
			t.Fatalf("the flow from nas does not name the host: %s", b)
		}
	})
}
