package confapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// J3 of docs/development/testing/journeys.md: deleting a host lists what derives
// from it with detach or delete, and what still blocks; detaching all and
// deleting the host commits as one change, the dependents keeping the
// host's values.
func TestJourneyJ3DeleteAHostWithItsDependents(t *testing.T) {
	ctx := context.Background()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	mk := func(e model.Entity) model.Entity {
		t.Helper()
		out, err := s.Create(ctx, "t", e)
		if err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
		return out
	}
	site := mk(&model.Site{Meta: model.Meta{Name: "hq"}})
	at := func(m model.Meta) model.Meta { m.Scope = model.SiteScope(site.GetMeta().ID); return m }
	host := mk(&model.Host{Meta: model.Meta{Name: "nas"}, Addresses: []string{"192.168.1.10"}, MAC: "52:54:00:00:00:10"})
	ref := model.Ref[model.Host]{ID: host.GetMeta().ID}
	zone := mk(&model.Zone{Meta: model.Meta{Name: "wan"}, DefaultAction: "drop"})
	mk(&model.DNSRecord{Meta: model.Meta{Name: "nas-a"}, Host: "nas.home.arpa", Type: "A", Target: ref})
	mk(&model.DHCPScope{Meta: at(model.Meta{Name: "lan4"}), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan"}, Subnet: "192.168.1.0/24",
		Reservations: []model.DHCPReservation{{HostRef: ref}}})
	mk(&model.NATRule{Meta: model.Meta{Name: "to-nas"}, Enabled: true, Type: "dnat", Zone: model.Ref[model.Zone]{ID: zone.GetMeta().ID}, Protocol: "tcp", Port: "443", TranslateHost: ref})
	grp := mk(&model.HostGroup{Meta: model.Meta{Name: "servers"}, Members: []model.ObjRef{{ID: ref.ID}}})

	deps, blocking := releaseHost(s.Current(), ref.ID)
	if len(deps) != 3 || len(blocking) != 1 || blocking[0].ID != grp.GetMeta().ID {
		t.Fatalf("dependents %+v, blocking %+v", deps, blocking)
	}
	// Detach everything, take the host out of its group, delete the host.
	var ops []confstore.Op
	for _, d := range deps {
		for _, o := range d.Options {
			if o.Key != "detach" {
				continue
			}
			for _, w := range o.Writes {
				k, _ := model.Lookup(w.Plural)
				ops = append(ops, confstore.Op{Type: confstore.OpUpdate, Kind: k.Kind, ID: w.ID, Object: w.Object, IfMatch: w.Version})
			}
		}
	}
	g := grp.(*model.HostGroup)
	g.Members = nil
	raw, _ := json.Marshal(g)
	ops = append(ops, confstore.Op{Type: confstore.OpUpdate, Kind: model.KindHostGroup, ID: g.ID, Object: raw, IfMatch: g.Version},
		confstore.Op{Type: confstore.OpDelete, Kind: model.KindHost, ID: ref.ID, IfMatch: host.GetMeta().Version})
	if _, err := s.Commit(ctx, "t", "release nas", ops); err != nil {
		t.Fatalf("detach and delete: %v", err)
	}
	st := s.Current()
	for _, e := range st.List(model.KindDNSRecord) {
		if r := e.(*model.DNSRecord); r.Value != "192.168.1.10" || r.Target.ID != "" {
			t.Errorf("record after detach: %+v", r)
		}
	}
	sc := st.List(model.KindDHCPScope)[0].(*model.DHCPScope)
	if x := sc.Reservations[0]; x.Address != "192.168.1.10" || !strings.EqualFold(x.MAC, "52:54:00:00:00:10") || x.HostRef.ID != "" {
		t.Errorf("reservation after detach: %+v", x)
	}
	if n := st.List(model.KindNATRule)[0].(*model.NATRule); n.TranslateTo != "192.168.1.10" || n.TranslateHost.ID != "" {
		t.Errorf("translation after detach: %+v", n)
	}
}

// A host's MAC changes: its NAC endpoint is offered the new MAC, unticked.
func TestNACEndpointIsOfferedTheNewMAC(t *testing.T) {
	ctx := context.Background()
	s, _ := confstore.Open(t.TempDir())
	t.Cleanup(func() { s.Close() })
	host, _ := s.Create(ctx, "t", &model.Host{Meta: model.Meta{Name: "cam"}, Addresses: []string{"10.0.0.5"}, MAC: "52:54:00:00:00:01"})
	cred, err := s.Create(ctx, "t", &model.Credential{Meta: model.Meta{Name: "sw-secret"}, Type: "password", ValueSet: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "t", &model.RADIUSClient{Meta: model.Meta{Name: "sw1"}, Enabled: true, Addresses: []string{"10.0.0.2"},
		Secret: model.Ref[model.Credential]{ID: cred.GetMeta().ID}, Vendor: "generic"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "t", &model.NACEndpoint{Meta: model.Meta{Name: "cam"}, MAC: "52:54:00:00:00:01", Host: model.Ref[model.Host]{ID: host.GetMeta().ID}}); err != nil {
		t.Fatal(err)
	}
	props := proposeRelated(s.Current(), relatedHost{ID: host.GetMeta().ID, Name: "cam", Addresses: []string{"10.0.0.5"}, MAC: "52:54:00:00:00:02"}, nil, nil)
	for _, p := range props {
		if p.Key == "nac" {
			if p.Checked || !strings.Contains(p.Consequence, "52:54:00:00:00:02 instead of 52:54:00:00:00:01") {
				t.Fatalf("%+v", p)
			}
			return
		}
	}
	t.Fatalf("no NAC proposal: %+v", props)
}
