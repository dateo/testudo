package discovery

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/testutil"
)

// Journeys of docs/integration/journeys.md that the inventory does not
// carry yet. Each is expected to fail until the journey is built.

// J7: a device that changes its address is the same device. The inventory
// is keyed by address, so a laptop that gets a new lease is a second
// device and the first one goes stale.
func TestJourneyJ7SameMACNewAddressIsOneDevice(t *testing.T) {
	testutil.KnownBroken(t, "J7", func(t testing.TB) {
		in := NewInventory()
		in.Observe(Device{IP: "192.168.1.50", MAC: "52:54:00:12:34:56", Source: "arp"})
		in.Observe(Device{IP: "192.168.1.77", MAC: "52:54:00:12:34:56", Source: "arp"})
		if n := len(in.Snapshot()); n != 1 {
			t.Fatalf("one MAC, two addresses: %d devices", n)
		}
	})
}

// J5: what nmap reports is evidence with its confidence; the OS match's
// accuracy is dropped, so a 60 % guess reads like a fact.
func TestJourneyJ5NmapOSKeepsItsAccuracy(t *testing.T) {
	testutil.KnownBroken(t, "J5", func(t testing.TB) {
		devs, err := parseNmapXML([]byte(`<nmaprun><host><status state="up"/>
<address addr="192.168.1.20" addrtype="ipv4"/>
<os><osmatch name="Linux 5.0 - 5.14" accuracy="61"/></os></host></nmaprun>`))
		if err != nil || len(devs) != 1 {
			t.Fatalf("parse: %v %d", err, len(devs))
		}
		if s := fmt.Sprintf("%+v", devs[0]); !strings.Contains(s, "61") {
			t.Fatalf("the OS match's accuracy is lost: %s", s)
		}
	})
}

// J5: a later scan that finds a port closed says so. Ports only
// accumulate, so a service that was switched off stays open forever.
func TestJourneyJ5ClosedPortLeavesTheDevice(t *testing.T) {
	testutil.KnownBroken(t, "J5", func(t testing.TB) {
		in := NewInventory()
		in.Observe(Device{IP: "192.168.1.20", OpenPorts: []uint16{22, 80}, Source: "nmap"})
		in.Observe(Device{IP: "192.168.1.20", OpenPorts: []uint16{22}, Source: "nmap"})
		if got := in.Snapshot()[0].OpenPorts; slices.Contains(got, 80) {
			t.Fatalf("port 80 closed in the last scan is still open: %v", got)
		}
	})
}

// J7/J8: a weaker source does not overwrite a stronger one. The last
// observation wins whatever it is, so an mDNS guess replaces the name the
// DHCP server handed out.
func TestJourneyJ8WeakerSourceDoesNotOverwrite(t *testing.T) {
	testutil.KnownBroken(t, "J8", func(t testing.TB) {
		in := NewInventory()
		in.Observe(Device{IP: "192.168.1.30", Hostname: "nas", Source: "dhcp"})
		in.Observe(Device{IP: "192.168.1.30", Hostname: "Living-Room-TV", Source: "mdns"})
		if got := in.Snapshot()[0].Hostname; got != "nas" {
			t.Fatalf("an mDNS name replaced the DHCP one: %q", got)
		}
	})
}
