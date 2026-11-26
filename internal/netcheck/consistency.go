package netcheck

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"
	"time"
)

// The consistency checks (ADR I5 of docs/integration/adr-journeys.md):
// where the model disagrees with itself or with what the network shows.
// Like the device checks they are pure: the engine gathers the facts.
const (
	DNSUnknownAddress = "dns-unknown-address" // a record answers an address no host or device has
	LeaseHostMismatch = "lease-host-mismatch" // a lease for a host's MAC at an address the host does not have
	HostWithoutDevice = "host-without-device" // no device seen at a host's addresses or MAC for 30 days
	HostsShareAddress = "hosts-share-address" // two hosts claim one address
	CopyOfHost        = "copy-of-host"        // a record or reservation copies a host's values instead of referring to it
	NACMACMismatch    = "nac-mac-mismatch"    // a host's NAC endpoint has another MAC
	InterfaceByName   = "interface-by-name"   // an interface reference still holds a device name
)

// HostFact is a host of the model.
type HostFact struct {
	ID, Name  string
	Version   int64
	Addresses []string // single addresses only
	MAC       string
	Created   time.Time
	// Object is the host as JSON, for fixes that change it.
	Object []byte
}

// RecordFact is a DNS record: its values as they answer.
type RecordFact struct {
	ID, Name, FQDN, Type string
	Version              int64
	Values               []string
	TargetHost           string
	Object               []byte
}

// ReservationFact is a DHCP reservation, its host's values filled in.
type ReservationFact struct {
	ScopeID, ScopeName string
	ScopeVersion       int64
	Index              int
	Address, MAC, Host string
	// LinkObject is the scope as JSON with this reservation for its host
	// (for the copy fix); empty when no host matches.
	LinkObject []byte
}

// EndpointFact is a NAC endpoint linked to a host.
type EndpointFact struct {
	ID, Name, MAC, Host string
	Version             int64
	FixObject           []byte // the endpoint with the host's MAC
}

// LeaseFact is an active lease.
type LeaseFact struct{ Address, MAC string }

// DeviceFact is what the inventory saw of a device.
type DeviceFact struct {
	Addresses []string
	MAC       string
	LastSeen  time.Time
}

// RefFact is an object whose interface reference holds a device name.
type RefFact struct{ Kind, Plural, ID, Name string }

// ModelInput is what the consistency checks read.
type ModelInput struct {
	Hosts        []HostFact
	Records      []RecordFact
	Reservations []ReservationFact
	Endpoints    []EndpointFact
	Leases       []LeaseFact
	Devices      []DeviceFact
	ByName       []RefFact
	// LinkRecord makes the fix of a record that copies a host's address:
	// the record as JSON referring to the host instead.
	LinkRecord func(recordID, hostID string) []byte
	Exceptions []Exception
	Now        time.Time
	// Unseen is how long a host may go without device evidence (30 days).
	Unseen time.Duration
}

func hostHref(id string) string { return "#/hosts?open=" + id }

