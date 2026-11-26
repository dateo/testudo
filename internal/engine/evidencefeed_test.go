package engine

import (
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/nac"
	"github.com/noahzmr/testudo/internal/svcstage"
)

func TestLeasesAsEvidence(t *testing.T) {
	now := time.Now()
	got := leasesAsEvidence([]svcstage.Lease{
		{Address: "192.168.1.50", HWAddress: "3c:52:82:11:22:33", ClientID: "013c5282112233", Hostname: "laptop-7", Expires: now.Add(time.Hour)},
		{Address: "192.168.1.51", HWAddress: "3c:52:82:11:22:34", Expires: now.Add(-time.Hour)},                               // expired
		{Address: "2001:db8::50", HWAddress: "3c:52:82:11:22:33", DUID: "00:01:00:01", V6: true, Expires: now.Add(time.Hour)}, // v6: the DUID
	}, now)
	if len(got) != 2 || got[0].MAC != "3C:52:82:11:22:33" || got[0].ClientID != "013c5282112233" || got[0].Hostname != "laptop-7" ||
		got[0].Source != "dhcp" || !got[0].NotLive || got[1].ClientID != "00:01:00:01" {
		t.Fatalf("%+v", got)
	}
}

func TestNACAsEvidence(t *testing.T) {
	got := nacAsEvidence([]nacSession{
		{Request: nac.Request{MAC: "3c:52:82:11:22:33", User: "anonymous", Inner: "alice", EAPType: "PEAP", Client: "sw1", Port: "Gi1/0/7"},
			Decision: nac.Decision{Role: "staff"}, Addr: "192.168.1.50"},
		{Request: nac.Request{MAC: "00:1b:21:00:00:01", User: "001b21000001", Client: "sw1", Port: "Gi1/0/9"}, Decision: nac.Decision{Role: "printers"}},
	})
	if len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	a, b := got[0], got[1]
	if a.NACIdentity != "alice" || a.User != "alice" || a.NACRole != "staff" || a.Switch != "sw1" || a.SwitchPort != "Gi1/0/7" || a.IP != "192.168.1.50" {
		t.Errorf("802.1X: %+v", a)
	}
	// MAB names no person: the MAC's user name is not a user.
	if b.User != "" || b.NACIdentity != "" || b.NACRole != "printers" {
		t.Errorf("MAB: %+v", b)
	}
}

// Evidence that is no sign of life does not keep a device looking alive.
func TestNotLiveKeepsLastSeen(t *testing.T) {
	in := discovery.NewInventory()
	in.Observe(discovery.Device{IP: "192.168.1.50", MAC: "3C:52:82:11:22:33", Source: "arp"})
	seen := in.Snapshot()[0].LastSeen
	time.Sleep(2 * time.Millisecond)
	in.Observe(leasesAsEvidence([]svcstage.Lease{{Address: "192.168.1.50", HWAddress: "3c:52:82:11:22:33", Hostname: "laptop-7", Expires: time.Now().Add(time.Hour)}}, time.Now())[0])
	d := in.Snapshot()[0]
	if !d.LastSeen.Equal(seen) || d.Hostname != "laptop-7" {
		t.Fatalf("%v → %v, %q", seen, d.LastSeen, d.Hostname)
	}
}
