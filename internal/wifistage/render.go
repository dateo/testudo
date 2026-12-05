// Package wifistage runs the node's Wi-Fi access points
// (docs/decisions/0037-wifi-access-point.md): it renders one hostapd
// configuration per enabled radio from the model's wifi_radio and
// wifi_network objects, checks it in Go (hostapd has no dry run of its
// own), and keeps hostapd running per radio through the privileged side.
package wifistage

import (
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// Radio is the rendered access point of one radio.
type Radio struct {
	Device string `json:"device"`
	// SSIDs are the networks it sends, for the plan and the health check.
	SSIDs []string `json:"ssids"`
	// Conf is hostapd's configuration; it holds the passphrases.
	Conf string `json:"conf"`
}

// Result is the stage's artifact: the radios in device order.
type Result struct {
	Radios []Radio `json:"radios,omitempty"`
}

// Options are what the renderer needs besides the model.
type Options struct {
	SiteID, NodeID string
	// CtrlDir is hostapd's control socket directory.
	CtrlDir string
}

// Render builds the node's access points. It is pure: the same state
// gives the same bytes.
func Render(st *confstore.State, o Options) (Result, error) {
	var errs []error
	radios := map[string]*model.WiFiRadio{} // by id
	devices := map[string]string{}          // device -> radio name
	for _, e := range st.List(model.KindWiFiRadio) {
		if !model.AppliesTo(e, o.SiteID, o.NodeID) {
			continue
		}
		eff, _, err := model.Effective(e, o.SiteID, o.NodeID)
		if err != nil {
			errs = append(errs, fmt.Errorf("wifi radio %q: %w", e.GetMeta().Name, err))
			continue
		}
		r := eff.(*model.WiFiRadio)
		if !r.Enabled {
			continue
		}
		if other, ok := devices[r.Device]; ok {
			errs = append(errs, fmt.Errorf("wifi radios %q and %q both use %s", other, r.Name, r.Device))
			continue
		}
		devices[r.Device] = r.Name
		radios[r.ID] = r
	}
	nets := map[string][]*model.WiFiNetwork{} // radio id -> networks
	for _, e := range st.List(model.KindWiFiNetwork) {
		if !model.AppliesTo(e, o.SiteID, o.NodeID) {
			continue
		}
		eff, _, err := model.Effective(e, o.SiteID, o.NodeID)
		if err != nil {
			errs = append(errs, fmt.Errorf("wifi network %q: %w", e.GetMeta().Name, err))
			continue
		}
		n := eff.(*model.WiFiNetwork)
		if !n.Enabled {
			continue
		}
		if _, ok := radios[n.Radio.ID]; !ok {
			continue // its radio is off, or on another node
		}
		nets[n.Radio.ID] = append(nets[n.Radio.ID], n)
	}
	var res Result
	ids := make([]string, 0, len(radios))
	for id := range radios {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return radios[ids[i]].Device < radios[ids[j]].Device })
	for _, id := range ids {
		r := radios[id]
		list := nets[id]
		switch {
		case len(list) == 0:
			continue // a radio without a network sends nothing
		case len(list) > 1:
			// hostapd makes the devices of further networks itself, after
			// the interface stage has run (ADR 0037, Not now).
			names := []string{}
			for _, n := range list {
				names = append(names, n.Name)
			}
			sort.Strings(names)
			errs = append(errs, fmt.Errorf("wifi radio %q: one network per radio for now, not %s", r.Name, strings.Join(names, ", ")))
			continue
		}
		conf, err := hostapdConf(r, list[0], o)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		res.Radios = append(res.Radios, Radio{Device: r.Device, SSIDs: []string{list[0].SSID}, Conf: conf})
	}
	return res, errors.Join(errs...)
}

