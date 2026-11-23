package engine

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// An interface is scanned as its IPv4 networks, a zone as those of its
// interfaces; more than a /16 in all is refused.
func TestScanTargets(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	nets := map[string][]netip.Prefix{
		"lan":   {netip.MustParsePrefix("192.168.1.0/24"), netip.MustParsePrefix("192.168.1.0/24")},
		"lan2":  {netip.MustParsePrefix("192.168.2.0/24"), netip.MustParsePrefix("192.168.2.128/25")},
		"wide":  {netip.MustParsePrefix("10.0.0.0/16"), netip.MustParsePrefix("10.1.0.0/24")},
		"empty": nil,
	}
	old := ifaceNets
	ifaceNets = func(dev string) ([]netip.Prefix, error) {
		n, ok := nets[dev]
		if !ok {
			return nil, errors.New("no such device")
		}
		return n, nil
	}
	t.Cleanup(func() { ifaceNets = old })
	ctx := context.Background()
	zone := &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f1", Name: "inside"}, DefaultAction: "drop"}
	if _, err := e.conf.store.Create(ctx, "test", zone); err != nil {
		t.Fatal(err)
	}
	for i, dev := range []string{"lan", "lan2"} {
		ifc := &model.Interface{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f" + string(rune('2'+i)), Name: "if-" + dev}, Device: dev,
			Zone: model.Ref[model.Zone]{ID: zone.ID}, Enabled: true}
		if _, err := e.conf.store.Create(ctx, "test", ifc); err != nil {
			t.Fatal(err)
		}
	}
	for in, want := range map[string]string{
		"10.0.0.7":     "10.0.0.7",
		"10.0.0.0/24":  "10.0.0.0/24",
		"lan":          "192.168.1.0/24",
		"zone:inside":  "192.168.1.0/24 192.168.2.0/24",
		"zone:nowhere": "no zone",
		"wide":         "at most a /16",
		"empty":        "no IPv4 network",
		"nosuch":       "no such device",
		"10.0.0.0/8":   "too large",
	} {
		got, err := e.scanTarget(in)
		if err != nil {
			got = err.Error()
		}
		if !strings.Contains(got, want) {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
}
