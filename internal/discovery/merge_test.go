package discovery

import (
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	wired = "00:1B:21:00:00:01" // global
	wifi  = "3C:52:82:00:00:02" // global
	priv1 = "DA:A1:19:00:00:01" // locally administered: private
	priv2 = "DA:A1:19:00:00:02"
)

// A dual-homed laptop: wired and Wi-Fi are two devices until merged; the
// merge shows them as one with every entry, a field choice decides the
// name, and removing the merge separates them with nothing lost.
func TestMergeAndUnmerge(t *testing.T) {
	in, now := clocked()
	in.Observe(Device{IP: "10.0.0.10", MAC: wired, Hostname: "laptop", Source: "dhcp"})
	in.Observe(Device{IP: "10.0.1.10", MAC: wifi, Hostname: "Laptop-WiFi", Source: "dhcp"})
	*now = now.Add(time.Minute)
	a, b := DeviceIDForMAC(wired), DeviceIDForMAC(wifi)
	if n := len(in.Snapshot()); n != 2 {
		t.Fatalf("before the merge: %d devices", n)
	}
	in.SetMerges([]Merge{{ID: "m1", Devices: []string{a, b}, Choices: map[string]string{AttrName: b}}})
	d := one(t, in)
	if d.ID != a || d.MergeID != "m1" || !slices.Equal(d.Members, []string{a, b}) || d.Hostname != "Laptop-WiFi" {
		t.Fatalf("merged: %+v", d)
	}
	if !slices.Equal(d.Addresses, []string{"10.0.0.10", "10.0.1.10"}) && !slices.Equal(d.Addresses, []string{"10.0.1.10", "10.0.0.10"}) {
		t.Fatalf("addresses: %v", d.Addresses)
	}
	// Either device's ID or address finds the merged device.
	for _, k := range []string{b} {
		if got, ok := in.Device(k); !ok || got.ID != a {
			t.Errorf("Device(%s): %v %+v", k, ok, got.ID)
		}
	}
	if got, ok := in.ByAddress("10.0.1.10"); !ok || got.ID != a {
		t.Errorf("ByAddress: %v %s", ok, got.ID)
	}
	ev, _ := in.Evidence(b)
	if !slices.ContainsFunc(ev, func(e Evidence) bool { return e.Device == b && e.Value == "Laptop-WiFi" }) ||
		!slices.ContainsFunc(ev, func(e Evidence) bool { return e.Device == a && e.Value == "laptop" }) {
		t.Fatalf("merged evidence: %+v", ev)
	}
	// Un-merge.
	in.SetMerges(nil)
	if s := in.Snapshot(); len(s) != 2 || s[0].MergeID != "" {
		t.Fatalf("after un-merge: %+v", s)
	}
	if d, _ := in.Device(a); d.Hostname != "laptop" {
		t.Fatalf("a lost its name: %+v", d)
	}
}

// A phone rotates its private MAC: the new MAC brings the same DHCP client
// ID, and is attached to the phone instead of making a new device.
func TestRotatedMACAttachesByClientID(t *testing.T) {
	in, _ := clocked()
	in.Observe(Device{MAC: priv1, Hostname: "pixel", ClientID: "ff00112233445566", Source: "dhcp"})
	in.Observe(Device{MAC: priv2, Hostname: "pixel", ClientID: "ff00112233445566", Source: "dhcp"})
	d := one(t, in)
	if len(d.AttachedMACs) != 1 || !strings.HasPrefix(d.AttachedMACs[0], priv2+" by DHCP client ID") {
		t.Fatalf("not attached: %+v", d)
	}
	// Later observations of the new MAC (ARP) reach the same device.
	in.Observe(Device{IP: "10.0.0.33", MAC: priv2, Source: "arp"})
	if d := one(t, in); !slices.Contains(d.Addresses, "10.0.0.33") {
		t.Fatalf("ARP of the attached MAC: %+v", d)
	}
}

