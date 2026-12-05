package collectors

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/mdlayher/wifi"
)

func mac(s string) net.HardwareAddr { m, _ := net.ParseMAC(s); return m }

// Every station of an access point is a client, sorted, in its units.
func TestAPStations(t *testing.T) {
	got := apStations([]*wifi.StationInfo{
		{HardwareAddr: mac("02:00:00:00:00:02"), Signal: -71, TransmitBitrate: 65_000_000, ReceiveBitrate: 1_000_000, TransmitRetries: 4, Connected: 90 * time.Second},
		nil,
		{HardwareAddr: mac("02:00:00:00:00:01"), Signal: -40, TransmitFailed: 2},
	})
	if len(got) != 2 || got[0].MAC != "02:00:00:00:00:01" || got[1].MAC != "02:00:00:00:00:02" {
		t.Fatalf("stations: %+v", got)
	}
	if s := got[1]; s.Signal != -71 || s.TXBitrateM != 65 || s.RXBitrateM != 1 || s.Retries != 4 || s.Connected != 90*time.Second {
		t.Fatalf("station: %+v", s)
	}
	if got[0].TxFailed != 2 {
		t.Fatalf("failed: %+v", got[0])
	}
}

// The survey record of the channel in use, and the busy share between two.
func TestSurveyBusy(t *testing.T) {
	sv := []*wifi.SurveyInfo{
		{Frequency: 2412, Noise: -90, ChannelTime: time.Second},
		{Frequency: 2437, Noise: -95, ChannelTime: 10 * time.Second, ChannelTimeBusy: 2 * time.Second},
	}
	// The kernel's in-use mark wins, also when the interface names no
	// frequency (ath9k in access-point mode).
	inuse := []*wifi.SurveyInfo{sv[0], {Frequency: 2437, Noise: -75, InUse: true, ChannelTime: 9 * time.Second}}
	if got, noise, ok := inUse(inuse, 0); !ok || noise != -75 || got.Active != 9*time.Second {
		t.Fatalf("in-use mark: %+v %v %v", got, noise, ok)
	}
	if _, _, ok := inUse(sv, 0); ok {
		t.Fatal("no mark and no frequency, still a record")
	}
	t1, noise, ok := inUse(sv, 2437)
	if !ok || noise != -95 || t1.Active != 10*time.Second || t1.Busy != 2*time.Second {
		t.Fatalf("in use: %+v %v %v", t1, noise, ok)
	}
	if _, _, ok := inUse(sv, 5180); ok {
		t.Fatal("a channel the radio is not on")
	}
	t2 := surveyTotals{Active: 20 * time.Second, Busy: 5 * time.Second}
	if pct, ok := busyPct(t1, t2); !ok || pct != 30 {
		t.Fatalf("busy %v %v, want 30", pct, ok)
	}
	// Counters reset (hostapd restarted) or did not move: no figure.
	if _, ok := busyPct(t2, t1); ok {
		t.Fatal("reset counters gave a figure")
	}
	if _, ok := busyPct(t1, t1); ok {
		t.Fatal("still counters gave a figure")
	}
}

// Anomalies of an access point start once: stopped, busy, a weak client.
func TestAPAnomalies(t *testing.T) {
	up := wifiSnap{ap: true, surveyOK: true, busy: 20, weak: map[string]float64{}}
	if got := apAnomalies("wifi0", up, up, -75, 70); len(got) != 0 {
		t.Fatalf("nothing changed: %+v", got)
	}
	busy := up
	busy.busy = 85
	got := apAnomalies("wifi0", up, busy, -75, 70)
	if len(got) != 1 || got[0].Severity != "WARN" || !strings.Contains(got[0].Message, "channel busy 85%") {
		t.Fatalf("busy: %+v", got)
	}
	if got := apAnomalies("wifi0", busy, busy, -75, 70); len(got) != 0 {
		t.Fatalf("still busy, reported again: %+v", got)
	}
	weak := up
	weak.weak = map[string]float64{"02:00:00:00:00:09": -95, "02:00:00:00:00:08": -80}
	got = apAnomalies("wifi0", up, weak, -75, 70)
	if len(got) != 2 || got[0].Severity != "INFO" || !strings.Contains(got[0].Message, "02:00:00:00:00:08 weak: -80 dBm") ||
		got[1].Severity != "WARN" || !strings.Contains(got[1].Message, "-95 dBm") {
		t.Fatalf("weak: %+v", got)
	}
	if got := apAnomalies("wifi0", weak, weak, -75, 70); len(got) != 0 {
		t.Fatalf("still weak, reported again: %+v", got)
	}
	got = apAnomalies("wifi0", up, wifiSnap{}, -75, 70)
	if len(got) != 1 || got[0].Severity != "WARN" || !strings.Contains(got[0].Message, "stopped sending") {
		t.Fatalf("stopped: %+v", got)
	}
	if w := weakStations([]WiFiStation{{MAC: "a", Signal: -80}, {MAC: "b", Signal: -50}, {MAC: "c"}}, -75); len(w) != 1 || w["a"] != -80 {
		t.Fatalf("weak stations: %v", w)
	}
}

func TestAPScore(t *testing.T) {
	if _, ok := APScore(WiFiSnapshot{AP: true}); ok {
		t.Fatal("nothing to grade, graded")
	}
	if sc, ok := APScore(WiFiSnapshot{AP: true, SurveyOK: true, ChannelBusyPct: 10}); !ok || sc != 100 {
		t.Fatalf("quiet channel: %d %v", sc, ok)
	}
	if sc, _ := APScore(WiFiSnapshot{AP: true, SurveyOK: true, ChannelBusyPct: 90}); sc != 0 {
		t.Fatalf("full channel: %d", sc)
	}
	// Median of -40, -70, -85 is -70: 67; a quiet channel 100; mean 83.5, 84.
	sc, ok := APScore(WiFiSnapshot{AP: true, SurveyOK: true, ChannelBusyPct: 20,
		Stations: []WiFiStation{{Signal: -85}, {Signal: -40}, {Signal: -70}, {}}})
	if !ok || sc != 84 {
		t.Fatalf("blend: %d %v, want 84", sc, ok)
	}
}
