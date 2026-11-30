package setupconsole

import (
	"net/netip"
	"reflect"
	"strings"
	"testing"
)

func factoryScope() Scope {
	return Scope{Name: "lan-dhcp", Subnet: "192.168.1.0/24", Pools: []string{"192.168.1.100-192.168.1.199"},
		Router: "192.168.1.1", DNSServers: []string{"192.168.1.1", "9.9.9.9"}, NTPServers: []string{"192.168.1.1"},
		Reservations: []string{"192.168.1.20", ""}}
}

// Every address keeps its place in the network; addresses elsewhere stay.
func TestReaddressKeepsPlaces(t *testing.T) {
	got, err := Readdress(factoryScope(), netip.MustParsePrefix("192.168.1.1/24"), netip.MustParsePrefix("10.20.0.1/24"))
	if err != nil {
		t.Fatal(err)
	}
	want := Scope{Name: "lan-dhcp", Subnet: "10.20.0.0/24", Pools: []string{"10.20.0.100-10.20.0.199"}, Router: "10.20.0.1",
		DNSServers: []string{"10.20.0.1", "9.9.9.9"}, NTPServers: []string{"10.20.0.1"}, Reservations: []string{"10.20.0.20", ""}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	// A larger network takes the same places.
	got, err = Readdress(factoryScope(), netip.MustParsePrefix("192.168.1.1/24"), netip.MustParsePrefix("10.0.0.1/16"))
	if err != nil || got.Subnet != "10.0.0.0/16" || got.Pools[0] != "10.0.0.100-10.0.0.199" {
		t.Fatalf("/16: %+v %v", got, err)
	}
}

func TestReaddressRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		scope     func(Scope) Scope
		old, next string
		want      string
	}{
		"pool beyond a smaller network": {nil, "192.168.1.1/24", "10.0.0.1/26", "no place"},
		"pool over the new address":     {nil, "192.168.1.1/24", "10.0.0.150/24", "would hold the interface's address"},
		"another subnet": {func(s Scope) Scope { s.Subnet = "192.168.2.0/24"; return s },
			"192.168.1.1/24", "10.0.0.1/24", "not the interface's network"},
		"reservation on the new address": {func(s Scope) Scope { s.Reservations = []string{"192.168.1.20"}; return s },
			"192.168.1.1/24", "10.0.0.20/24", "reservation would take"},
		"pool that is not a range": {func(s Scope) Scope { s.Pools = []string{"192.168.1.100"}; return s },
			"192.168.1.1/24", "10.0.0.1/24", "not a range"},
	} {
		s := factoryScope()
		if c.scope != nil {
			s = c.scope(s)
		}
		_, err := Readdress(s, netip.MustParsePrefix(c.old), netip.MustParsePrefix(c.next))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

func TestParseLANAddress(t *testing.T) {
	if p, err := ParseLANAddress(" 10.0.0.1/24 "); err != nil || p.String() != "10.0.0.1/24" {
		t.Fatalf("%v %v", p, err)
	}
	for _, bad := range []string{"10.0.0.1", "10.0.0.0/24", "10.0.0.255/24", "fd00::1/64", "10.0.0.1/31", "10.0.0.1/7", "x"} {
		if _, err := ParseLANAddress(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
