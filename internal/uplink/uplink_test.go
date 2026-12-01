package uplink

import (
	"net/netip"
	"testing"
)

func pfx(s ...string) []netip.Prefix {
	var out []netip.Prefix
	for _, v := range s {
		out = append(out, netip.MustParsePrefix(v))
	}
	return out
}

func TestClashes(t *testing.T) {
	others := map[string][]netip.Prefix{"port2": pfx("192.168.1.1/24", "fd00::1/64"), "port3": pfx("10.20.0.1/16")}
	cases := []struct {
		name string
		got  []netip.Prefix
		want int
	}{
		{"behind a FRITZ!Box", pfx("192.168.178.20/24"), 0},
		{"behind a router on the LAN's network", pfx("192.168.1.23/24"), 1},
		{"a wider network covering the LAN", pfx("192.168.0.20/16"), 1},
		{"IPv6 and link-local do not count", pfx("fd00::2/64", "169.254.3.4/16"), 0},
		{"inside another interface's network", pfx("10.20.30.40/24"), 1},
	}
	for _, c := range cases {
		got := Clashes(map[string][]netip.Prefix{"port1": c.got}, others)
		if len(got) != c.want {
			t.Errorf("%s: %d clashes %v, want %d", c.name, len(got), got, c.want)
		}
	}
	c := Clashes(map[string][]netip.Prefix{"port1": pfx("192.168.1.23/24")}, others)[0]
	if want := "port1 got 192.168.1.23/24 from the router in front, in the same network as port2 (192.168.1.1/24)"; c.String() != want {
		t.Errorf("String() = %q, want %q", c, want)
	}
}

func TestSuggestLAN(t *testing.T) {
	if got := SuggestLAN(pfx("192.168.1.23/24")); got.String() != "192.168.10.1/24" {
		t.Errorf("SuggestLAN = %s, want 192.168.10.1/24", got)
	}
	if got := SuggestLAN(pfx("192.168.10.5/24", "192.168.20.0/22")); got.String() != "192.168.30.1/24" {
		t.Errorf("SuggestLAN = %s, want 192.168.30.1/24", got)
	}
	if got := SuggestLAN(pfx("0.0.0.0/0")); got.IsValid() {
		t.Errorf("SuggestLAN with everything taken = %s, want none", got)
	}
}

func TestRouterName(t *testing.T) {
	if got := RouterName("3c:a6:2f:12:34:56"); got != "FRITZ!Box" {
		t.Errorf("RouterName(AVM) = %q", got)
	}
	if got := RouterName("02:00:00:00:00:01"); got != "" {
		t.Errorf("RouterName(local) = %q, want empty", got)
	}
}
