package services

import (
	"strings"
	"testing"
)

// The overlay names first, then the IANA registry, ranges included.
func TestLookupPrecedence(t *testing.T) {
	for _, c := range []struct {
		proto string
		port  uint16
		want  string
	}{
		{"tcp", 443, "HTTPS"}, // the overlay's friendly name
		{"TCP", 3389, "RDP"},  // case does not matter
		{"tcp", 179, "bgp"},   // only in IANA
		{"tcp", 6010, "x11"},  // inside an IANA range
		{"udp", 65000, ""},    // nobody's
		{"sctp", 443, ""},     // only tcp and udp are named
	} {
		if got := Name(c.proto, c.port); got != c.want {
			t.Errorf("%s/%d: %q, want %q", c.proto, c.port, got, c.want)
		}
	}
	if !IsEncrypted("tcp", 443) || IsEncrypted("tcp", 179) {
		t.Error("encryption comes from the overlay only")
	}
}

// Rules name the overlay only: the registry must not change what a
// service group renders into.
func TestCatalogIsTheOverlay(t *testing.T) {
	for _, e := range Catalog() {
		if e.Source != "built-in" {
			t.Fatalf("%+v in the catalogue", e)
		}
	}
	reg, about := Registry()
	if len(reg) < 5000 || !strings.Contains(about, "iana.org") {
		t.Fatalf("%d entries; %q", len(reg), about)
	}
}
