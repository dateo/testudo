package discovery

import (
	"slices"
	"testing"
	"time"
)

// clock is an inventory whose time the test sets.
func clocked() (*Inventory, *time.Time) {
	in := NewInventory()
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	in.now = func() time.Time { return now }
	return in, &now
}

func one(t *testing.T, in *Inventory) Device {
	t.Helper()
	s := in.Snapshot()
	if len(s) != 1 {
		t.Fatalf("want one device, have %d: %+v", len(s), s)
	}
	return s[0]
}

func TestDeviceIDIsTheSameOnEveryMember(t *testing.T) {
	a, b := NewInventory(), NewInventory()
	a.Observe(Device{IP: "10.0.0.5", MAC: "52:54:00:aa:bb:cc", Source: "arp"})
	b.Observe(Device{IP: "10.0.0.9", MAC: "52:54:00:AA:BB:CC", Source: "dhcp"})
	if one(t, a).ID != one(t, b).ID || one(t, a).ID != DeviceIDForMAC("52:54:00:aa:bb:cc") {
		t.Fatalf("IDs differ: %s %s", one(t, a).ID, one(t, b).ID)
	}
}

func TestAddressOnlyDeviceFoldsIntoItsMAC(t *testing.T) {
	in, _ := clocked()
	in.Observe(Device{IP: "10.0.0.5", Source: "icmp"})
	first := one(t, in).ID
	in.Observe(Device{IP: "10.0.0.5", OpenPorts: []uint16{22}, Source: "tcp-probe"})
	in.Observe(Device{IP: "10.0.0.5", MAC: "52:54:00:00:00:05", Source: "arp"})
	d := one(t, in)
	if d.ID != DeviceIDForMAC("52:54:00:00:00:05") || !slices.Equal(d.OpenPorts, []uint16{22}) {
		t.Fatalf("not folded: %+v", d)
	}
	// The first ID still finds it, and the store hears the old one is gone.
	if got, ok := in.Device(first); !ok || got.ID != d.ID {
		t.Fatalf("alias lost: %v %+v", ok, got)
	}
	changed, removed := in.Changes()
	if len(changed) != 1 || !slices.Contains(removed, first) || !slices.Contains(changed[0].Aliases, first) {
		t.Fatalf("changes: %+v %v", changed, removed)
	}
}

func TestAddressMovesToAnotherDevice(t *testing.T) {
	in, now := clocked()
	in.Observe(Device{IP: "10.0.0.7", MAC: "52:54:00:00:00:0a", Source: "arp"})
	*now = now.Add(time.Hour)
	in.Observe(Device{IP: "10.0.0.7", MAC: "52:54:00:00:00:0b", Source: "arp"})
	a, _ := in.Device(DeviceIDForMAC("52:54:00:00:00:0a"))
	b, _ := in.ByAddress("10.0.0.7")
	if len(a.Addresses) != 0 || b.ID != DeviceIDForMAC("52:54:00:00:00:0b") {
		t.Fatalf("address did not move: a=%v b=%s", a.Addresses, b.ID)
	}
	ev, _ := in.Evidence(a.ID)
	if !slices.ContainsFunc(ev, func(e Evidence) bool { return e.Attr == AttrAddress && !e.Current() }) {
		t.Fatalf("the old address is not kept as history: %+v", ev)
	}
}

func TestPrecedence(t *testing.T) {
	in, now := clocked()
	ip := "10.0.0.20"
	in.Observe(Device{IP: ip, MAC: "52:54:00:00:00:20", OSHint: "Linux 5.x", OSConfidence: 61, Source: "nmap"})
	in.Observe(Device{IP: ip, OSHint: "Android", Source: "dhcp_fp"})
	d := one(t, in)
	if d.OSHint != "Linux 5.x" || d.Provenance[AttrOS] != (Provenance{Source: "nmap", At: *now, Confidence: 61}) {
		t.Fatalf("a lower-ranked source won: %q %+v", d.OSHint, d.Provenance[AttrOS])
	}
	// Manual wins over everything.
	in.Observe(Device{IP: ip, OSHint: "FreeBSD 14", Source: SourceManual})
	if d := one(t, in); d.OSHint != "FreeBSD 14" {
		t.Fatalf("manual lost: %q", d.OSHint)
	}
	// Within one rank the fresher, more confident entry wins: mDNS and an
	// unranked source both rank 50.
	in2, now2 := clocked()
	in2.Observe(Device{IP: ip, Hostname: "old-name", Source: "mdns"})
	*now2 = now2.Add(72 * time.Hour)
	in2.Observe(Device{IP: ip, Hostname: "new-name", Source: "upnp"})
	if d := one(t, in2); d.Hostname != "new-name" {
		t.Fatalf("a stale entry of the same rank won: %q", d.Hostname)
	}
}

func TestSourceChangesItsValue(t *testing.T) {
	in, now := clocked()
	in.Observe(Device{IP: "10.0.0.30", Hostname: "a", Source: "dhcp"})
	*now = now.Add(time.Minute)
	in.Observe(Device{IP: "10.0.0.30", Hostname: "b", Source: "dhcp"})
	d := one(t, in)
	ev, _ := in.Evidence(d.ID)
	var names []string
	for _, e := range ev {
		if e.Attr == AttrName {
			names = append(names, e.Value+map[bool]string{true: "", false: "(closed)"}[e.Current()])
		}
	}
	if d.Hostname != "b" || !slices.Equal(names, []string{"b", "a(closed)"}) {
		t.Fatalf("history: %q %v", d.Hostname, names)
	}
}

