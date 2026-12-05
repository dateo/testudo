package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/nac"
	"github.com/dateo/testudo/internal/secrets"
)

// wifiFTKey is a Wi-Fi roaming group's key for the key holders of its
// Enterprise members (docs/decisions/0039-wifi-roaming.md, R3): 256 bits
// in the replicated secret store, never in the model, logs or SQLite. The
// member that does the cluster's chores makes it when its stage first
// needs it; the others get it through the store, and their stage takes it
// at the next apply.
func (e *Engine) wifiFTKey(groupID string) (string, error) {
	if e.conf.secrets.Dir == "" {
		return "", errors.New("no secret store")
	}
	name := "wifi-ft-" + groupID
	if !secrets.ValidName(name) {
		return "", errors.New("bad roaming group id")
	}
	if k, err := e.conf.secrets.Get(name); err == nil && len(k) == 32 {
		return hex.EncodeToString(k), nil
	}
	if !e.LeadsCluster() {
		return "", errors.New("the roaming group's key has not reached this member yet")
	}
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return "", err
	}
	if err := e.conf.secrets.Put(name, k); err != nil {
		return "", err
	}
	return hex.EncodeToString(k), nil
}

// disconnectRoamed disconnects a station from this node's access points by
// its MAC, without a session of its own (ADR 0039, R7): with fast roaming
// a device that signed in on another member joins here from the group's
// keys, without RADIUS. Each Enterprise network of a roaming group on this
// node gets a Disconnect-Request on its hostapd's DAS, which also drops the
// station's PMKSA cache entry. It reports whether any access point took it.
func (e *Engine) disconnectRoamed(ctx context.Context, mac, why string) bool {
	if e.conf.store == nil {
		return false
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	roaming := map[string]bool{}
	for _, g := range st.List(model.KindWiFiRoaming) {
		if !model.AppliesTo(g, site, node) {
			continue
		}
		if g := g.(*model.WiFiRoamingGroup); g.Enabled && !g.NoFastRoaming {
			for _, r := range g.Networks {
				roaming[r.ID] = true
			}
		}
	}
	took := false
	sent := map[string]bool{} // one request per RADIUS client: one hostapd DAS each
	for _, x := range st.List(model.KindWiFiNetwork) {
		n := x.(*model.WiFiNetwork)
		if !roaming[n.ID] || !n.Enabled || !n.Enterprise() || !model.AppliesTo(n, site, node) || sent[n.RADIUS.ID] {
			continue
		}
		ce, ok := st.Get(model.KindRADIUSClient, n.RADIUS.ID)
		if !ok {
			continue
		}
		c := ce.(*model.RADIUSClient)
		if !c.Enabled || !c.CoA {
			continue
		}
		sent[c.ID] = true
		secret, err := e.credentialValue(c.Secret.ID)
		if err != nil {
			continue
		}
		res := nac.CoA{To: netip.MustParseAddr("127.0.0.1"), Port: c.CoAPort, Secret: secret, Vendor: c.Vendor,
			Action: nac.CoADisconnect, MAC: mac}.Send(ctx)
		args, _ := json.Marshal(map[string]any{"mac": mac, "client": c.Name, "action": nac.CoADisconnect, "why": why,
			"roamed": true, "sent": res.Sent, "ack": res.Ack})
		var aerr error
		if !res.Ack {
			// A NAK is the usual answer: the station is not on this access point.
			aerr = errors.New(res.Error)
		}
		e.Audit("system", "nac.coa", string(args), aerr)
		took = took || res.Ack
	}
	return took
}

// roamingHint is what Health adds to the Wi-Fi entry for this node's
// roaming groups (ADR 0039, R8): members whose 2.4 GHz channels overlap
// (closer than five channels apart) disturb each other; 1, 6 and 11 do
// not. Empty when nothing overlaps.
func roamingHint(st *confstore.State, site, node string) string {
	radioOf := func(n *model.WiFiNetwork) *model.WiFiRadio {
		e, ok := st.Get(model.KindWiFiRadio, n.Radio.ID)
		if !ok {
			return nil
		}
		eff, _, err := model.Effective(e, site, n.Scope.Target())
		if err != nil {
			return nil
		}
		return eff.(*model.WiFiRadio)
	}
	var hints []string
	for _, ge := range st.List(model.KindWiFiRoaming) {
		g := ge.(*model.WiFiRoamingGroup)
		if !g.Enabled || !model.AppliesTo(g, site, node) {
			continue
		}
		var mine *model.WiFiRadio
		var others []*model.WiFiNetwork
		for _, r := range g.Networks {
			ne, ok := st.Get(model.KindWiFiNetwork, r.ID)
			if !ok {
				continue
			}
			n := ne.(*model.WiFiNetwork)
			if n.Scope.Target() == node {
				mine = radioOf(n)
			} else {
				others = append(others, n)
			}
		}
		if mine == nil || mine.Band != "2.4ghz" {
			continue
		}
		for _, n := range others {
			r := radioOf(n)
			if r == nil || r.Band != "2.4ghz" {
				continue
			}
			if d := mine.Channel - r.Channel; d > -5 && d < 5 {
				hints = append(hints, fmt.Sprintf("roaming group %q: channel %d here and %d on %s overlap; use 1, 6 and 11", g.Name, mine.Channel, r.Channel, n.Name))
			}
		}
	}
	sort.Strings(hints)
	return strings.Join(hints, "; ")
}
