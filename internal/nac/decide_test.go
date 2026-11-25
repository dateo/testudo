package nac

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

func ref[T interface{ Kind() model.Kind }](id string) model.Ref[T] { return model.Ref[T]{ID: id} }

func m(id, name string) model.Meta { return model.Meta{ID: id, Name: name, Scope: model.ScopeGlobal} }

// drafts is the plan of the NAC-Policies draft, in short.
func drafts() *Plan {
	p := &Plan{Site: "fra", Node: "n1",
		Settings: &model.NACSettings{Meta: m("set", "fra"), Enabled: true, EAPTLS: true, MAB: true},
		Clients: []*model.RADIUSClient{
			{Meta: m("sw1", "sw-core-01"), Enabled: true, Addresses: []string{"10.0.0.2"}, Vendor: "voss"},
			{Meta: m("sw2", "sw-floor2"), Enabled: true, Addresses: []string{"10.0.0.3"}, Vendor: "exos"},
			{Meta: m("lab", "sw-lab-01"), Enabled: true, Addresses: []string{"10.0.0.9"}, Vendor: "generic"},
		},
		Roles: map[string]*model.NACRole{
			"corp": {Meta: m("corp", "Corporate"), Zone: ref[model.Zone]("z-clients"), Session: "8h"},
			"prn":  {Meta: m("prn", "Printers"), Zone: ref[model.Zone]("z-printers"), Filter: "printing-only"},
			"reg":  {Meta: m("reg", "Registration"), Zone: ref[model.Zone]("z-reg"), Builtin: "registration"},
			"qua":  {Meta: m("qua", "Quarantine"), Zone: ref[model.Zone]("z-qua"), Builtin: "quarantine"},
		},
		ZoneVLANs: map[string][]ZoneVLAN{
			"z-clients": {{VID: 20}}, "z-printers": {{VID: 30}}, "z-reg": {{VID: 900}}, "z-qua": {{VID: 999}},
		},
		Endpoints: map[string]*model.NACEndpoint{
			"b8:27:eb:44:10:c2": {Meta: m("ep1", "pi"), MAC: "b8:27:eb:44:10:c2", Quarantined: true},
			"00:17:c8:00:00:19": {Meta: m("ep2", "print-01"), MAC: "00:17:c8:00:00:19", Host: ref[model.Host]("h-print")},
		},
		CAs:        map[string]*model.CertificateAuthority{"ca": {Meta: m("ca", "Testudo CA"), Source: "testudo", Authority: "nac"}},
		UserNames:  map[string]string{},
		GroupNames: map[string]string{"g-staff": "All staff"},
		Scopes: []*model.NACScope{
			{Meta: m("s-b3", "Building B, floor 3"), Applies: "ports", Mode: "monitor", Client: ref[model.RADIUSClient]("sw2"), Ports: "1:1-1:48", Default: ref[model.NACRole]("corp")},
			{Meta: m("s-lab", "Lab"), Applies: "switch", Mode: "off", Client: ref[model.RADIUSClient]("lab")},
			{Meta: m("s-site", "Frankfurt"), Applies: "site", Mode: "enforce", Site: ref[model.Site]("fra")},
		},
		Policies: []*model.NACPolicy{
			{Meta: m("p1", "Quarantined endpoints"), Enabled: true, Sequence: 1, When: model.NACCondition{State: "quarantined"}, Result: "quarantine"},
			{Meta: m("p2", "Company laptops with certificate"), Enabled: true, Sequence: 2,
				When:   model.NACCondition{Methods: []string{"eap-tls"}, Issuers: []model.Ref[model.CertificateAuthority]{ref[model.CertificateAuthority]("ca")}, Groups: []model.Ref[model.Group]{ref[model.Group]("g-staff")}},
				Result: "role", Role: ref[model.NACRole]("corp")},
			{Meta: m("p4", "Printers by MAC"), Enabled: true, Sequence: 4,
				When: model.NACCondition{Methods: []string{"mab"}, Hosts: []model.ObjRef{{ID: "h-print"}}}, Result: "role", Role: ref[model.NACRole]("prn")},
			{Meta: m("p9", "Everything else"), Enabled: true, Sequence: 9, Result: "registration"},
		},
	}
	return p
}

