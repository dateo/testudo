package policylookup

import (
	"context"
	"net/netip"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// The lookup agrees with fwrender's management: with management zones,
// SSH and the console are open from those zones only, the cluster's ports
// from every zone.
func TestLookupManagementZones(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	zr := func(n int) model.Ref[model.Zone] { return model.Ref[model.Zone]{ID: id(n)} }
	for _, e := range []model.Entity{
		&model.Zone{Meta: m(1, "lan"), DefaultAction: "drop"},
		&model.Zone{Meta: m(2, "wan"), DefaultAction: "drop"},
		&model.Interface{Meta: m(3, "lan"), Device: "port2", Zone: zr(1), Addresses: []string{"192.168.1.1/24"}, Enabled: true},
		&model.Interface{Meta: m(4, "wan"), Device: "port1", Zone: zr(2), Addresses: []string{"203.0.113.2/24"}, Enabled: true},
		&model.FirewallPolicy{Meta: m(5, "default"), DefaultDeny: true, ManagementZones: []model.Ref[model.Zone]{zr(1)}},
	} {
		if _, err := st.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	a := netip.MustParseAddr
	for name, c := range map[string]struct {
		src, dst string
		port     int
		want     string
	}{
		"ssh from the lan":          {"192.168.1.50", "192.168.1.1", 22, "accept"},
		"console from the lan":      {"192.168.1.50", "192.168.1.1", 8443, "accept"},
		"ssh from the wan":          {"203.0.113.9", "203.0.113.2", 22, "drop"},
		"console from the wan":      {"203.0.113.9", "203.0.113.2", 8443, "drop"},
		"cluster port from the wan": {"203.0.113.9", "203.0.113.2", 7000, "accept"},
	} {
		r, err := Lookup(st.Current(), Query{Src: a(c.src), Dst: a(c.dst), Proto: "tcp", Port: c.port, Direction: "in",
			ProtectedTCPPorts: []int{22, 8443, 7000}, ClusterTCPPorts: []int{7000}})
		if err != nil {
			t.Fatal(err)
		}
		if r.Verdict != c.want {
			t.Errorf("%s: %s (%s), want %s", name, r.Verdict, r.Default, c.want)
		}
	}
}
