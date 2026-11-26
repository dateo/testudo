package netcheck

import (
	"testing"
	"time"
)

var cnow = time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)

func checksOf(fs []Finding) map[string]int {
	m := map[string]int{}
	for _, f := range fs {
		m[f.Check]++
	}
	return m
}

// Each check has a fixture that finds it and one that does not.
func TestConsistencyChecks(t *testing.T) {
	old := cnow.Add(-60 * 24 * time.Hour)
	nas := HostFact{ID: "h1", Name: "nas", Addresses: []string{"10.0.0.10"}, MAC: "52:54:00:00:00:10", Created: old}
	cases := []struct {
		name  string
		in    ModelInput
		check string
		want  int
	}{
		{"record to nothing", ModelInput{Records: []RecordFact{{ID: "r1", FQDN: "gone.lan", Type: "A", Values: []string{"10.0.0.99"}}}}, DNSUnknownAddress, 1},
		{"record to a device", ModelInput{Records: []RecordFact{{ID: "r1", FQDN: "tv.lan", Type: "A", Values: []string{"10.0.0.99"}}},
			Devices: []DeviceFact{{Addresses: []string{"10.0.0.99"}, LastSeen: cnow}}}, DNSUnknownAddress, 0},
		{"record copies a host", ModelInput{Hosts: []HostFact{nas}, Records: []RecordFact{{ID: "r1", FQDN: "nas.lan", Type: "A", Values: []string{"10.0.0.10"}}},
			LinkRecord: func(string, string) []byte { return []byte(`{}`) }, Devices: []DeviceFact{{MAC: nas.MAC, LastSeen: cnow}}}, CopyOfHost, 1},
		{"record of the host", ModelInput{Hosts: []HostFact{nas}, Records: []RecordFact{{ID: "r1", FQDN: "nas.lan", Type: "A", Values: []string{"10.0.0.10"}, TargetHost: "h1"}},
			Devices: []DeviceFact{{MAC: nas.MAC, LastSeen: cnow}}}, CopyOfHost, 0},
		{"reservation copies a host", ModelInput{Hosts: []HostFact{nas}, Reservations: []ReservationFact{{ScopeID: "s1", ScopeName: "lan4", Address: "10.0.0.10", MAC: nas.MAC, LinkObject: []byte(`{}`)}},
			Devices: []DeviceFact{{MAC: nas.MAC, LastSeen: cnow}}}, CopyOfHost, 1},
		{"reservation of another MAC", ModelInput{Hosts: []HostFact{nas}, Reservations: []ReservationFact{{ScopeID: "s1", Address: "10.0.0.11", MAC: "52:54:00:00:00:11"}},
			Devices: []DeviceFact{{MAC: nas.MAC, LastSeen: cnow}}}, CopyOfHost, 0},
		{"lease elsewhere", ModelInput{Hosts: []HostFact{nas}, Leases: []LeaseFact{{Address: "10.0.0.150", MAC: nas.MAC}}, Devices: []DeviceFact{{MAC: nas.MAC, LastSeen: cnow}}}, LeaseHostMismatch, 1},
		{"lease at the host's address", ModelInput{Hosts: []HostFact{nas}, Leases: []LeaseFact{{Address: "10.0.0.10", MAC: nas.MAC}}, Devices: []DeviceFact{{MAC: nas.MAC, LastSeen: cnow}}}, LeaseHostMismatch, 0},
		{"host unseen 60 days", ModelInput{Hosts: []HostFact{nas}, Devices: []DeviceFact{{MAC: nas.MAC, LastSeen: cnow.Add(-40 * 24 * time.Hour)}}}, HostWithoutDevice, 1},
		{"host seen today", ModelInput{Hosts: []HostFact{nas}, Devices: []DeviceFact{{Addresses: []string{"10.0.0.10"}, LastSeen: cnow}}}, HostWithoutDevice, 0},
		{"host made yesterday", ModelInput{Hosts: []HostFact{{ID: "h2", Name: "new", Addresses: []string{"10.0.0.20"}, Created: cnow.Add(-24 * time.Hour)}}}, HostWithoutDevice, 0},
		{"two hosts, one address", ModelInput{Hosts: []HostFact{nas, {ID: "h2", Name: "nas-old", Addresses: []string{"10.0.0.10"}, Created: cnow}}}, HostsShareAddress, 1},
		{"two hosts, two addresses", ModelInput{Hosts: []HostFact{nas, {ID: "h2", Name: "cam", Addresses: []string{"10.0.0.11"}, Created: cnow}}}, HostsShareAddress, 0},
		{"endpoint with another MAC", ModelInput{Hosts: []HostFact{nas}, Endpoints: []EndpointFact{{ID: "e1", Name: "nas", MAC: "52:54:00:00:00:99", Host: "h1", FixObject: []byte(`{}`)}}}, NACMACMismatch, 1},
		{"endpoint with the host's MAC", ModelInput{Hosts: []HostFact{nas}, Endpoints: []EndpointFact{{ID: "e1", Name: "nas", MAC: "52:54:00:00:00:10", Host: "h1"}}}, NACMACMismatch, 0},
		{"interface by name", ModelInput{ByName: []RefFact{{Kind: "dhcp_scope", Plural: "dhcp-scopes", ID: "s1", Name: "lan4"}}}, InterfaceByName, 1},
		{"interfaces by ID", ModelInput{}, InterfaceByName, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.in.Now = cnow
			fs := Consistency(c.in)
			if got := checksOf(fs)[c.check]; got != c.want {
				t.Fatalf("%s: %d findings, want %d: %+v", c.check, got, c.want, fs)
			}
			for _, f := range fs {
				if f.Check == c.check && (f.ID == "" || len(f.Actions) == 0 || f.Consequence == "") {
					t.Errorf("finding without ID, actions or consequence: %+v", f)
				}
			}
		})
	}
}

// A fix carries the write that makes it; an exception marks the finding
// as intended and keeps it.
func TestConsistencyFixesAndExceptions(t *testing.T) {
	in := ModelInput{Now: cnow, Records: []RecordFact{{ID: "r1", Version: 7, FQDN: "gone.lan", Type: "A", Values: []string{"10.0.0.99"}}}}
	f := Consistency(in)[0]
	var del *Write
	for _, a := range f.Actions {
		if a.Kind == "fix" {
			del = a.Write
		}
	}
	if del == nil || del.Method != "DELETE" || del.ID != "r1" || del.Version != 7 {
		t.Fatalf("fix: %+v", f.Actions)
	}
	in.Exceptions = []Exception{{Check: DNSUnknownAddress, Subject: f.Subject, Reason: "a test address"}}
	if g := Consistency(in)[0]; g.Intended == nil || g.Intended.Reason != "a test address" {
		t.Fatalf("intended: %+v", g)
	}
}
