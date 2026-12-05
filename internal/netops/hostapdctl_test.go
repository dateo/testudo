package netops

import (
	"slices"
	"strings"
	"testing"
)

func TestHostapdNeighborsCheck(t *testing.T) {
	nr := NeighborReport("02:00:00:00:00:02", "2.4ghz", 6, 20, "n", true)
	ok := HostapdNeighbors{Device: "wlp7s0_1", Neighbors: []HostapdNeighbor{{BSSID: "02:00:00:00:00:02", SSID: "636f7270", NR: nr}}}
	if err := ok.Check(); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]HostapdNeighbors{
		"device":    {Device: "../etc"},
		"bssid":     {Device: "wlan0", Neighbors: []HostapdNeighbor{{BSSID: "nope", SSID: "61", NR: nr}}},
		"injection": {Device: "wlan0", Neighbors: []HostapdNeighbor{{BSSID: "02:00:00:00:00:02", SSID: "61 nr=00", NR: nr}}},
		"upper hex": {Device: "wlan0", Neighbors: []HostapdNeighbor{{BSSID: "02:00:00:00:00:02", SSID: "6A", NR: nr}}},
		"short nr":  {Device: "wlan0", Neighbors: []HostapdNeighbor{{BSSID: "02:00:00:00:00:02", SSID: "61", NR: "0011"}}},
	} {
		if bad.Check() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestNeighborReport: the element hostapd would build for its own BSS.
func TestNeighborReport(t *testing.T) {
	// 2.4 GHz channel 6, HT, fast roaming: info 0x0d2f (reachable 3,
	// security, key scope, QoS, delayed BA, mobility domain, HT), class 81,
	// channel 6, PHY HT (7).
	if got, want := NeighborReport("02:11:22:33:44:55", "2.4ghz", 6, 20, "n", true), "021122334455"+"2f0d0000"+"51"+"06"+"07"; got != want {
		t.Errorf("2.4 GHz: %s, want %s", got, want)
	}
	// 5 GHz channel 36 at 80 MHz with 802.11ax, no FT: VHT and HE bits,
	// class 128, PHY HE (14).
	if got, want := NeighborReport("02:11:22:33:44:55", "5ghz", 36, 80, "ax", false), "021122334455"+"2f590000"+"80"+"24"+"0e"; got != want {
		t.Errorf("5 GHz: %s, want %s", got, want)
	}
	for _, c := range []struct {
		five      bool
		ch, width int
		want      byte
	}{{false, 1, 40, 83}, {false, 11, 40, 84}, {false, 14, 20, 82}, {true, 40, 40, 117}, {true, 44, 40, 116}, {true, 149, 20, 125}, {true, 153, 40, 127}, {true, 200, 20, 0}} {
		if got := operatingClass(c.five, c.ch, c.width); got != c.want {
			t.Errorf("class of %d/%d: %d, want %d", c.ch, c.width, got, c.want)
		}
	}
}

// TestSyncHostapdNeighbors: foreign entries not wanted go, wanted ones are
// set unless they are already there as they are, the BSS's own stay.
func TestSyncHostapdNeighbors(t *testing.T) {
	var sent []string
	hapdQuery = func(dev, cmd string) (string, error) {
		switch cmd {
		case "STATUS":
			return "state=ENABLED\nbssid[0]=02:00:00:00:00:01\nbssid[1]=02:00:00:00:00:09\n", nil
		case "SHOW_NEIGHBOR":
			return "02:00:00:00:00:01 ssid=61 nr=0200000000010f00000051060700\n" +
				"02:00:00:00:00:03 ssid=61 nr=0200000000030f00000051010700\n" +
				"02:00:00:00:00:04 ssid=61 nr=0200000000040f00000051010700\n", nil
		}
		sent = append(sent, cmd)
		return "OK\n", nil
	}
	defer func() { hapdQuery = hostapdCommand }()
	err := syncHostapdNeighbors(HostapdNeighbors{Device: "wlan0", Neighbors: []HostapdNeighbor{
		{BSSID: "02:00:00:00:00:04", SSID: "61", NR: "0200000000040f00000051010700"}, // there already
		{BSSID: "02:00:00:00:00:05", SSID: "61", NR: "0200000000050f000000510b0700"}, // new
		{BSSID: "02:00:00:00:00:09", SSID: "61", NR: "0200000000090f000000510b0700"}, // our own: skipped
	}})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(sent)
	want := []string{"REMOVE_NEIGHBOR 02:00:00:00:00:03 ssid=61", "SET_NEIGHBOR 02:00:00:00:00:05 ssid=61 nr=0200000000050f000000510b0700"}
	if !slices.Equal(sent, want) {
		t.Errorf("sent:\n%s\nwant:\n%s", strings.Join(sent, "\n"), strings.Join(want, "\n"))
	}
}
