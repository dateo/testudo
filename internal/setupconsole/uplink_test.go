package setupconsole

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeProc makes /proc/net/route with a default route through gw on
// port1 (little-endian hex, as on the appliance) and /proc/net/arp with
// the router's MAC.
func fakeProc(t *testing.T, gwHex, gw, mac string) string {
	t.Helper()
	d := t.TempDir()
	route := "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n" +
		"port1\t00000000\t" + gwHex + "\t0003\t0\t0\t100\t00000000\t0\t0\t0\n" +
		"port1\t00B2A8C0\t00000000\t0001\t0\t0\t100\t00FFFFFF\t0\t0\t0\n"
	arp := "IP address       HW type     Flags       HW address            Mask     Device\n" +
		gw + "    0x1         0x2         " + mac + "     *        port1\n"
	os.WriteFile(filepath.Join(d, "route"), []byte(route), 0o644)
	os.WriteFile(filepath.Join(d, "arp"), []byte(arp), 0o644)
	return d
}

// Behind a FRITZ!Box: the uplink, its router by name, no clash.
func TestUplinkBehindFritzBox(t *testing.T) {
	src := source(t, factoryAPI())
	src.Addrs = func(d string) []string {
		return map[string][]string{"port1": {"192.168.178.20/24"}, "port2": {"192.168.1.1/24"}}[d]
	}
	src.ProcNet = fakeProc(t, "01B2A8C0", "192.168.178.1", "3c:a6:2f:12:34:56")
	snap := src.Gather()
	if len(snap.Uplinks) != 1 {
		t.Fatalf("uplinks %+v", snap.Uplinks)
	}
	u := snap.Uplinks[0]
	if u.Device != "port1" || u.Addr != "192.168.178.20/24" || u.Gateway != "192.168.178.1" || u.Router != "FRITZ!Box" || u.Clash != "" {
		t.Fatalf("uplink %+v", u)
	}
	view := run(t, New(Deps{Version: "1"}), snapMsg(snap)).View()
	if !strings.Contains(view, "192.168.178.20/24 from 192.168.178.1 (FRITZ!Box)") {
		t.Fatalf("view without the uplink:\n%s", view)
	}
}

// Behind a router on the LAN's own network: the clash, with a free
// network for the LAN, on the screen.
func TestUplinkClash(t *testing.T) {
	src := source(t, factoryAPI())
	src.Addrs = func(d string) []string {
		return map[string][]string{"port1": {"192.168.1.23/24"}, "port2": {"192.168.1.1/24"}}[d]
	}
	src.ProcNet = fakeProc(t, "0101A8C0", "192.168.1.1", "02:00:00:00:00:01")
	snap := src.Gather()
	u := snap.Uplinks[0]
	if !strings.Contains(u.Clash, "same network as port2") || u.Suggest != "port2 192.168.10.1/24" {
		t.Fatalf("uplink %+v", u)
	}
	view := run(t, New(Deps{Version: "1"}), snapMsg(snap)).View()
	if !strings.Contains(view, "give port2 another network, such as 192.168.10.1/24") {
		t.Fatalf("view without the clash:\n%s", view)
	}
}