func env() Env {
	return Env{
		Groups: func(user string) ([]string, bool) {
			if user == "j.schmidt" {
				return []string{"All staff"}, false
			}
			if user == "stale" {
				return nil, true
			}
			return nil, false
		},
		Issuer: func(ca *model.CertificateAuthority, dn string) bool { return strings.Contains(dn, "CN=Testudo CA") },
	}
}

func replyStr(d Decision) string {
	var s []string
	for _, a := range d.Attrs {
		s = append(s, a.Name+"="+a.Value)
	}
	return strings.Join(s, ";")
}

func TestDecideAsInTheDrafts(t *testing.T) {
	p := drafts()
	core := netip.MustParseAddr("10.0.0.2")
	floor2 := netip.MustParseAddr("10.0.0.3")

	// Company laptop with a certificate: policy 2, Corporate, VLAN 20.
	d := p.Decide(Request{Client: "sw-core-01", NASAddr: core, EAPType: "TLS", MAC: "3c:7c:3f:12:aa:91", Port: "1/13",
		Cert: Cert{CN: "LT-0391", UPN: "j.schmidt@corp.example", Issuer: "/CN=Testudo CA"}}, env())
	if !d.Accept || d.Role != "Corporate" || d.VLAN != 20 || d.Policy != "Company laptops with certificate" || d.Mode != "enforce" {
		t.Fatalf("laptop: %+v", d)
	}
	if len(d.Evaluated) != 2 || d.Evaluated[0].Matched || !d.Evaluated[1].Matched {
		t.Errorf("why this role: %+v", d.Evaluated)
	}
	if !strings.Contains(replyStr(d), "Tunnel-Private-Group-Id=20") || !strings.Contains(replyStr(d), "Session-Timeout=28800") {
		t.Errorf("reply: %s", replyStr(d))
	}

	// Quarantined device: policy 1 wins whatever else matches.
	d = p.Decide(Request{Client: "sw-core-01", NASAddr: core, MAC: "b8:27:eb:44:10:c2", Port: "1/9"}, env())
	if !d.Accept || d.Result != "quarantine" || d.VLAN != 999 {
		t.Errorf("quarantine: %+v", d)
	}

	// A known printer by MAC on the EXOS switch: its role, the EXOS attribute.
	d = p.Decide(Request{Client: "sw-floor2", NASAddr: floor2, MAC: "00:17:c8:00:00:19", Port: "2:19"}, env())
	if d.Role != "Printers" || !strings.Contains(replyStr(d), "Extreme-Netlogin-Vlan-Tag=30") || !strings.Contains(replyStr(d), "Filter-Id=printing-only") {
		t.Errorf("printer: %+v %s", d, replyStr(d))
	}

	// An unknown device: registration.
	d = p.Decide(Request{Client: "sw-core-01", NASAddr: core, MAC: "aa:bb:cc:00:00:01", Port: "1/20"}, env())
	if d.Result != "registration" || d.VLAN != 900 {
		t.Errorf("unknown: %+v", d)
	}

	// The same unknown device on a Monitor port: allowed with the scope's
	// default role, and what Enforce would have done is recorded.
	d = p.Decide(Request{Client: "sw-floor2", NASAddr: floor2, MAC: "aa:bb:cc:00:00:01", Port: "1:7"}, env())
	if !d.Accept || d.Mode != "monitor" || d.WouldHave != "registration" || d.Role != "Corporate" {
		t.Errorf("monitor: %+v", d)
	}

	// The lab switch is Off: allowed, no attributes, no policy run.
	d = p.Decide(Request{Client: "sw-lab-01", NASAddr: netip.MustParseAddr("10.0.0.9"), MAC: "aa:bb:cc:00:00:01"}, env())
	if !d.Accept || d.Result != "off" || len(d.Attrs) != 0 || len(d.Evaluated) != 0 {
		t.Errorf("off: %+v", d)
	}

	// PEAP is not enabled.
	d = p.Decide(Request{Client: "sw-core-01", NASAddr: core, EAPType: "PEAP", Inner: "a.meyer"}, env())
	if d.Accept || !strings.Contains(d.Reason, "peap is not enabled") {
		t.Errorf("peap: %+v", d)
	}

	// The directory is too stale to decide a group condition: refused.
	d = p.Decide(Request{Client: "sw-core-01", NASAddr: core, EAPType: "TLS", MAC: "3c:7c:3f:12:aa:92",
		Cert: Cert{UPN: "stale@corp.example", Issuer: "/CN=Testudo CA"}}, env())
	if d.Accept || !strings.Contains(d.Reason, "directory") {
		t.Errorf("stale: %+v", d)
	}

	// A stale answer only decides where the group condition does: a request
	// the policy would not take anyway goes on to the next one.
	d = p.Decide(Request{Client: "sw-core-01", NASAddr: core, EAPType: "TLS", MAC: "3c:7c:3f:12:aa:93",
		Cert: Cert{UPN: "stale@corp.example", Issuer: "/CN=Other CA"}}, env())
	if d.Result != "registration" || strings.Contains(d.Reason, "directory") {
		t.Errorf("stale, other conditions unmet: %+v", d)
	}

	// An unknown client is refused.
	d = p.Decide(Request{NASAddr: netip.MustParseAddr("192.0.2.1"), MAC: "aa:bb:cc:00:00:01"}, env())
	if d.Accept {
		t.Errorf("unknown client accepted: %+v", d)
	}
}

