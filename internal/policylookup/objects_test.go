package policylookup

import (
	"context"
	"net/netip"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// TestLookupKnowsHostsAndServices: a rule over a host group and a service
// group matches the connections to its hosts on its services only.
func TestLookupKnowsHostsAndServices(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	m := func(n int, name string) model.Meta {
		return model.Meta{ID: id(n), Name: name, Scope: model.ScopeGlobal}
	}
	for _, e := range []model.Entity{
		&model.FirewallPolicy{Meta: m(1, "default"), DefaultDeny: true},
		&model.Host{Meta: m(2, "nas"), Addresses: []string{"10.0.0.10-10.0.0.12"}},
		&model.HostGroup{Meta: m(3, "servers"), Members: []model.ObjRef{{ID: id(2)}}},
		&model.Service{Meta: m(4, "smb"), Protocol: "tcp", Ports: []string{"445"}},
		&model.ServiceGroup{Meta: m(5, "files"), Members: []model.ObjRef{{ID: id(4)}}, Catalog: []string{"DNS"}},
		&model.FilterRule{Meta: m(6, "files"), Enabled: true, Sequence: 10, Action: "accept", Direction: "forward", Protocol: "any",
			Destination: []model.ObjRef{{ID: id(3)}}, PortAliases: []model.ObjRef{{ID: id(5)}}},
	} {
		if _, err := st.Create(context.Background(), "t", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	a := netip.MustParseAddr
	for _, c := range []struct {
		dst, proto string
		port       int
		verdict    string
	}{{"10.0.0.11", "tcp", 445, "accept"}, {"10.0.0.11", "udp", 53, "accept"}, {"10.0.0.11", "tcp", 80, "drop"}, {"10.0.0.13", "tcp", 445, "drop"}} {
		r, err := Lookup(st.Current(), Query{Src: a("10.9.0.5"), Dst: a(c.dst), Proto: c.proto, Port: c.port})
		if err != nil {
			t.Fatal(err)
		}
		if r.Verdict != c.verdict {
			t.Errorf("%s %s %d: %s, want %s", c.dst, c.proto, c.port, r.Verdict, c.verdict)
		}
	}
	// Without a port the service is a condition.
	r, _ := Lookup(st.Current(), Query{Src: a("10.9.0.5"), Dst: a("10.0.0.11"), Proto: "tcp"})
	if r.Verdict != "drop" || len(r.Maybe) != 1 {
		t.Errorf("no port: %+v", r)
	}
}
