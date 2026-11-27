package discovery

import (
	"slices"
	"testing"
)

// Journeys of docs/development/testing/journeys.md about the inventory. Those
// marked KnownBroken are not built yet.

// J7: a device that changes its address is the same device: a laptop
// with a new lease is not a second device.
func TestJourneyJ7SameMACNewAddressIsOneDevice(t *testing.T) {
	in := NewInventory()
	in.Observe(Device{IP: "192.168.1.50", MAC: "52:54:00:12:34:56", Source: "arp"})
	in.Observe(Device{IP: "192.168.1.77", MAC: "52:54:00:12:34:56", Source: "arp"})
	if n := len(in.Snapshot()); n != 1 {
		t.Fatalf("one MAC, two addresses: %d devices", n)
	}
}

// J5: what nmap reports is evidence with its confidence: a 61 % OS guess
// stays a guess (nmap_test.go has the fixtures).
func TestJourneyJ5NmapOSKeepsItsAccuracy(t *testing.T) {
	in := NewInventory()
	devs := nmapFixture(t, "router-guess.xml")
	in.Observe(devs[0])
	d := in.Snapshot()[0]
	if p := d.Provenance[AttrOS]; d.OSHint != "OpenWrt 21.02 (Linux 5.4)" || p.Source != "nmap" || p.Confidence != 61 {
		t.Fatalf("OS %q from %+v", d.OSHint, p)
	}
}

// J5: a later scan that finds a port closed says so; a service switched
// off does not stay open forever.
func TestJourneyJ5ClosedPortLeavesTheDevice(t *testing.T) {
	in := NewInventory()
	in.Observe(Device{IP: "192.168.1.20", OpenPorts: []uint16{22, 80}, Source: "nmap"})
	in.Observe(Device{IP: "192.168.1.20", OpenPorts: []uint16{22}, Source: "nmap"})
	if got := in.Snapshot()[0].OpenPorts; slices.Contains(got, 80) {
		t.Fatalf("port 80 closed in the last scan is still open: %v", got)
	}
}

// J8: a weaker source does not overwrite a stronger one: an mDNS guess
// does not replace the name the DHCP server handed out.
func TestJourneyJ8WeakerSourceDoesNotOverwrite(t *testing.T) {
	in := NewInventory()
	in.Observe(Device{IP: "192.168.1.30", Hostname: "nas", Source: "dhcp"})
	in.Observe(Device{IP: "192.168.1.30", Hostname: "Living-Room-TV", Source: "mdns"})
	if got := in.Snapshot()[0].Hostname; got != "nas" {
		t.Fatalf("an mDNS name replaced the DHCP one: %q", got)
	}
}
