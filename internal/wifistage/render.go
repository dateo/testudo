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
	"net"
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
	// Conf is hostapd's configuration; it holds the passphrases and the
	// RADIUS shared secrets.
	Conf string `json:"conf"`
	// VLANFiles are the VLAN files of its enterprise networks: the file's
	// name in the stage's directory, and its lines (ADR 0037 W12).
	VLANFiles map[string]string `json:"vlan_files,omitempty"`
	// BSS are its networks in order: the network's ID and the device
	// hostapd sends it on.
	BSS []BSS `json:"bss,omitempty"`
}

// BSS is one network of a radio as it is sent.
type BSS struct {
	Network string `json:"network"`
	Device  string `json:"device"`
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
	// MAC is a radio's permanent address (its phy's), for the addresses
	// of several networks; nil or "" refuses a radio with more than one.
	MAC func(device string) string
	// Dir is where the VLAN files are, which the configuration names.
	Dir string
	// Secret reads a credential's value: an enterprise network's RADIUS
	// shared secret. Nil refuses enterprise networks.
	Secret func(credID string) (string, error)
	// FTKey is a roaming group's 256-bit key for its Enterprise members'
	// key holders (ADR 0039, R3), as 64 hex digits, from the secret
	// store. Nil refuses fast roaming on Enterprise networks.
	FTKey func(groupID string) (string, error)
}

// MaxNetworks is how many networks a radio sends: the addresses of a
// radio's networks are a block of eight (W10).
const MaxNetworks = 8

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
	groups := roamingGroups(st, o)
	var res Result
	ids := make([]string, 0, len(radios))
	for id := range radios {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return radios[ids[i]].Device < radios[ids[j]].Device })
	for _, id := range ids {
		r := radios[id]
		list := nets[id]
		if len(list) == 0 {
			continue // a radio without a network sends nothing
		}
		bss, err := arrange(st, r, list, o)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for i := range bss {
			bss[i].roam = groups[bss[i].net.ID]
		}
		files := map[string]string{}
		conf, err := hostapdConf(st, r, bss, o, files)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ssids := make([]string, 0, len(bss))
		sent := make([]BSS, 0, len(bss))
		for _, b := range bss {
			ssids = append(ssids, b.net.SSID)
			sent = append(sent, BSS{Network: b.net.ID, Device: b.device})
		}
		rad := Radio{Device: r.Device, SSIDs: ssids, Conf: conf, BSS: sent}
		if len(files) > 0 {
			rad.VLANFiles = files
		}
		res.Radios = append(res.Radios, rad)
	}
	return res, errors.Join(errs...)
}

// bssConf is one network of a radio as hostapd sends it: its device
// (the radio's for the first, <radio>_<n> for the others, which hostapd
// makes), its address when the radio sends several, and its bridge.
type bssConf struct {
	net           *model.WiFiNetwork
	device, bssid string
	bridge        string
	// roam is the roaming group the network is in; nil without one.
	roam *model.WiFiRoamingGroup
}