// hostapdConf renders one radio with its network.
func hostapdConf(r *model.WiFiRadio, n *model.WiFiNetwork, o Options) (string, error) {
	if err := checkSSID(n.SSID); err != nil {
		return "", fmt.Errorf("wifi network %q: %w", n.Name, err)
	}
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	line("# Written by Testudo for the Wi-Fi radio %q; changes here are overwritten.", r.Name)
	line("interface=%s", r.Device)
	line("driver=nl80211")
	if o.CtrlDir != "" {
		line("ctrl_interface=%s", o.CtrlDir)
	}
	line("country_code=%s", strings.ToUpper(r.Country))
	line("ieee80211d=1")
	if r.Band == "5ghz" {
		line("hw_mode=a")
		line("ieee80211h=1")
	} else {
		line("hw_mode=g")
	}
	line("channel=%d", r.Channel)
	line("wmm_enabled=1")
	line("ieee80211n=1")
	width := r.Width
	if width == 0 {
		width = 20
	}
	if width >= 40 {
		line("ht_capab=%s", ht40(r.Band, r.Channel))
	}
	if r.Standard == "ac" || r.Standard == "ax" && r.Band == "5ghz" {
		line("ieee80211ac=1")
		if width == 80 {
			line("vht_oper_chwidth=1")
			line("vht_oper_centr_freq_seg0_idx=%d", center80(r.Channel))
		}
	}
	if r.Standard == "ax" {
		line("ieee80211ax=1")
		if width == 80 {
			line("he_oper_chwidth=1")
			line("he_oper_centr_freq_seg0_idx=%d", center80(r.Channel))
		}
	}
	// The name as hex: no quoting rules, any bytes.
	line("ssid2=%s", hex.EncodeToString([]byte(n.SSID)))
	line("utf8_ssid=1")
	if n.Hidden {
		line("ignore_broadcast_ssid=1")
	}
	if n.Isolate {
		line("ap_isolate=1")
	}
	if n.MaxClients > 0 {
		line("max_num_sta=%d", n.MaxClients)
	}
	line("auth_algs=1")
	if n.Security == "open" {
		return b.String(), nil
	}
	if n.Passphrase == "" {
		return "", fmt.Errorf("wifi network %q: its credential has no passphrase", n.Name)
	}
	hexKey, err := checkPassphrase(n.Passphrase, n.Security)
	if err != nil {
		return "", fmt.Errorf("wifi network %q: %w", n.Name, err)
	}
	line("wpa=2")
	line("rsn_pairwise=CCMP")
	switch n.Security {
	case "wpa2":
		line("wpa_key_mgmt=WPA-PSK")
		line("ieee80211w=1")
	case "wpa2-wpa3":
		line("wpa_key_mgmt=WPA-PSK SAE")
		line("ieee80211w=1")
		line("sae_require_mfp=1")
	case "wpa3":
		line("wpa_key_mgmt=SAE")
		line("ieee80211w=2")
	}
	if hexKey {
		line("wpa_psk=%s", strings.ToLower(n.Passphrase))
	} else {
		// SAE uses wpa_passphrase too when sae_password is not set.
		line("wpa_passphrase=%s", n.Passphrase)
	}
	return b.String(), nil
}

// checkSSID: 1 to 32 bytes on one line.
func checkSSID(s string) error {
	switch {
	case len(s) == 0 || len(s) > 32:
		return fmt.Errorf("the network name is 1 to 32 bytes, not %d", len(s))
	case strings.ContainsAny(s, "\n\r\x00"):
		return errors.New("the network name is one line")
	}
	return nil
}

// checkPassphrase: 8 to 63 printable ASCII characters, or 64 hex digits
// (a WPA2 key; WPA3 needs a passphrase). It says whether p is hex.
func checkPassphrase(p, security string) (hexKey bool, err error) {
	if len(p) == 64 {
		if _, err := hex.DecodeString(p); err == nil {
			if security != "wpa2" {
				return false, errors.New("WPA3 needs a passphrase of 8 to 63 characters, not a 64-digit key")
			}
			return true, nil
		}
	}
	if len(p) < 8 || len(p) > 63 {
		return false, fmt.Errorf("the passphrase is 8 to 63 characters, not %d", len(p))
	}
	for _, c := range p {
		if c < 32 || c > 126 {
			return false, errors.New("the passphrase is printable ASCII only (letters, digits, punctuation, space)")
		}
	}
	return false, nil
}

// ht40 is the secondary channel's side: above for the lower channels of
// 2.4 GHz and the first of each 40 MHz pair on 5 GHz, below otherwise.
func ht40(band string, ch int) string {
	if band == "5ghz" {
		if (ch/4)%2 == 1 {
			return "[HT40+]"
		}
		return "[HT40-]"
	}
	if ch <= 7 {
		return "[HT40+]"
	}
	return "[HT40-]"
}

// center80 is the centre channel of the 80 MHz block a 5 GHz channel is
// in (36-48: 42, 52-64: 58, ...).
func center80(ch int) int {
	switch {
	case ch >= 149:
		return 155
	case ch >= 36 && ch <= 144:
		return 36 + ((ch-36)/16)*16 + 6
	}
	return 0
}
