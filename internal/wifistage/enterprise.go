package wifistage

import (
	"fmt"
	"net/netip"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// WPA-Enterprise on the node's own access point (docs/decisions/0037-wifi-access-point.md
// W12): hostapd is a RADIUS client of the node's FreeRADIUS on the
// loopback, as the network's radius_client (vendor hostapd). Network
// access decides who gets in and the VLAN; hostapd puts the session's
// device (an AP_VLAN device <bss>.<vid>) into the bridge the network names
// for that VLAN. It sends accounting there too, and takes Disconnect and
// CoA from Testudo on its DAS port.

// radiusAddr is where the node's FreeRADIUS answers its own access point.
const radiusAddr = "127.0.0.1"

func enterpriseConf(st *confstore.State, line func(string, ...any), x bssConf, o Options, files map[string]string) error {
	n := x.net
	e, ok := st.Get(model.KindRADIUSClient, n.RADIUS.ID)
	if !ok {
		return fmt.Errorf("wifi network %q: its RADIUS client is gone", n.Name)
	}
	c := e.(*model.RADIUSClient)
	switch {
	case !c.Enabled:
		return fmt.Errorf("wifi network %q: its RADIUS client %q is disabled", n.Name, c.Name)
	case c.Vendor != "hostapd":
		return fmt.Errorf("wifi network %q: its RADIUS client %q must be of vendor hostapd, not %s", n.Name, c.Name, c.Vendor)
	case c.AccountingOnly:
		return fmt.Errorf("wifi network %q: its RADIUS client %q only reports accounting", n.Name, c.Name)
	case !loopback(c.Addresses):
		return fmt.Errorf("wifi network %q: its RADIUS client %q must have the address %s, where the access point asks from", n.Name, c.Name, radiusAddr)
	case o.Secret == nil:
		return fmt.Errorf("wifi network %q: no secret store to read the RADIUS client's shared secret", n.Name)
	}
	secret, err := o.Secret(c.Secret.ID)
	if err != nil || secret == "" {
		return fmt.Errorf("wifi network %q: the shared secret of the RADIUS client %q is not on this node", n.Name, c.Name)
	}
	if strings.ContainsAny(secret, "\n\r\x00") {
		return fmt.Errorf("wifi network %q: the shared secret of the RADIUS client %q is not one line", n.Name, c.Name)
	}
	acct := c.AccountingPort
	if acct == 0 {
		acct = 1813
	}
	line("ieee8021x=1")
	line("eapol_version=2")
	line("own_ip_addr=%s", radiusAddr)
	line("nas_identifier=%s", nasID(x, o))
	line("auth_server_addr=%s", radiusAddr)
	line("auth_server_port=1812")
	line("auth_server_shared_secret=%s", secret)
	line("acct_server_addr=%s", radiusAddr)
	line("acct_server_port=%d", acct)
	line("acct_server_shared_secret=%s", secret)
	// A session's address is not in hostapd's reports; the engine finds
	// it in the neighbour table at the next report (hostapd's shortest
	// interval), so user rules apply within a minute.
	line("radius_acct_interim_interval=60")
	line("wpa=2")
	line("rsn_pairwise=CCMP")
	if n.Security == "wpa3-enterprise" {
		line("wpa_key_mgmt=%s", akm(x, "WPA-EAP-SHA256", "FT-EAP"))
		line("ieee80211w=2")
	} else {
		line("wpa_key_mgmt=%s", akm(x, "WPA-EAP", "WPA-EAP-SHA256", "FT-EAP"))
		line("ieee80211w=1")
	}
	if c.CoA {
		port := c.CoAPort
		if port == 0 {
			port = 3799
		}
		line("radius_das_port=%d", port)
		line("radius_das_client=%s %s", radiusAddr, secret)
		line("radius_das_require_event_timestamp=0")
		line("radius_das_require_message_authenticator=1")
	}
	if len(n.VLANs) == 0 {
		return nil
	}
	vlans := append([]model.WiFiVLAN(nil), n.VLANs...)
	sort.Slice(vlans, func(i, j int) bool { return vlans[i].VID < vlans[j].VID })
	var b strings.Builder
	fmt.Fprintf(&b, "# Written by Testudo for the Wi-Fi network %q: VLAN, device, bridge.\n", n.Name)
	for _, v := range vlans {
		be, ok := st.Get(model.KindBridge, v.Bridge.ID)
		if !ok {
			return fmt.Errorf("wifi network %q: the bridge of VLAN %d is gone", n.Name, v.VID)
		}
		br := be.(*model.Bridge)
		if !model.AppliesTo(br, o.SiteID, o.NodeID) || !br.Enabled {
			return fmt.Errorf("wifi network %q: the bridge %q of VLAN %d is off or on another node", n.Name, br.Name, v.VID)
		}
		dev := fmt.Sprintf("%s.%d", x.device, v.VID)
		if len(dev) > 15 {
			return fmt.Errorf("wifi network %q: the device name %s is too long for VLAN %d", n.Name, dev, v.VID)
		}
		fmt.Fprintf(&b, "%d %s %s\n", v.VID, dev, br.Device)
	}
	name := x.device + ".vlan"
	files[name] = b.String()
	// A session network access gives no VLAN stays on the network's own
	// device or bridge; one given a VLAN not listed is refused.
	line("dynamic_vlan=1")
	line("vlan_file=%s", filepath.Join(o.Dir, name))
	return nil
}

// loopback says whether the addresses include the one the access point
// asks from.
func loopback(addrs []string) bool {
	want := netip.MustParseAddr(radiusAddr)
	for _, a := range addrs {
		if p, err := netip.ParsePrefix(a); err == nil && p.Contains(want) {
			return true
		}
		if ip, err := netip.ParseAddr(a); err == nil && ip == want {
			return true
		}
	}
	return false
}