// arrange orders a radio's networks and gives each its device, address and
// bridge (ADR 0037, W10). The network without a bridge goes first, on the
// radio's own device, where an interface puts it in a zone; every further
// network names a bridge, which hostapd joins its device to.
func arrange(st *confstore.State, r *model.WiFiRadio, list []*model.WiFiNetwork, o Options) ([]bssConf, error) {
	if len(list) > MaxNetworks {
		return nil, fmt.Errorf("wifi radio %q: at most %d networks, not %d", r.Name, MaxNetworks, len(list))
	}
	sort.Slice(list, func(i, j int) bool {
		bi, bj := list[i].Bridge.ID == "", list[j].Bridge.ID == ""
		if bi != bj {
			return bi
		}
		return list[i].Name < list[j].Name
	})
	var bare []string
	for _, n := range list {
		if n.Bridge.ID == "" {
			bare = append(bare, n.Name)
		}
	}
	if len(bare) > 1 {
		return nil, fmt.Errorf("wifi radio %q: only one network may use the radio's own device; give %s a bridge", r.Name, strings.Join(bare[1:], ", "))
	}
	var base net.HardwareAddr
	if len(list) > 1 {
		if o.MAC != nil {
			base, _ = net.ParseMAC(o.MAC(r.Device))
		}
		if len(base) != 6 {
			return nil, fmt.Errorf("wifi radio %q: cannot read the address of %s, which several networks need", r.Name, r.Device)
		}
	}
	out := make([]bssConf, 0, len(list))
	for i, n := range list {
		b := bssConf{net: n, device: r.Device}
		if i > 0 {
			b.device = fmt.Sprintf("%s_%d", r.Device, i)
			if len(b.device) > 15 {
				return nil, fmt.Errorf("wifi radio %q: the device name %s is too long for a further network; rename the radio's device", r.Name, b.device)
			}
		}
		if base != nil {
			b.bssid = bssidOf(base, i)
		}
		if n.Bridge.ID != "" {
			e, ok := st.Get(model.KindBridge, n.Bridge.ID)
			if !ok {
				return nil, fmt.Errorf("wifi network %q: its bridge is gone", n.Name)
			}
			br := e.(*model.Bridge)
			if !model.AppliesTo(br, o.SiteID, o.NodeID) || !br.Enabled {
				return nil, fmt.Errorf("wifi network %q: its bridge %q is off or on another node", n.Name, br.Name)
			}
			b.bridge = br.Device
		}
		out = append(out, b)
	}
	return out, nil
}

// bssidOf is the address of a radio's network i when it sends several:
// the card's address made locally administered, its last three bits the
// network's number. hostapd wants the first network's address to start
// the block the others are in, which a card's own address (often odd)
// does not.
func bssidOf(base net.HardwareAddr, i int) string {
	a := make(net.HardwareAddr, 6)
	copy(a, base)
	a[0] = (a[0] | 0x02) &^ 0x01
	a[5] = a[5]&^0x07 | byte(i)
	return a.String()
}

// hostapdConf renders one radio with its networks.
func hostapdConf(st *confstore.State, r *model.WiFiRadio, bss []bssConf, o Options, files map[string]string) (string, error) {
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
	for i, x := range bss {
		if i > 0 {
			line("")
			line("bss=%s", x.device)
			if o.CtrlDir != "" {
				line("ctrl_interface=%s", o.CtrlDir)
			}
		}
		if err := networkConf(line, x); err != nil {
			return "", err
		}
		if x.net.Enterprise() {
			if err := enterpriseConf(st, line, x, o, files); err != nil {
				return "", err
			}
		}
		if err := roamingConf(line, x, o); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}

// networkConf renders one network's part: hostapd reads the lines after a
// bss= line as that network's.
func networkConf(line func(string, ...any), x bssConf) error {
	n := x.net
	if err := checkSSID(n.SSID); err != nil {
		return fmt.Errorf("wifi network %q: %w", n.Name, err)
	}
	if x.bssid != "" {
		line("bssid=%s", x.bssid)
	}
	if x.bridge != "" {
		line("bridge=%s", x.bridge)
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
	if n.Security == "open" || n.Enterprise() {
		return nil
	}
	if n.Passphrase == "" {
		return fmt.Errorf("wifi network %q: its credential has no passphrase", n.Name)
	}
	hexKey, err := checkPassphrase(n.Passphrase, n.Security)
	if err != nil {
		return fmt.Errorf("wifi network %q: %w", n.Name, err)
	}
	line("wpa=2")
	line("rsn_pairwise=CCMP")
	switch n.Security {
	case "wpa2":
		line("wpa_key_mgmt=%s", akm(x, "WPA-PSK", "FT-PSK"))
		line("ieee80211w=1")
	case "wpa2-wpa3":
		line("wpa_key_mgmt=%s", akm(x, "WPA-PSK", "FT-PSK", "SAE", "FT-SAE"))
		line("ieee80211w=1")
		line("sae_require_mfp=1")
	case "wpa3":
		line("wpa_key_mgmt=%s", akm(x, "SAE", "FT-SAE"))
		line("ieee80211w=2")
	}
	if hexKey {
		line("wpa_psk=%s", strings.ToLower(n.Passphrase))
	} else {
		// SAE uses wpa_passphrase too when sae_password is not set.
		line("wpa_passphrase=%s", n.Passphrase)
	}
	return nil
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