func TestHistoryIsBounded(t *testing.T) {
	in, now := clocked()
	for i := range historyPerAttr + 20 {
		*now = now.Add(time.Minute)
		in.Observe(Device{IP: "10.0.0.31", Hostname: "n" + string(rune('a'+i%26)) + string(rune('a'+i/26)), Source: "dhcp"})
	}
	ev, _ := in.Evidence(one(t, in).ID)
	n := 0
	for _, e := range ev {
		if e.Attr == AttrName {
			n++
		}
	}
	if n != historyPerAttr+1 {
		t.Fatalf("name entries: %d", n)
	}
}

func TestScanClosesOnlyWhatItCovered(t *testing.T) {
	in, _ := clocked()
	ip := "10.0.0.40"
	in.Observe(Device{IP: ip, OpenPorts: []uint16{22, 80, 8080}, Services: []string{"22/tcp ssh OpenSSH 9.6", "80/tcp http nginx"}, Source: "nmap"})
	// A scan of 1-1000 finds 22 only: 80 closed, 8080 not looked at.
	in.Observe(Device{IP: ip, OpenPorts: []uint16{22}, Services: []string{"22/tcp ssh OpenSSH 9.7"}, ScannedPorts: "1-1000", Source: "nmap"})
	d := one(t, in)
	if !slices.Equal(d.OpenPorts, []uint16{22, 8080}) || !slices.Equal(d.Services, []string{"22/tcp ssh OpenSSH 9.7"}) {
		t.Fatalf("after the scan: %v %v", d.OpenPorts, d.Services)
	}
	// A probe adds what it saw and closes nothing.
	in.Observe(Device{IP: ip, OpenPorts: []uint16{443}, Source: "tcp-probe"})
	if d := one(t, in); !slices.Equal(d.OpenPorts, []uint16{22, 443, 8080}) {
		t.Fatalf("after the probe: %v", d.OpenPorts)
	}
}

func TestPortScope(t *testing.T) {
	s := PortScope("1-1000,3389, 5900-5901")
	for p, want := range map[uint16]bool{1: true, 1000: true, 1001: false, 3389: true, 5901: true, 5902: false} {
		if s.Covers(p) != want {
			t.Errorf("Covers(%d) = %v", p, !want)
		}
	}
	if !PortScope("").Covers(65535) {
		t.Error("an empty scope covers every port")
	}
}

func TestLLDPNeighbourWithoutAddress(t *testing.T) {
	in, _ := clocked()
	in.Observe(Device{IP: "lldp:00:11:22:33:44:55", LLDPChassisID: "00:11:22:33:44:55", SysName: "sw1", Source: "lldp"})
	in.Observe(Device{IP: "lldp:00:11:22:33:44:55", LLDPChassisID: "00:11:22:33:44:55", LLDPPortID: "ge-0/0/1", Source: "lldp"})
	d := one(t, in)
	if d.IP != "lldp:00:11:22:33:44:55" || d.SysName != "sw1" || d.LLDPPortID != "ge-0/0/1" || len(d.Addresses) != 0 {
		t.Fatalf("%+v", d)
	}
}

func TestResolversAreEvidenceNotLiveness(t *testing.T) {
	in, now := clocked()
	in.Observe(Device{IP: "10.0.0.50", MAC: "00:1b:21:00:00:50", Source: "arp"})
	seen := one(t, in).LastSeen
	*now = now.Add(time.Hour)
	in.SetHostname("10.0.0.50", "printer.lan", "rdns")
	in.Enrich("10.0.0.50", "printer", "global")
	d := one(t, in)
	if d.Hostname != "printer.lan" || d.DeviceType != "printer" || !d.LastSeen.Equal(seen) || d.MACType != "global" {
		t.Fatalf("%+v", d)
	}
	// A name from the device itself outranks reverse DNS.
	in.Observe(Device{IP: "10.0.0.50", Hostname: "HP-LaserJet", Source: "mdns"})
	if d := one(t, in); d.Hostname != "HP-LaserJet" {
		t.Fatalf("rdns outranked mdns: %q", d.Hostname)
	}
}

func TestChangesAndLoadRoundTrip(t *testing.T) {
	in, now := clocked()
	in.Observe(Device{IP: "10.0.0.60", MAC: "52:54:00:00:00:60", Hostname: "nas", Source: "dhcp"})
	in.Observe(Device{IP: "10.0.0.61", Source: "icmp"})
	changed, _ := in.Changes()
	if again, _ := in.Changes(); len(changed) != 2 || len(again) != 0 {
		t.Fatalf("changes: %d then %d", len(changed), len(again))
	}
	out, _ := clocked()
	out.now = func() time.Time { return *now }
	out.Load(changed)
	if a, b := in.Snapshot(), out.Snapshot(); len(a) != 2 || !slices.EqualFunc(a, b, func(x, y Device) bool {
		return x.ID == y.ID && x.IP == y.IP && x.Hostname == y.Hostname && x.MAC == y.MAC
	}) {
		t.Fatalf("round trip:\n%+v\n%+v", a, b)
	}
	if d, ok := out.ByAddress("10.0.0.60"); !ok || d.Hostname != "nas" {
		t.Fatalf("address index not rebuilt: %v %+v", ok, d)
	}
}

func TestMarkStaleRemoves(t *testing.T) {
	in, now := clocked()
	in.Observe(Device{IP: "10.0.0.70", Source: "icmp"})
	id := one(t, in).ID
	in.Changes()
	*now = now.Add(2 * time.Hour)
	if n := in.MarkStale(time.Hour); n != 1 {
		t.Fatalf("removed %d", n)
	}
	if _, ok := in.ByAddress("10.0.0.70"); ok {
		t.Fatal("the address still points at a removed device")
	}
	if _, removed := in.Changes(); !slices.Equal(removed, []string{id}) {
		t.Fatalf("removed: %v", removed)
	}
}
