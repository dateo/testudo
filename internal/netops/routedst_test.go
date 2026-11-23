package netops

import (
	"net"
	"testing"

	"golang.org/x/sys/unix"
)

// The netlink library reports a default route as 0.0.0.0/0 or ::/0; an
// Ubuntu 24.04 host's "default via 10.0.0.2" came back that way, and the
// doctor said "no default route".
func TestRouteDstDefault(t *testing.T) {
	_, v4, _ := net.ParseCIDR("0.0.0.0/0")
	_, v6, _ := net.ParseCIDR("::/0")
	_, lan, _ := net.ParseCIDR("10.66.80.0/24")
	for _, c := range []struct {
		dst      *net.IPNet
		family   int
		dst2, f2 string
	}{
		{v4, unix.AF_INET, "default", "ipv4"},
		{v6, unix.AF_INET6, "default", "ipv6"},
		{nil, unix.AF_INET, "default", "ipv4"},
		{nil, unix.AF_INET6, "default", "ipv6"},
		{lan, unix.AF_INET, "10.66.80.0/24", "ipv4"},
	} {
		if d, f := RouteDst(c.dst, c.family); d != c.dst2 || f != c.f2 {
			t.Errorf("%v family %d: %s %s, want %s %s", c.dst, c.family, d, f, c.dst2, c.f2)
		}
	}
}