// TestZoneWithTwoVLANs: R3a. Without a choice the request is refused with
// the reason; with a choice for the client it gets that VLAN.
func TestZoneWithTwoVLANs(t *testing.T) {
	p := drafts()
	p.ZoneVLANs["z-clients"] = []ZoneVLAN{{VID: 20}, {VID: 21}}
	req := Request{Client: "sw-core-01", NASAddr: netip.MustParseAddr("10.0.0.2"), EAPType: "TLS", MAC: "3c:7c:3f:12:aa:91",
		Cert: Cert{UPN: "j.schmidt@corp.example", Issuer: "/CN=Testudo CA"}}
	d := p.Decide(req, env())
	if d.Accept || !strings.Contains(d.Reason, "VLANs 20 and 21") {
		t.Fatalf("ambiguous: %+v", d)
	}
	// The switch carries only 21: that one.
	e := env()
	e.Switch = func(string) (SwitchData, bool) { return SwitchData{Carried: []int{21, 900}}, true }
	if d = p.Decide(req, e); d.VLAN != 21 {
		t.Errorf("carried: %+v", d)
	}
	p.Roles["corp"].VLANs = []model.NACVLANChoice{{Client: ref[model.RADIUSClient]("sw1"), VID: 20}}
	if d = p.Decide(req, env()); !d.Accept || d.VLAN != 20 {
		t.Errorf("chosen: %+v", d)
	}
}

func TestInSchedule(t *testing.T) {
	mon9 := time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local) // a Monday
	sat9 := time.Date(2026, 11, 28, 9, 0, 0, 0, time.Local)
	for _, c := range []struct {
		s    string
		t    time.Time
		want bool
	}{
		{"Mon-Fri 07:00-19:00", mon9, true},
		{"Mon-Fri 07:00-19:00", sat9, false},
		{"Sat,Sun", sat9, true},
		{"22:00-06:00", mon9, false},
		{"Fri-Mon", mon9, true},
	} {
		got, err := InSchedule(c.s, c.t)
		if err != nil || got != c.want {
			t.Errorf("%s at %s: %v %v", c.s, c.t.Weekday(), got, err)
		}
	}
	if _, err := InSchedule("Mo-Fr", mon9); err == nil {
		t.Error("a bad day name was accepted")
	}
}
