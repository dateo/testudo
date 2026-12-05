package wifistage

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// Roaming (docs/decisions/0039-wifi-roaming.md): the networks of a
// roaming group get 802.11r (fast transition) and 802.11k/v (neighbor
// reports) in their hostapd configuration.

// FTKeyLifetime is how long a PMK-R0 lasts (R7): a key that outlives a
// revocation ends soon.
const FTKeyLifetime = 3600

// roamingGroups maps the networks of the site's enabled roaming groups to
// their group.
func roamingGroups(st *confstore.State, o Options) map[string]*model.WiFiRoamingGroup {
	out := map[string]*model.WiFiRoamingGroup{}
	for _, e := range st.List(model.KindWiFiRoaming) {
		if !model.AppliesTo(e, o.SiteID, o.NodeID) {
			continue
		}
		eff, _, err := model.Effective(e, o.SiteID, o.NodeID)
		if err != nil {
			continue
		}
		g := eff.(*model.WiFiRoamingGroup)
		if !g.Enabled {
			continue
		}
		for _, r := range g.Networks {
			if _, taken := out[r.ID]; !taken { // the model's check allows one group
				out[r.ID] = g
			}
		}
	}
	return out
}

// fastRoaming says the network's access point does 802.11r.
func (x bssConf) fastRoaming() bool { return x.roam != nil && !x.roam.NoFastRoaming }

// akm is the key management list: the plain entries, and with fast
// roaming the FT- ones too. Both stay, so a client without FT still joins.
func akm(x bssConf, list ...string) string {
	var out []string
	for _, a := range list {
		if strings.HasPrefix(a, "FT-") && !x.fastRoaming() {
			continue
		}
		out = append(out, a)
	}
	return strings.Join(out, " ")
}

// nasID names the access point to RADIUS and, with fast roaming, as its
// R0 key holder: unique in the mobility domain, so the node's ID and the
// network's device.
func nasID(x bssConf, o Options) string {
	if !x.fastRoaming() {
		return x.device
	}
	node := strings.ReplaceAll(o.NodeID, "-", "")
	if len(node) > 12 {
		node = node[:12]
	}
	if node == "" {
		return x.device
	}
	return node + "." + x.device
}

// roamingConf writes a group member's 802.11r and 802.11k/v lines.
func roamingConf(line func(string, ...any), x bssConf, o Options) error {
	g, n := x.roam, x.net
	if g == nil {
		return nil
	}
	if !g.NoNeighborReports {
		line("rrm_neighbor_report=1")
		line("rrm_beacon_report=1")
		line("bss_transition=1")
	}
	if !x.fastRoaming() || n.Security == "open" {
		return nil
	}
	line("mobility_domain=%s", g.MobilityDomain())
	line("ft_over_ds=0")
	line("ft_r0_key_lifetime=%d", FTKeyLifetime)
	if !n.Enterprise() {
		line("nas_identifier=%s", nasID(x, o))
		// Each access point derives the keys from the passphrase: none
		// travel between the nodes.
		line("ft_psk_generate_local=1")
		return nil
	}
	if o.FTKey == nil {
		return fmt.Errorf("wifi network %q: no secret store for the roaming group's key", n.Name)
	}
	key, err := o.FTKey(g.ID)
	if b, derr := hex.DecodeString(key); err != nil || derr != nil || len(b) != 32 {
		return fmt.Errorf("wifi network %q: the key of roaming group %q is not on this node yet", n.Name, g.Name)
	}
	line("pmk_r1_push=1")
	// Any member of the mobility domain is a key holder: the R0 key holder
	// is asked over the segment (R2), with the group's key.
	line("r0kh=ff:ff:ff:ff:ff:ff * %s", key)
	line("r1kh=00:00:00:00:00:00 00:00:00:00:00:00 %s", key)
	return nil
}
