package confapi

import (
	"context"
	"encoding/json"
	"net/netip"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// J1 of docs/development/testing/journeys.md: a new host's related objects, their
// defaults and conflicts; taken together they commit as one change.
func TestJourneyJ1HostRelatedObjects(t *testing.T) {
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
	mk(&model.DHCPScope{Meta: at(model.Meta{Name: "lan4"}), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan"}, Subnet: "192.168.1.0/24",
		Domain: "lab.example", Pools: []string{"192.168.1.100-192.168.1.199"}})
	web := mk(&model.Service{Meta: model.Meta{Name: "https"}, Protocol: "tcp", Ports: []string{"443", "8443"}})
	neighbour := mk(&model.Host{Meta: model.Meta{Name: "nas"}, Addresses: []string{"192.168.1.10"}})
	mk(&model.HostGroup{Meta: model.Meta{Name: "lan-servers"}, Members: []model.ObjRef{{ID: neighbour.GetMeta().ID}}})
	// A record of the name exists already.
	mk(&model.DNSRecord{Meta: model.Meta{Name: "old-cam"}, Host: "cam.lab.example", Type: "A", Value: "192.168.1.9"})

	h := relatedHost{ID: confstore.NewID(), Name: "cam", Addresses: []string{"192.168.1.150"}, MAC: "52:54:00:aa:bb:cc"}
	props := proposeRelated(s.Current(), h, []leaseSeen{{Address: "192.168.1.150", HWAddress: "52:54:00:00:00:99", Active: true}}, []uint16{8443})
	by := map[string]Proposal{}
	for _, p := range props {
		by[p.Key] = p
	}
	a := by["dns_a"]
	if !strings.Contains(a.Title, "cam.lab.example") || !strings.Contains(a.Default, "of the DHCP scope lan4") || len(a.Conflicts) != 1 ||
		a.Write.Method != "PUT" || !strings.Contains(a.Conflicts[0].Message, `"old-cam", pointing at 192.168.1.9`) {
		t.Fatalf("A record: %+v", a)
	}
	if _, ok := by["dns_aaaa"]; ok {
		t.Error("an AAAA record without an IPv6 address")
	}
	if p := by["ptr"]; !strings.Contains(p.Default, "1.168.192.in-addr.arpa") {
		t.Errorf("PTR: %+v", p)
	}
	d := by["dhcp"]
	msgs := ""
	for _, c := range d.Conflicts {
		msgs += c.Message + "|"
	}
	if d.Write == nil || !strings.Contains(msgs, "is in the pool 192.168.1.100-192.168.1.199") || !strings.Contains(msgs, "leased now to 52:54:00:00:00:99") {
		t.Fatalf("DHCP: %+v", d)
	}
	if p, ok := by["service:"+web.GetMeta().ID]; !ok || !strings.Contains(p.Consequence, "port 8443") {
		t.Errorf("service: %+v", props)
	}
	var group bool
	for k := range by {
		group = group || strings.HasPrefix(k, "group:")
	}
	if !group {
		t.Error("no group of the host's neighbours proposed")
	}
	if _, ok := by["nac"]; ok {
		t.Error("a NAC endpoint proposed without network access in use")
	}

	// The host and everything proposed commit together.
	host := model.Host{Meta: model.Meta{ID: h.ID, Name: h.Name}, Addresses: h.Addresses, MAC: h.MAC}
	raw, _ := json.Marshal(host)
	ops := []confstore.Op{{Type: confstore.OpCreate, Kind: model.KindHost, ID: h.ID, Object: raw}}
	for _, p := range props {
		if p.Write == nil {
			continue
		}
		k, _ := model.Lookup(p.Write.Plural)
		op := confstore.Op{Type: confstore.OpCreate, Kind: k.Kind, ID: p.Write.ID, Object: p.Write.Object}
		if p.Write.Method == "PUT" {
			op.Type, op.IfMatch = confstore.OpUpdate, p.Write.Version
		}
		ops = append(ops, op)
	}
	if _, err := s.Commit(ctx, "t", "a host with its records", ops); err != nil {
		t.Fatalf("the change set does not commit: %v", err)
	}
	st := s.Current()
	rec, _ := st.Get(model.KindDNSRecord, by["dns_a"].Write.ID)
	if got := st.RecordValues(rec.(*model.DNSRecord)); len(got) != 1 || got[0] != "192.168.1.150" {
		t.Fatalf("the reused record publishes %v", got)
	}
}

func TestReverseZone(t *testing.T) {
	if got := reverseZone(mustAddr("192.168.1.150")); got != "1.168.192.in-addr.arpa" {
		t.Error(got)
	}
	if got := reverseZone(mustAddr("2001:db8:1::5")); got != "0.0.0.0.1.0.0.0.8.b.d.0.1.0.0.2.ip6.arpa" /* the /64 */ {
		t.Error(got)
	}
}

func mustAddr(s string) netip.Addr { return netip.MustParseAddr(s) }
