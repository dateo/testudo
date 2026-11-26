package units

import "testing"

func TestDecimalPrefixes(t *testing.T) {
	for n, want := range map[uint64]string{0: "0 B", 999: "999 B", 1000: "1.0 kB", 1536: "1.5 kB", 1 << 20: "1.0 MB",
		1_000_000_000: "1.0 GB", 250_000_000_000: "250 GB", ^uint64(0): "18.4 EB"} {
		if got := Bytes(n); got != want {
			t.Errorf("Bytes(%d) = %q, want %q", n, got, want)
		}
	}
	for v, want := range map[float64]string{0: "0 bit/s", 2_500_000: "2.5 Mbit/s", 10e9: "10.0 Gbit/s"} {
		if got := Bits(v); got != want {
			t.Errorf("Bits(%v) = %q, want %q", v, got, want)
		}
	}
}
