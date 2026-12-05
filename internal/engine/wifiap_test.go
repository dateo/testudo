package engine

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/collectors"
	"github.com/dateo/testudo/internal/health"
)

// Only radios in access-point mode become the node's access points; the
// applied network names a radio iw cannot.
func TestLocalAPs(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	snaps := []collectors.WiFiSnapshot{
		{Iface: "wlan1", HWAddr: "02:00:00:00:00:aa"}, // a client card
		{Iface: "wlp7s0", HWAddr: "02:00:00:00:00:01", AP: true, Band: "2.4GHz", Channel: 6, ChannelWMHz: 20, TXPower: 19.6,
			SurveyOK: true, ChannelBusyPct: 41.4, Stations: []collectors.WiFiStation{{MAC: "x"}, {MAC: "y"}}},
	}
	snap, ok := localAPs("fw", snaps, map[string][]string{"wlp7s0": {"home"}}, func(string) string { return "192.168.50.1" }, now)
	if !ok || snap.Controller != LocalController || len(snap.APs) != 1 {
		t.Fatalf("snapshot: %+v %v", snap, ok)
	}
	ap := snap.APs[0]
	if ap.Name != "fw wlp7s0" || ap.MAC != "02:00:00:00:00:01" || ap.IP != "192.168.50.1" || !ap.Online || ap.Clients != 2 {
		t.Fatalf("ap: %+v", ap)
	}
	if r := ap.Radios[0]; r.Channel != 6 || r.TxPowerDBm != 20 || r.Utilisation != 41 || r.Clients != 2 {
		t.Fatalf("radio: %+v", r)
	}
	if len(ap.WLANs) != 1 || ap.WLANs[0].SSID != "home" {
		t.Fatalf("wlans: %+v", ap.WLANs)
	}
	if _, ok := localAPs("fw", snaps[:1], nil, nil, now); ok {
		t.Fatal("a client card made an access point")
	}
}

func TestWiFiHealth(t *testing.T) {
	if _, _, known := wifiHealth(nil, nil); known {
		t.Fatal("no radio, an entry")
	}
	if st, _, _ := wifiHealth([]string{"w"}, nil); st != health.StateUnprivileged {
		t.Fatalf("no runner: %v", st)
	}
	ok := func(string) (string, bool, error) { return "running", true, nil }
	if st, msg, _ := wifiHealth([]string{"w"}, ok); st != health.StateOK || msg != "" {
		t.Fatalf("ok: %v %q", st, msg)
	}
	mixed := func(d string) (string, bool, error) {
		switch d {
		case "a":
			return "failed", false, nil
		case "b":
			return "running", false, nil
		}
		return "", false, errors.New("boom")
	}
	st, msg, _ := wifiHealth([]string{"a", "b", "c"}, mixed)
	if st != health.StateDegraded || !strings.Contains(msg, "hostapd on a is failed") ||
		!strings.Contains(msg, "b does not send") || !strings.Contains(msg, "c: boom") {
		t.Fatalf("degraded: %v %q", st, msg)
	}
}
