package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// factoryNetworkKey is the factory network's entry in the default-data
// ledger: made once, at the first start, and never again, so an operator
// who deletes or changes it keeps their own.
const factoryNetworkKey = "factory-network"

// factoryNetworkKinds are the kinds whose objects mean someone has set
// the network up already; the factory network is then not made.
var factoryNetworkKinds = []model.Kind{model.KindZone, model.KindInterface, model.KindFilterRule, model.KindNATRule,
	model.KindDHCPScope, model.KindDNSResolver, model.KindSite, model.KindClusterNode}

// factoryNetworkOps are the objects of an appliance's network out of the
// box (--factory-network, packaging/appliance):
//
//   - the site "default" and this node in it, named after its host name
//     with the LAN address: the interfaces, DHCP and the resolver are
//     this node's (DHCP scopes belong to a site or a node);
//   - zones wan and lan, each dropping what no rule lets through;
//   - the uplink by DHCP in wan, the LAN port with its address in lan;
//   - the LAN out through the uplink: one rule and the masquerade;
//   - DHCP on the LAN (.100 to .199) and the resolver answering there;
//   - default-deny with SSH and the console from the LAN only, unless the
//     model has a firewall policy already;
//   - with a Wi-Fi card (f.WiFiPresent), the zone wifi with the card's
//     address, DHCP and the resolver there, and out through the uplink
//     only: Wi-Fi to the LAN stays dropped, and neither SSH nor the
//     console answer there (need-to-know, ADR 0037). No radio and no
//     network: their passphrase is the operator's, set in first setup.
//
// DHCP and DNS open their own ports on the LAN. Each object is labelled
// and made with the ledger, like the default data.
func factoryNetworkOps(st *confstore.State, f *config.FactoryNetwork, ledgerID, rel string) ([]confstore.Op, error) {
	var ops []confstore.Op
	scope := model.ScopeGlobal
	add := func(e model.Entity) (string, error) {
		m := e.GetMeta()
		m.ID = confstore.NewID()
		m.Scope = scope
		m.Labels = map[string]string{"default": factoryNetworkKey, "release": rel}
		m.MadeWith = &model.OwnerRef{Kind: model.KindDataDefaults, ID: ledgerID}
		raw, err := json.Marshal(e)
		if err != nil {
			return "", err
		}
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: m.ID, Object: raw})
		return m.ID, nil
	}
	meta := func(name, desc string) model.Meta { return model.Meta{Name: name, Description: desc} }
	var err error
	must := func(id string, e error) string {
		if err == nil {
			err = e
		}
		return id
	}

	site := must(add(&model.Site{Meta: meta("default", "This appliance's site (factory network)")}))
	node := must(add(&model.ClusterNode{Meta: meta(f.Node, "This appliance (factory network)"), Site: model.Ref[model.Site]{ID: site},
		Hostname: f.Node, Address: f.LANAddress.Addr().String()}))
	wan := must(add(&model.Zone{Meta: meta("wan", "The uplink (factory network)"), DefaultAction: "drop"}))
	lan := must(add(&model.Zone{Meta: meta("lan", "The local network (factory network)"), DefaultAction: "drop"}))
	scope = model.NodeScope(node)
	must(add(&model.Interface{Meta: meta("wan", "The uplink, by DHCP (factory network)"), Device: f.WAN,
		Zone: model.Ref[model.Zone]{ID: wan}, DHCP: true, Enabled: true}))
	lanIf := must(add(&model.Interface{Meta: meta("lan", "The local network (factory network)"), Device: f.LAN,
		Zone: model.Ref[model.Zone]{ID: lan}, Addresses: []string{f.LANAddress.String()}, Enabled: true}))
	scope = model.ScopeGlobal
	must(add(&model.FilterRule{Meta: meta("lan-to-wan", "The local network may go out (factory network)"), Sequence: 200,
		Enabled: true, Action: "accept", FromZones: []model.Ref[model.Zone]{{ID: lan}}, ToZones: []model.Ref[model.Zone]{{ID: wan}},
		Protocol: "any"}))
	must(add(&model.NATRule{Meta: meta("wan-masquerade", "The local network behind the uplink's address (factory network)"),
		Enabled: true, Type: "masquerade", Zone: model.Ref[model.Zone]{ID: wan}, Protocol: "any"}))
	scope = model.NodeScope(node)
	from, to := f.Pool()
	router := f.LANAddress.Addr().String()
	must(add(&model.DHCPScope{Meta: meta("lan-dhcp", "Addresses for the local network (factory network)"), Enabled: true,
		Interface: model.Ref[model.Interface]{ID: lanIf}, Subnet: f.LANAddress.Masked().String(),
		Pools: []string{from.String() + "-" + to.String()}, Router: router, DNSServers: []string{router}}))
	resolverIfs := []model.Ref[model.Interface]{{ID: lanIf}}
	if f.WiFi != "" && f.WiFiPresent {
		scope = model.ScopeGlobal
		wifi := must(add(&model.Zone{Meta: meta("wifi", "The Wi-Fi networks (factory network)"), DefaultAction: "drop"}))
		must(add(&model.FilterRule{Meta: meta("wifi-to-wan", "Wi-Fi may go out, not into the LAN (factory network)"), Sequence: 210,
			Enabled: true, Action: "accept", FromZones: []model.Ref[model.Zone]{{ID: wifi}}, ToZones: []model.Ref[model.Zone]{{ID: wan}},
			Protocol: "any"}))
		scope = model.NodeScope(node)
		wifiIf := must(add(&model.Interface{Meta: meta("wifi", "The Wi-Fi card (factory network)"), Device: f.WiFi,
			Zone: model.Ref[model.Zone]{ID: wifi}, Addresses: []string{f.WiFiAddress.String()}, Enabled: true}))
		from, to := config.PoolOf(f.WiFiAddress)
		router := f.WiFiAddress.Addr().String()
		must(add(&model.DHCPScope{Meta: meta("wifi-dhcp", "Addresses for the Wi-Fi networks (factory network)"), Enabled: true,
			Interface: model.Ref[model.Interface]{ID: wifiIf}, Subnet: f.WiFiAddress.Masked().String(),
			Pools: []string{from.String() + "-" + to.String()}, Router: router, DNSServers: []string{router}}))
		resolverIfs = append(resolverIfs, model.Ref[model.Interface]{ID: wifiIf})
	}
	must(add(&model.DNSResolver{Meta: meta("resolver", "Answers the local networks (factory network)"), Enabled: true,
		Interfaces: resolverIfs, Mode: "recursive", DNSSEC: true}))
	scope = model.ScopeGlobal
	if len(st.List(model.KindFirewallPolicy)) == 0 {
		must(add(&model.FirewallPolicy{Meta: meta("default", "Default-deny; SSH and the console from the LAN only (factory network)"),
			DefaultDeny: true, AllowEstablished: true, DropInvalid: true, AllowLoopback: true, AllowICMP: true,
			ManagementZones: []model.Ref[model.Zone]{{ID: lan}}}))
	}
	if err != nil {
		return nil, fmt.Errorf("factory network: %w", err)
	}
	return ops, nil
}

// networkSetUp reports whether the model has a network of its own.
func networkSetUp(st *confstore.State) bool {
	for _, k := range factoryNetworkKinds {
		if len(st.List(k)) > 0 {
			return true
		}
	}
	return false
}

// wifiDevice says whether this host has the device and it is a Wi-Fi
// device; a variable for the tests.
var wifiDevice = func(dev string) bool {
	_, err := os.Stat(filepath.Join("/sys/class/net", dev, "phy80211"))
	return err == nil
}
