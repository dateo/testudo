package engine

import (
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/collectors"
	"github.com/dateo/testudo/internal/health"
	"github.com/dateo/testudo/internal/tsdb"
	"github.com/dateo/testudo/internal/wifistage"
	"github.com/dateo/testudo/internal/wlc"
)

// The node's own access point (docs/decisions/0037-wifi-access-point.md,
// M4): its radios in access-point mode shown like an access point of a
// wireless controller, so the access-point pages, the clients over the
// day and the checks show it; and the subsystem "wifi" in Health, which
// is degraded while a configured radio does not send.

// LocalController is the controller name the node's own radios appear
// under.
const LocalController = "This node"

// localAPName is the name of the node's access point on a device.
func localAPName(host, dev string) string { return host + " " + dev }

// localAPs builds the node's access points from the Wi-Fi collector's
// snapshots: one per radio in access-point mode. ssids are the networks
// the Wi-Fi stage applied, by device, for a driver iw cannot name.
func localAPs(host string, snaps []collectors.WiFiSnapshot, ssids map[string][]string, addr func(dev string) string, now time.Time) (wlc.Snapshot, bool) {
	out := wlc.Snapshot{Controller: LocalController, ReadAt: now}
	for _, s := range snaps {
		if !s.AP {
			continue
		}
		ssid := s.SSID
		if ssid == "" && len(ssids[s.Iface]) > 0 {
			ssid = ssids[s.Iface][0]
		}
		n := len(s.Stations)
		r := wlc.Radio{Band: s.Band, Channel: s.Channel, WidthMHz: s.ChannelWMHz, TxPowerDBm: int(s.TXPower + 0.5), Clients: n}
		if s.SurveyOK {
			r.Utilisation = int(s.ChannelBusyPct + 0.5)
		}
		ap := wlc.AP{MAC: s.HWAddr, Name: localAPName(host, s.Iface), Model: "Testudo (hostapd)", Online: true, Clients: n,
			Radios: []wlc.Radio{r}}
		if addr != nil {
			ap.IP = addr(s.Iface)
		}
		if ssid != "" {
			ap.WLANs = []wlc.WLAN{{SSID: ssid, Clients: n, Band: s.Band}}
		}
		out.APs = append(out.APs, ap)
	}
	sort.Slice(out.APs, func(i, j int) bool { return out.APs[i].Name < out.APs[j].Name })
	return out, len(out.APs) > 0
}

// ifaceIPv4 is a device's first IPv4 address, or "".
func ifaceIPv4(dev string) string {
	ifi, err := net.InterfaceByName(dev)
	if err != nil {
		return ""
	}
	addrs, _ := ifi.Addrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			return n.IP.String()
		}
	}
	return ""
}

func (e *Engine) hostName() string {
	if e.cfg.NodeName != "" {
		return e.cfg.NodeName
	}
	h, _ := os.Hostname()
	return h
}

// appliedSSIDs are the networks the Wi-Fi stage applied, by device.
func appliedSSIDs(st *wifistage.Stage) map[string][]string {
	out := map[string][]string{}
	if st == nil {
		return out
	}
	if res := st.Applied(); res != nil {
		for _, r := range res.Radios {
			out[r.Device] = r.SSIDs
		}
	}
	return out
}

// LocalAP is the node's own access point, if a radio sends.
func (e *Engine) LocalAP() (wlc.Snapshot, bool) {
	if e.wifi == nil {
		return wlc.Snapshot{}, false
	}
	return localAPs(e.hostName(), e.wifi.Snapshot(), appliedSSIDs(e.conf.wifi), ifaceIPv4, time.Now())
}

// recordLocalAP keeps the node's access points' clients over the day,
// like a controller's (series ap_clients by the access point's MAC).
func (e *Engine) recordLocalAP(now time.Time) {
	if e.tsdb == nil {
		return
	}
	snap, ok := e.LocalAP()
	if !ok {
		return
	}
	var samples []tsdb.Sample
	for _, ap := range snap.APs {
		if ap.MAC != "" {
			samples = append(samples, tsdb.Sample{Name: "ap_clients", Labels: tsdb.Labels{"ap": ap.MAC}, Value: float64(ap.Clients)})
		}
	}
	_ = e.tsdb.Record(now, samples...)
}

// WiFiSubsystem is the Health entry of the node's access points.
const WiFiSubsystem = "wifi"

// radioStatus is what the health view asks of a radio.
type radioStatus func(device string) (state string, sends bool, err error)

// wifiHealth is the subsystem's state for the radios the Wi-Fi stage
// applied: degraded while one is not running or does not send.
// known is false when the node has no radio (no entry in Health).
func wifiHealth(devices []string, status radioStatus) (state health.State, lastErr string, known bool) {
	if len(devices) == 0 {
		return "", "", false
	}
	if status == nil {
		return health.StateUnprivileged, "Wi-Fi is not available on this node (no privileges)", true
	}
	var bad []string
	for _, d := range devices {
		st, sends, err := status(d)
		switch {
		case err != nil:
			bad = append(bad, fmt.Sprintf("%s: %v", d, err))
		case st != "running":
			bad = append(bad, fmt.Sprintf("hostapd on %s is %s", d, st))
		case !sends:
			bad = append(bad, fmt.Sprintf("%s does not send (hostapd runs)", d))
		}
	}
	if len(bad) > 0 {
		return health.StateDegraded, strings.Join(bad, "; "), true
	}
	return health.StateOK, "", true
}

// checkWiFi reports the subsystem into Health; a change is published like
// any subsystem's (the timeline and the alerts).
func (e *Engine) checkWiFi() {
	if e.conf.wifi == nil {
		return
	}
	var devices []string
	if res := e.conf.wifi.Applied(); res != nil {
		for _, r := range res.Radios {
			devices = append(devices, r.Device)
		}
	}
	var status radioStatus
	if e.conf.wifi.Runner != nil {
		status = e.conf.wifi.Status
	}
	state, lastErr, known := wifiHealth(devices, status)
	// Another member of a roaming group whose radio is down (ADR 0039, R8).
	if known && state == health.StateOK && e.conf.store != nil {
		st := e.conf.store.Current()
		site, node := e.locate(st)
		if msg := e.roamHealth(st, site, node, time.Now()); msg != "" {
			state, lastErr = health.StateDegraded, msg
		}
	}
	if !known {
		if _, was := e.sup.Registry().Get(WiFiSubsystem); was {
			e.MarkSubsystem(WiFiSubsystem, false, health.StateOK, "", "")
		}
		return
	}
	// The Wi-Fi stage applies a radio again when hostapd stopped (drift);
	// the entry shows the time between, or a radio that does not come back.
	hint := ""
	if e.conf.store != nil {
		st := e.conf.store.Current()
		site, node := e.locate(st)
		hint = roamingHint(st, site, node)
	}
	e.MarkSubsystem(WiFiSubsystem, false, state, lastErr, hint)
}