// A client ID made from the MAC names nothing more than the MAC, and a
// global MAC is never attached: both stay separate devices.
func TestNoAttachWithoutAnExactIdentifier(t *testing.T) {
	in, _ := clocked()
	in.Observe(Device{MAC: priv1, ClientID: "01" + strings.ReplaceAll(strings.ToLower(priv1), ":", ""), Source: "dhcp"})
	in.Observe(Device{MAC: priv2, ClientID: "01" + strings.ReplaceAll(strings.ToLower(priv2), ":", ""), Source: "dhcp"})
	in.Observe(Device{MAC: wired, ClientID: "ff00aa", Source: "dhcp"})
	in.Observe(Device{MAC: wifi, ClientID: "ff00aa", Source: "dhcp"})
	if n := len(in.Snapshot()); n != 4 {
		t.Fatalf("%d devices, want 4", n)
	}
	// The two global MACs with one client ID are only a suggestion.
	s := in.Suggestions()
	if len(s) != 1 || !strings.Contains(strings.Join(s[0].Reasons, ";"), "the same DHCP client ID ff00aa") {
		t.Fatalf("suggestions: %+v", s)
	}
}

func TestSuggestions(t *testing.T) {
	cases := []struct {
		name string
		obs  []Device
		want string // "" for no suggestion
	}{
		{"private MAC, same name, options and vendor class", []Device{
			{MAC: priv1, Hostname: "iphone", DHCPFingerprint: "1,121,3,6,15", DHCPVendorClass: "", Source: "dhcp"},
			{MAC: priv2, Hostname: "iPhone", DHCPFingerprint: "1,121,3,6,15", DHCPVendorClass: "", Source: "dhcp"}},
			`the same name "iphone"`},
		{"private MAC, same name, other options", []Device{
			{MAC: priv1, Hostname: "iphone", DHCPFingerprint: "1,121,3,6,15", Source: "dhcp"},
			{MAC: priv2, Hostname: "iphone", DHCPFingerprint: "1,3,6", Source: "dhcp"}}, ""},
		{"wired and Wi-Fi: same name and user at the same time", []Device{
			{MAC: wired, Hostname: "laptop", User: "alice", Source: "nac"},
			{MAC: wifi, Hostname: "laptop", User: "alice", Source: "nac"}}, "wired and Wi-Fi?"},
		{"same user, other names: a person with two machines", []Device{
			{MAC: wired, Hostname: "laptop", User: "alice", Source: "nac"},
			{MAC: wifi, Hostname: "phone", User: "alice", Source: "nac"}}, ""},
		{"same client certificate", []Device{
			{MAC: wired, Certificate: "1f2e@Testudo NAC CA", Source: "nac"},
			{MAC: wifi, Certificate: "1f2e@Testudo NAC CA", Source: "nac"}}, "the same client certificate"},
		{"same LLDP chassis behind two records", []Device{
			{IP: "lldp:00:11:22:33:44:55", LLDPChassisID: "00:11:22:33:44:55", Source: "lldp"},
			{IP: "10.0.0.2", MAC: wired, LLDPChassisID: "00:11:22:33:44:55", Source: "snmp"}}, "the same LLDP chassis"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in, _ := clocked()
			for _, o := range c.obs {
				in.Observe(o)
			}
			s := in.Suggestions()
			switch {
			case c.want == "" && len(s) != 0:
				t.Fatalf("unexpected: %+v", s)
			case c.want != "" && (len(s) != 1 || !strings.Contains(strings.Join(s[0].Reasons, ";"), c.want)):
				t.Fatalf("want %q: %+v", c.want, s)
			}
		})
	}
	// Merged devices are not suggested again.
	in, _ := clocked()
	in.Observe(Device{MAC: wired, Certificate: "c@ca", Source: "nac"})
	in.Observe(Device{MAC: wifi, Certificate: "c@ca", Source: "nac"})
	in.SetMerges([]Merge{{ID: "m", Devices: []string{DeviceIDForMAC(wired), DeviceIDForMAC(wifi)}}})
	if s := in.Suggestions(); len(s) != 0 {
		t.Fatalf("a merged pair suggested: %+v", s)
	}
}

// A VM that changes its address needs no merge: one MAC is one device.
func TestVMWithChangingAddressIsOneDevice(t *testing.T) {
	in, now := clocked()
	for i, ip := range []string{"10.0.0.50", "10.0.0.51", "10.0.0.52"} {
		*now = now.Add(time.Duration(i) * time.Hour)
		in.Observe(Device{IP: ip, MAC: "52:54:00:00:00:99", Source: "arp"})
	}
	if d := one(t, in); d.IP != "10.0.0.52" || len(in.Suggestions()) != 0 {
		t.Fatalf("%+v", d)
	}
}