// Consistency runs the consistency checks, worst first.
func Consistency(in ModelInput) []Finding {
	if in.Unseen == 0 {
		in.Unseen = 30 * 24 * time.Hour
	}
	var out []Finding
	byAddr := map[string][]HostFact{}
	byMAC := map[string]HostFact{}
	for _, h := range in.Hosts {
		for _, a := range h.Addresses {
			byAddr[canon(a)] = append(byAddr[canon(a)], h)
		}
		if h.MAC != "" {
			byMAC[strings.ToLower(h.MAC)] = h
		}
	}
	seenAddr, seenMAC := map[string]time.Time{}, map[string]time.Time{}
	for _, d := range in.Devices {
		for _, a := range d.Addresses {
			if d.LastSeen.After(seenAddr[canon(a)]) {
				seenAddr[canon(a)] = d.LastSeen
			}
		}
		if m := strings.ToLower(d.MAC); m != "" && d.LastSeen.After(seenMAC[m]) {
			seenMAC[m] = d.LastSeen
		}
	}

	for _, r := range in.Records {
		if r.Type != "A" && r.Type != "AAAA" {
			continue
		}
		for _, v := range r.Values {
			hs := byAddr[canon(v)]
			_, seen := seenAddr[canon(v)]
			switch {
			case r.TargetHost == "" && len(hs) == 1:
				f := Finding{Check: CopyOfHost, Severity: Info, Subject: "record:" + r.ID, Title: fmt.Sprintf("%s copies host %s's address", r.FQDN, hs[0].Name),
					Testudo: fmt.Sprintf("%s record %q answers %s", r.Type, r.Name, v), Other: "host " + hs[0].Name + " has " + v,
					Consequence: "When the host moves, the record keeps answering the old address."}
				if in.LinkRecord != nil {
					if obj := in.LinkRecord(r.ID, hs[0].ID); obj != nil {
						f.Actions = append(f.Actions, Action{Label: "Link the record to " + hs[0].Name, Kind: "fix",
							Write: &Write{Plural: "dns-records", Method: "PUT", ID: r.ID, Version: r.Version, Object: obj}})
					}
				}
				out = append(out, f)
			case len(hs) == 0 && !seen:
				out = append(out, Finding{Check: DNSUnknownAddress, Severity: Warn, Subject: "record:" + r.ID + ":" + v,
					Title: fmt.Sprintf("%s answers %s, which no host or device has", r.FQDN, v), Testudo: fmt.Sprintf("%s record %q", r.Type, r.Name),
					Consequence: "Clients that look the name up reach nothing, or something else that takes the address later.",
					Actions: []Action{{Label: "Open the record", Kind: "testudo", Href: "#/dns-records?open=" + r.ID},
						{Label: "Delete the record", Kind: "fix", Write: &Write{Plural: "dns-records", Method: "DELETE", ID: r.ID, Version: r.Version}}}})
			}
		}
	}

	for _, x := range in.Reservations {
		h, ok := byMAC[strings.ToLower(x.MAC)]
		if x.Host == "" && ok && x.LinkObject != nil {
			out = append(out, Finding{Check: CopyOfHost, Severity: Info, Subject: fmt.Sprintf("reservation:%s:%d", x.ScopeID, x.Index),
				Title:   fmt.Sprintf("The reservation of %s in %s copies host %s", x.Address, x.ScopeName, h.Name),
				Testudo: "reservation " + x.Address + " for " + strings.ToUpper(x.MAC), Consequence: "When the host moves or changes its MAC, the reservation keeps the old values.",
				Actions: []Action{{Label: "Link the reservation to " + h.Name, Kind: "fix",
					Write: &Write{Plural: "dhcp-scopes", Method: "PUT", ID: x.ScopeID, Version: x.ScopeVersion, Object: x.LinkObject}}}})
		}
	}

	for _, l := range in.Leases {
		h, ok := byMAC[strings.ToLower(l.MAC)]
		if !ok || len(h.Addresses) == 0 || contains(h.Addresses, l.Address) {
			continue
		}
		out = append(out, Finding{Check: LeaseHostMismatch, Severity: Warn, Subject: "lease:" + strings.ToLower(l.MAC),
			Title:   fmt.Sprintf("Host %s's MAC has the lease %s, not its address", h.Name, l.Address),
			Testudo: "host " + h.Name + ": " + strings.Join(h.Addresses, ", "), Other: "DHCP lease: " + l.Address + " for " + strings.ToUpper(l.MAC),
			Consequence: "Rules about the host match an address the machine no longer has.",
			Actions:     []Action{{Label: "Open the host", Kind: "testudo", Href: hostHref(h.ID)}}})
	}

	addrs := make([]string, 0, len(byAddr))
	for a := range byAddr {
		addrs = append(addrs, a)
	}
	sort.Strings(addrs)
	for _, a := range addrs {
		hs := byAddr[a]
		if len(hs) < 2 {
			continue
		}
		names := make([]string, len(hs))
		var acts []Action
		for i, h := range hs {
			names[i] = h.Name
			acts = append(acts, Action{Label: "Open " + h.Name, Kind: "testudo", Href: hostHref(h.ID)})
		}
		out = append(out, Finding{Check: HostsShareAddress, Severity: Warn, Subject: "address:" + a,
			Title: fmt.Sprintf("%s is the address of %s", a, strings.Join(names, " and ")), Testudo: strings.Join(names, ", "),
			Consequence: "Rules and records about either host match the other machine too.", Actions: acts})
	}

	for _, h := range in.Hosts {
		if len(h.Addresses) == 0 && h.MAC == "" || in.Now.Sub(h.Created) < in.Unseen {
			continue
		}
		last := seenMAC[strings.ToLower(h.MAC)]
		for _, a := range h.Addresses {
			if t := seenAddr[canon(a)]; t.After(last) {
				last = t
			}
		}
		if in.Now.Sub(last) < in.Unseen {
			continue
		}
		when := "never"
		if !last.IsZero() {
			when = "last " + last.UTC().Format("2006-01-02")
		}
		out = append(out, Finding{Check: HostWithoutDevice, Severity: Info, Subject: "host:" + h.ID,
			Title: fmt.Sprintf("No device was seen as host %s for %d days", h.Name, int(in.Unseen.Hours()/24)), Testudo: "host " + h.Name,
			Other: "discovery: " + when, Consequence: "The host may be retired; rules about it still match its addresses.",
			Actions: []Action{{Label: "Open the host", Kind: "testudo", Href: hostHref(h.ID)}}})
	}

	for _, e := range in.Endpoints {
		h, ok := hostByID(in.Hosts, e.Host)
		if !ok || h.MAC == "" || strings.EqualFold(h.MAC, e.MAC) {
			continue
		}
		f := Finding{Check: NACMACMismatch, Severity: Warn, Subject: "endpoint:" + e.ID,
			Title:   fmt.Sprintf("Endpoint %s authorises %s; its host %s has %s", e.Name, strings.ToUpper(e.MAC), h.Name, strings.ToUpper(h.MAC)),
			Testudo: "NAC endpoint " + e.Name, Other: "host " + h.Name, Consequence: "The machine with the host's MAC is not the endpoint NAC knows."}
		if e.FixObject != nil {
			f.Actions = append(f.Actions, Action{Label: "Give the endpoint the host's MAC", Kind: "fix",
				Write: &Write{Plural: "nac-endpoints", Method: "PUT", ID: e.ID, Version: e.Version, Object: e.FixObject}})
		}
		out = append(out, f)
	}

	for _, r := range in.ByName {
		out = append(out, Finding{Check: InterfaceByName, Severity: Info, Subject: r.Kind + ":" + r.ID,
			Title: fmt.Sprintf("%s %s names an interface by its device name", r.Kind, r.Name), Testudo: r.Kind + " " + r.Name,
			Consequence: "Renaming the interface's device leaves the reference behind.",
			Actions:     []Action{{Label: "Open it", Kind: "testudo", Href: "#/" + r.Plural + "?open=" + r.ID}}})
	}
	return finish(out, in.Exceptions, in.Now)
}

func canon(a string) string {
	if ip, err := netip.ParseAddr(a); err == nil {
		return ip.Unmap().String()
	}
	return a
}

func contains(as []string, a string) bool {
	for _, x := range as {
		if canon(x) == canon(a) {
			return true
		}
	}
	return false
}

func hostByID(hs []HostFact, id string) (HostFact, bool) {
	for _, h := range hs {
		if h.ID == id {
			return h, true
		}
	}
	return HostFact{}, false
}
