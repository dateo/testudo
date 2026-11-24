package fwrender

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestRADIUSInput: the input chain lets each RADIUS client reach
// FreeRADIUS on its ports only (network access R6); an accounting-only
// client gets no access-request port.
func TestRADIUSInput(t *testing.T) {
	f := full(t)
	f.add(&model.Credential{Meta: meta(190, "sw-secret"), Type: "password", ValueSet: true},
		&model.RADIUSClient{Meta: meta(191, "sw-core"), Enabled: true, Addresses: []string{"10.0.0.2", "fd00::2"},
			Secret: model.Ref[model.Credential]{ID: id(190)}, Vendor: "voss", RadSec: true},
		&model.RADIUSClient{Meta: meta(192, "vpn"), Enabled: true, Addresses: []string{"10.66.30.0/24"},
			Secret: model.Ref[model.Credential]{ID: id(190)}, Vendor: "generic", AccountingOnly: true, AccountingPort: 11813},
		&model.RADIUSClient{Meta: meta(193, "off"), Enabled: false, Addresses: []string{"10.0.0.9"},
			Secret: model.Ref[model.Credential]{ID: id(190)}, Vendor: "generic"})
	out := f.render(opts())
	for _, want := range []string{
		`ip saddr { 10.0.0.2/32 } udp dport { 1812, 1813 } counter accept comment "radius_client:` + id(191) + `:radius"`,
		`ip6 saddr { fd00::2/128 } udp dport { 1812, 1813 } counter accept`,
		`ip saddr { 10.0.0.2/32 } tcp dport 2083 counter accept comment "radius_client:` + id(191) + `:radsec"`,
		`ip saddr { 10.66.30.0/24 } udp dport { 1813, 11813 } counter accept comment "radius_client:` + id(192) + `:radius"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing: %s", want)
		}
	}
	if strings.Contains(out, id(193)) {
		t.Error("a disabled client is let in")
	}
	// On an HA pair only the shared address is reachable.
	r := &renderer{st: f.store.Current(), opt: opts()}
	in := strings.Join(r.radiusInput([]string{"10.0.0.1/24"}), "\n")
	if !strings.Contains(in, "ip daddr { 10.0.0.1 }") || strings.Contains(in, "ip6 saddr") {
		t.Errorf("HA: %s", in)
	}
}
