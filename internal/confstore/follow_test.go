package confstore

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// Records and reservations of a host (I3 of docs/integration/
// adr-journeys.md): the checks hold them to their host, and the host
// cannot be deleted while they refer to it.
func TestDerivedObjectsOfAHost(t *testing.T) {
	s := open(t)
	site := mustCreate(t, s, "a", &model.Site{Meta: model.Meta{Name: "hq"}})
	at := func(m model.Meta) model.Meta { m.Scope = model.SiteScope(site.GetMeta().ID); return m }
	nas := mustCreate(t, s, "a", &model.Host{Meta: model.Meta{Name: "nas"}, Addresses: []string{"192.168.1.10"}, MAC: "52:54:00:00:00:10"})
	v6only := mustCreate(t, s, "a", &model.Host{Meta: model.Meta{Name: "v6only"}, Addresses: []string{"2001:db8::10"}})
	ref := func(h *model.Host) model.Ref[model.Host] { return model.Ref[model.Host]{ID: h.ID} }
	refuse := func(e model.Entity, want string) {
		t.Helper()
		if _, err := s.Create(ctx, "a", e); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", e.GetMeta().Name, err, want)
		}
	}
	rec := func(name, typ, value string, h *model.Host) *model.DNSRecord {
		r := &model.DNSRecord{Meta: model.Meta{Name: name}, Host: "nas.home.arpa", Type: typ, Value: value}
		if h != nil {
			r.Target = ref(h)
		}
		return r
	}
	refuse(rec("both", "A", "192.168.1.10", nas), "leave the value empty")
	refuse(rec("cname", "CNAME", "", nas), "only an A or AAAA record")
	refuse(rec("no-v4", "A", "", v6only), `host "v6only" has no IPv4 address`)
	refuse(rec("empty", "A", "", nil), "needs a value, or a host")
	a := mustCreate(t, s, "a", rec("nas-a", "A", "", nas))
	if got := s.Current().RecordValues(a); len(got) != 1 || got[0] != "192.168.1.10" {
		t.Fatalf("values: %v", got)
	}

	scope := func(name string, r model.DHCPReservation) *model.DHCPScope {
		return &model.DHCPScope{Meta: at(model.Meta{Name: name}), Enabled: true, Interface: model.Ref[model.Interface]{ID: "lan"},
			Subnet: "192.168.1.0/24", Reservations: []model.DHCPReservation{r}}
	}
	refuse(scope("with-mac", model.DHCPReservation{HostRef: ref(nas), MAC: "52:54:00:00:00:11"}), "leave them empty")
	refuse(scope("outside", model.DHCPReservation{HostRef: ref(v6only)}), `host "v6only" has no address inside 192.168.1.0/24`)
	mustCreate(t, s, "a", scope("lan4", model.DHCPReservation{HostRef: ref(nas)}))

	// Deleting the host is refused while the record and the scope use it.
	err := s.Delete(ctx, "a", model.KindHost, nas.ID, nas.Version)
	if err == nil || !strings.Contains(err.Error(), "nas-a") || !strings.Contains(err.Error(), "lan4") {
		t.Fatalf("delete of a used host: %v", err)
	}
}
