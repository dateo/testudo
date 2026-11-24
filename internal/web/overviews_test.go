package web

import "testing"

func TestOverviewFigures(t *testing.T) {
	for _, c := range []struct {
		v          float64
		want, unit string
	}{{0, "0.00", "bit/s"}, {950, "950", "bit/s"}, {1_240_000_000, "1.24", "Gbit/s"}, {45_600, "45.6", "kbit/s"}} {
		if v, u := bits(c.v); v != c.want || u != c.unit {
			t.Errorf("bits(%v) = %s %s, want %s %s", c.v, v, u, c.want, c.unit)
		}
	}
	for n, want := range map[int64]string{0: "0", 999: "999", 8412: "8,412", 1234567: "1,234,567", -4200: "-4,200"} {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %s, want %s", n, got, want)
		}
	}
	for iface, want := range map[string]bool{"eth0": true, "wg0": true, "docker0": false, "veth12": false, "lo": false, "br-abc": false} {
		if counted(iface) != want {
			t.Errorf("counted(%s) != %v", iface, want)
		}
	}
}
