package model

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"
)

// Kind names. They are part of the wire format; never rename one without a
// migration.
const (
	KindInterface     Kind = "interface"
	KindZone          Kind = "zone"
	KindAlias         Kind = "alias"
	KindFilterRule    Kind = "filter_rule"
	KindNATRule       Kind = "nat_rule"
	KindGateway       Kind = "gateway"
	KindRoute         Kind = "route"
	KindBGPNeighbor   Kind = "bgp_neighbor"
	KindOSPFArea      Kind = "ospf_area"
	KindVRF           Kind = "vrf"
	KindWGTunnel      Kind = "wg_tunnel"
	KindWGPeer        Kind = "wg_peer"
	KindUser          Kind = "user"
	KindGroup         Kind = "group"
	KindRole          Kind = "role"
	KindCertificate   Kind = "certificate"
	KindLBService     Kind = "lb_service"
	KindLBBackendPool Kind = "lb_backend_pool"
	KindLBRouter      Kind = "lb_router"
	KindMiddleware    Kind = "middleware"
	KindSite          Kind = "site"
	KindClusterNode   Kind = "cluster_node"

	KindFirewallPolicy Kind = "firewall_policy"
	KindAccessResource Kind = "access_resource"
	KindAccessPolicy   Kind = "access_policy"
	KindPolicyRoute    Kind = "policy_route"
	KindOIDCProvider   Kind = "oidc_provider"
	KindAPIToken       Kind = "api_token"
	KindWallDisplay    Kind = "wall_display"
	KindFabric         Kind = "fabric"
	KindPathPolicy     Kind = "path_policy"
	KindHAPair         Kind = "ha_pair"
	KindDHCPScope      Kind = "dhcp_scope"
	KindRouterAdvert   Kind = "router_advert"
	KindDNSResolver    Kind = "dns_resolver"
	KindDNSRecord      Kind = "dns_record"
	KindNTPService     Kind = "ntp_service"
	KindAccessGrant    Kind = "access_grant"
	KindNodeSettings   Kind = "node_settings"
	KindBond           Kind = "bond"
	KindBridge         Kind = "bridge"
	KindVLAN           Kind = "vlan"
	KindPPPoE          Kind = "pppoe"
	KindDHCPRelay      Kind = "dhcp_relay"
	KindDHCPv6Client   Kind = "dhcpv6_client"
	KindLogExport      Kind = "log_export"
	KindSNMPUser       Kind = "snmp_user"
	KindSNMPAgent      Kind = "snmp_agent"
	KindIPsecTunnel    Kind = "ipsec_tunnel"
	KindLDAPDirectory  Kind = "ldap_directory"
	KindRADIUSServer   Kind = "radius_server"
	KindSAMLProvider   Kind = "saml_provider"
	KindRADIUSAcct     Kind = "radius_accounting"
	KindTACACSServer   Kind = "tacacs_server"
	KindIntelSource    Kind = "intel_source"
	KindIPSPolicy      Kind = "ips_policy"
	KindIPSRuleSource  Kind = "ips_rule_source"
	KindAppRule        Kind = "app_rule"
	KindXDPFilter      Kind = "xdp_filter"
	KindRolloutPolicy  Kind = "rollout_policy"
	KindFenceDevice    Kind = "fence_device"
	KindCaptivePortal  Kind = "captive_portal"
	KindVoucherBatch   Kind = "voucher_batch"
)

func init() {
	register("interfaces", "Interface", "interfaces/assignments", allLevels, func() Entity { return &Interface{} })
	register("bonds", "Bond", "interfaces/bonds", nodeOnly, func() Entity { return &Bond{} })
	register("bridges", "Bridge", "interfaces/bridges", nodeOnly, func() Entity { return &Bridge{} })
	register("vlans", "VLAN", "interfaces/vlans", nodeOnly, func() Entity { return &VLAN{} })
	register("pppoe", "PPPoE link", "interfaces/pppoe", nodeOnly, func() Entity { return &PPPoE{} })
	register("dhcpv6-clients", "DHCPv6 client", "interfaces/dhcpv6", nodeOnly, func() Entity { return &DHCPv6Client{} })
	register("ipsec-tunnels", "IPsec tunnel", "vpn/ipsec", nodeOnly, func() Entity { return &IPsecTunnel{} })
	register("zones", "Zone", "firewall/zones", allLevels, func() Entity { return &Zone{} })
	register("aliases", "Alias", "firewall/aliases", allLevels, func() Entity { return &Alias{} })
	register("filter-rules", "Filter rule", "firewall/rules", allLevels, func() Entity { return &FilterRule{} })
	register("nat-rules", "NAT rule", "firewall/nat", allLevels, func() Entity { return &NATRule{} })
	register("gateways", "Gateway", "routing/gateways", []string{"site", "node"}, func() Entity { return &Gateway{} })
	register("routes", "Static route", "routing/static", allLevels, func() Entity { return &Route{} })
	register("bgp-neighbors", "BGP neighbor", "routing/bgp", []string{"site", "node"}, func() Entity { return &BGPNeighbor{} })
	register("ospf-areas", "OSPF area", "routing/ospf", []string{"site", "node"}, func() Entity { return &OSPFArea{} })
	register("vrfs", "VRF", "routing/vrfs", allLevels, func() Entity { return &VRF{} })
	register("wg-tunnels", "WireGuard tunnel", "vpn/tunnels", []string{"site", "node"}, func() Entity { return &WGTunnel{} })
	register("wg-peers", "WireGuard peer", "vpn/peers", allLevels, func() Entity { return &WGPeer{} })
	register("users", "User", "system/users", globalOny, func() Entity { return &User{} })
	register("groups", "Group", "system/groups", globalOny, func() Entity { return &Group{} })
	register("roles", "Role", "system/roles", globalOny, func() Entity { return &Role{} })
	register("certificates", "Certificate", "system/certificates", allLevels, func() Entity { return &Certificate{} })
	register("lb-services", "Load balancer service", "loadbalancer/services", allLevels, func() Entity { return &LBService{} })
	register("lb-backend-pools", "Backend pool", "loadbalancer/pools", allLevels, func() Entity { return &LBBackendPool{} })
	register("lb-routers", "Router", "loadbalancer/routers", allLevels, func() Entity { return &LBRouter{} })
	register("middlewares", "Middleware", "loadbalancer/middlewares", allLevels, func() Entity { return &Middleware{} })
	register("sites", "Site", "cluster/sites", globalOny, func() Entity { return &Site{} })
	register("cluster-nodes", "Cluster node", "cluster/nodes", globalOny, func() Entity { return &ClusterNode{} })
	register("firewall-policies", "Firewall policy", "firewall/policy", allLevels, func() Entity { return &FirewallPolicy{} })
	register("access-resources", "Access resource", "access/resources", allLevels, func() Entity { return &AccessResource{} })
	register("policy-routes", "Policy route", "routing/policy", allLevels, func() Entity { return &PolicyRoute{} })
	register("access-policies", "Access policy", "access/policies", allLevels, func() Entity { return &AccessPolicy{} })
	register("oidc-providers", "OIDC provider", "system/oidc", globalOny, func() Entity { return &OIDCProvider{} })
	register("ldap-directories", "LDAP directory", "system/ldap", globalOny, func() Entity { return &LDAPDirectory{} })
	register("radius-servers", "RADIUS server", "system/radius", globalOny, func() Entity { return &RADIUSServer{} })
	register("radius-accounting", "RADIUS accounting", "system/lanid", allLevels, func() Entity { return &RADIUSAccounting{} })
	register("ips-policies", "Intrusion prevention", "firewall/ips", allLevels, func() Entity { return &IPSPolicy{} })
	register("ips-rule-sources", "IPS rule source", "firewall/ips-rules", globalOny, func() Entity { return &IPSRuleSource{} })
	register("app-rules", "Application rule", "firewall/apps", allLevels, func() Entity { return &AppRule{} })
	register("rollout-policies", "Rollout policy", "cluster/rollout", globalOny, func() Entity { return &RolloutPolicy{} })
	register("xdp-filters", "Early drop", "firewall/xdp", allLevels, func() Entity { return &XDPFilter{} })
	register("intel-sources", "Intelligence source", "firewall/intel", globalOny, func() Entity { return &IntelSource{} })
	register("tacacs-servers", "TACACS+ server", "system/tacacs", globalOny, func() Entity { return &TACACSServer{} })
	register("saml-providers", "SAML identity provider", "system/saml", globalOny, func() Entity { return &SAMLProvider{} })
	register("api-tokens", "API token", "system/tokens", globalOny, func() Entity { return &APIToken{} })
	register("wall-displays", "Wall display", "system/walls", globalOny, func() Entity { return &WallDisplay{} })
	register("fabrics", "Fabric", "cluster/fabric", globalOny, func() Entity { return &Fabric{} })
	register("path-policies", "Path policy", "routing/paths", allLevels, func() Entity { return &PathPolicy{} })
	register("ha-pairs", "HA pair", "cluster/ha", []string{"site"}, func() Entity { return &HAPair{} })
	register("fence-devices", "Fence device", "cluster/fence", globalOny, func() Entity { return &FenceDevice{} })
	register("captive-portals", "Captive portal", "access/portals", allLevels, func() Entity { return &CaptivePortal{} })
	register("voucher-batches", "Guest vouchers", "access/vouchers", globalOny, func() Entity { return &VoucherBatch{} })
	register("dhcp-scopes", "DHCP scope", "services/dhcp", []string{"site", "node"}, func() Entity { return &DHCPScope{} })
	register("router-adverts", "Router advertisement", "services/ra", []string{"site", "node"}, func() Entity { return &RouterAdvert{} })
	register("dns-resolvers", "DNS resolver", "services/dns", allLevels, func() Entity { return &DNSResolver{} })
	register("dns-records", "DNS record", "services/dns-records", allLevels, func() Entity { return &DNSRecord{} })
	register("ntp-services", "NTP service", "services/ntp", allLevels, func() Entity { return &NTPService{} })
	register("dhcp-relays", "DHCP relay", "services/dhcp-relay", allLevels, func() Entity { return &DHCPRelay{} })
	register("snmp-users", "SNMP user", "services/snmp-users", allLevels, func() Entity { return &SNMPUser{} })
	register("snmp-agents", "SNMP agent", "services/snmp", allLevels, func() Entity { return &SNMPAgent{} })
	register("access-grants", "Access grant", "access/grants", allLevels, func() Entity { return &AccessGrant{} })
	register("node-settings", "Node settings", "system/settings", allLevels, func() Entity { return &NodeSettings{} })
	register("log-exports", "Log export", "system/log-export", allLevels, func() Entity { return &LogExport{} })
}

// Interface binds a kernel network device on one node to a zone and says
// how it is configured: addresses, a DHCP client, the MTU, the link state.
// What is not set is left as the node has it; a disabled interface is not
// configured by Testudo at all.
type Interface struct {
	Meta      `yaml:",inline"`
	Device    string    `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Kernel device name such as eth0,fact=1"`
	Zone      Ref[Zone] `json:"zone,omitzero" yaml:"zone,omitempty" validate:"-" ui:"label=Zone,widget=ref-picker,ref=zone,role=in_zone,order=20,fact=2"`
	Addresses []string  `json:"addresses,omitempty" yaml:"addresses,omitempty" validate:"max=64,dive,cidr" ui:"label=Addresses,widget=list,list=address,order=30,help=IPv4 or IPv6 in CIDR form,fact=3"`
	DHCP      bool      `json:"dhcp,omitempty" yaml:"dhcp,omitempty" validate:"-" ui:"label=DHCP client,order=40,help=Gets an IPv4 address and routes from the network"`
	Down      bool      `json:"down,omitempty" yaml:"down,omitempty" validate:"-" ui:"label=Link down,order=45,help=Takes the link down"`
	MTU       int       `json:"mtu,omitempty" yaml:"mtu,omitempty" validate:"omitempty,min=576,max=65535" ui:"label=MTU,order=50"`
	VRF       Ref[VRF]  `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=60"`
	Enabled   bool      `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
}

func (Interface) Kind() Kind { return KindInterface }

// Zone groups interfaces and tunnels that share a trust level.
type Zone struct {
	Meta          `yaml:",inline"`
	DefaultAction string `json:"default_action" yaml:"default_action" validate:"required,oneof=accept drop reject" ui:"label=Default action,widget=select,order=10,help=Applied to traffic entering from this zone that no rule matches,fact=1"`
	IntraZone     bool   `json:"intra_zone,omitempty" yaml:"intra_zone,omitempty" validate:"-" ui:"label=Allow traffic inside the zone,order=20"`
	AntiSpoof     bool   `json:"anti_spoof,omitempty" yaml:"anti_spoof,omitempty" validate:"-" ui:"label=Reverse-path check,order=30"`
}

func (Zone) Kind() Kind { return KindZone }

// Alias is a named set of hosts, networks or ports, or a set filled at run
// time: from a URL, the intelligence sources (countries, autonomous
// systems, services, threats), or the addresses of users and groups.
type Alias struct {
	Meta    `yaml:",inline"`
	Type    string       `json:"type" yaml:"type" validate:"required,oneof=host network port url_table geoip identity intel" ui:"label=Type,widget=select,order=10,help=identity: the addresses users are behind now (from RADIUS accounting and WireGuard peers); intel: networks the intelligence sources know (countries and autonomous systems and services and threats)"`
	Entries []string     `json:"entries,omitempty" yaml:"entries,omitempty" validate:"max=65536,dive,required,max=64" ui:"label=Entries,widget=list,list=alias,order=20,help=Addresses or networks or port ranges or ISO country codes depending on type; for identity user names and group:<group>; for intel country:DE or asn:3320 or service:aws&region:eu-central-1 or category:c2&confidence:80 or source:<source>"`
	Members []Ref[Alias] `json:"members,omitempty" yaml:"members,omitempty" validate:"max=64" ui:"label=Nested aliases,widget=ref-picker,ref=alias,role=includes,order=30"`
	URL     string       `json:"url,omitempty" yaml:"url,omitempty" validate:"required_if=Type url_table,omitempty,url" ui:"label=URL,order=40"`
	Refresh string       `json:"refresh,omitempty" yaml:"refresh,omitempty" validate:"omitempty,duration" ui:"label=Refresh interval,order=50,help=For example 1h"`
}

func (Alias) Kind() Kind { return KindAlias }

// FilterRule is one ordered packet-filter rule. It matches From one side
// To the other (ADR P2 in docs/design/policy): zones (This firewall is a
// zone of its own), the interfaces that narrow them, addresses and
// locations; the kernel chain follows from the zones (Chains).
type FilterRule struct {
	Meta           `yaml:",inline"`
	Sequence       int           `json:"sequence" yaml:"sequence" validate:"min=0,max=1000000" ui:"label=Order,order=10,help=Rules are evaluated from low to high"`
	Enabled        bool          `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Action         string        `json:"action" yaml:"action" validate:"required,oneof=accept drop reject inspect" ui:"label=Action,widget=select,order=20,fact=1,help=inspect: accept and hand to the intrusion prevention while it runs"`
	FromZones      []Ref[Zone]   `json:"from_zones,omitempty" yaml:"from_zones,omitempty" validate:"max=32" ui:"label=From zones,widget=ref-picker,ref=zone,role=matches_from,group=From,order=40,fact=2,help=Empty is any zone; This firewall for traffic the firewall sends"`
	FromInterfaces []ObjRef      `json:"from_interfaces,omitempty" yaml:"from_interfaces,omitempty" validate:"max=32" ui:"label=From interfaces,widget=ref-picker,ref=interface|wg_tunnel,role=arrives_on,group=From,order=45,help=Narrow the zones they belong to: traffic arriving on these interfaces"`
	FromAddresses  []Match       `json:"from_addresses,omitempty" yaml:"from_addresses,omitempty" validate:"max=64" ui:"label=From addresses,widget=match-picker,ref=alias|host|host_group,literals=address,role=matches_from,group=From,order=50,help=Hosts and groups and lists or typed addresses and networks; empty is any"`
	FromIdentities []ObjRef      `json:"from_identities,omitempty" yaml:"from_identities,omitempty" validate:"max=64" ui:"label=Users and groups,widget=ref-picker,ref=user|group|wg_peer,role=matches_from,group=From,order=52,help=Only traffic Testudo can tie to one of these; traffic without a known user does not match"`
	FromLocations  *Locations    `json:"from_locations,omitempty" yaml:"from_locations,omitempty" validate:"omitempty" ui:"label=From locations,group=From,order=55,help=Countries regions and autonomous systems of the source address"`
	ToZones        []Ref[Zone]   `json:"to_zones,omitempty" yaml:"to_zones,omitempty" validate:"max=32" ui:"label=To zones,widget=ref-picker,ref=zone,role=matches_to,group=To,order=60,fact=3,help=Empty is any zone; This firewall for traffic addressed to the firewall"`
	ToInterfaces   []ObjRef      `json:"to_interfaces,omitempty" yaml:"to_interfaces,omitempty" validate:"max=32" ui:"label=To interfaces,widget=ref-picker,ref=interface|wg_tunnel,role=leaves_on,group=To,order=65,help=Narrow the zones they belong to: traffic leaving on these interfaces"`
	ToAddresses    []Match       `json:"to_addresses,omitempty" yaml:"to_addresses,omitempty" validate:"max=64" ui:"label=To addresses,widget=match-picker,ref=alias|host|host_group,literals=address,role=matches_to,group=To,order=70,help=Hosts and groups and lists or typed addresses and networks; empty is any"`
	ToLocations    *Locations    `json:"to_locations,omitempty" yaml:"to_locations,omitempty" validate:"omitempty" ui:"label=To locations,group=To,order=75,help=Countries regions and autonomous systems of the destination address"`
	Protocol       string        `json:"protocol" yaml:"protocol" validate:"required,oneof=any tcp udp icmp icmpv6" ui:"label=Protocol,widget=select,group=Match,order=80"`
	Services       []Match       `json:"services,omitempty" yaml:"services,omitempty" validate:"max=64" ui:"label=Services,widget=match-picker,ref=service|service_group|alias,literals=port,role=matches_ports,group=Match,order=90,fact=4,help=Services and service groups or typed ports and ranges such as 8000-8100 with the rule's protocol"`
	States         []string      `json:"states,omitempty" yaml:"states,omitempty" validate:"max=4,dive,oneof=new established related invalid" ui:"label=Connection states,widget=multi-select,group=Options,order=100"`
	Tunnel         Ref[WGTunnel] `json:"tunnel,omitzero" yaml:"tunnel,omitempty" validate:"-" ui:"label=Only via tunnel,widget=ref-picker,ref=wg_tunnel,role=through,group=Options,order=110"`
	Log            bool          `json:"log,omitempty" yaml:"log,omitempty" validate:"-" ui:"label=Log matches,group=Options,order=120"`
	RateLimit      string        `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty" validate:"omitempty,ratelimit" ui:"label=Rate limit,group=Options,order=130,help=For example 10/second"`
	Mark           uint32        `json:"mark,omitempty" yaml:"mark,omitempty" validate:"-" ui:"label=Firewall mark,group=Options,order=140,help=Used by policy routing"`
	// EndsAt makes the rule temporary (ADR O7): it stops matching at this
	// time and stays in the model, marked Ended, until it is deleted or
	// extended.
	EndsAt   *time.Time `json:"ends_at,omitempty" yaml:"ends_at,omitempty" validate:"-" ui:"label=Ends,widget=datetime,group=Options,order=150,help=A temporary rule stops matching at this time and stays here marked Ended"`
	SynProxy bool       `json:"syn_proxy,omitempty" yaml:"syn_proxy,omitempty" validate:"-" ui:"label=SYN proxy,group=Options,order=145,help=The firewall completes the TCP handshake itself and connects to the server only for clients that complete it: against floods from spoofed addresses; for accept rules over tcp with destination addresses and ports; while a rule uses it the kernel no longer picks up TCP connections it did not see begin"`
	Owner    string     `json:"owner,omitempty" yaml:"owner,omitempty" validate:"max=128" ui:"label=Owner,widget=readonly,group=Options,order=150"`
	Tags     []string   `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=16,dive,objname" ui:"label=Purpose tags,widget=list,list=text,order=8,help=What the rule is for such as pci or backup; the rule table filters by them"`
	Ticket   string     `json:"ticket,omitempty" yaml:"ticket,omitempty" validate:"max=128" ui:"label=Ticket,order=9,help=The change request or ticket the rule answers"`
}

// Locations is one side's location match (ADR P3): countries, regions and
// autonomous systems, included or excluded.
type Locations struct {
	Mode      string           `json:"mode,omitempty" yaml:"mode,omitempty" validate:"omitempty,oneof=include exclude" ui:"label=Match,widget=select,order=10,help=include: only from or to these; exclude: not from or to these"`
	Countries []string         `json:"countries,omitempty" yaml:"countries,omitempty" validate:"max=256,dive,country" ui:"label=Countries,widget=list,list=text,order=20,help=ISO 3166-1 codes such as DE"`
	Regions   []Ref[GeoRegion] `json:"regions,omitempty" yaml:"regions,omitempty" validate:"max=32" ui:"label=Regions,widget=ref-picker,ref=geo_region,role=located_in,order=30"`
	ASNs      []string         `json:"asns,omitempty" yaml:"asns,omitempty" validate:"max=256,dive,asn" ui:"label=Networks (AS),widget=list,list=asn,order=40,help=Autonomous systems such as AS14061"`
}

// Empty reports a location match that matches everything.
func (l *Locations) Empty() bool {
	return l == nil || (len(l.Countries) == 0 && len(l.Regions) == 0 && len(l.ASNs) == 0)
}

// Exclude reports whether the locations are excluded rather than required.
func (l *Locations) Exclude() bool { return l != nil && l.Mode == "exclude" }

// ThisFirewall is the reserved zone reference for the firewall itself
// (ADR P2): usable on either side of a rule, never an object.
const ThisFirewall = "this-firewall"

// AnySignedIn is the reserved identity "Any signed-in user" of a rule's
// From block (ADR I3 in docs/design/identity), never an object.
const AnySignedIn = "any-signed-in"

// Chain names, as the kernel's hooks.
const (
	ChainInput   = "input"
	ChainForward = "forward"
	ChainOutput  = "output"
)

func hasFirewall(zs []Ref[Zone]) bool {
	for _, z := range zs {
		if z.ID == ThisFirewall {
			return true
		}
	}
	return false
}

// otherZones are a side's zones without This firewall; whether the side
// has any (an empty side is any zone).
func otherZones(zs []Ref[Zone]) (out []Ref[Zone], any bool) {
	for _, z := range zs {
		if z.ID != ThisFirewall {
			out = append(out, z)
		}
	}
	return out, len(zs) == 0 || len(out) > 0
}

// Chains are the kernel chains the rule is rendered into (ADR P4): To
// This firewall is input, From This firewall is output, anything else is
// forward; an empty side is any zone, This firewall not included.
func (r *FilterRule) Chains() []string {
	fromFW, toFW := hasFirewall(r.FromZones), hasFirewall(r.ToZones)
	_, fromOther := otherZones(r.FromZones)
	_, toOther := otherZones(r.ToZones)
	var out []string
	if toFW && fromOther {
		out = append(out, ChainInput)
	}
	if fromOther && toOther {
		out = append(out, ChainForward)
	}
	if fromFW && toOther {
		out = append(out, ChainOutput)
	}
	return out
}

// InChain reports whether the rule is rendered into chain.
func (r *FilterRule) InChain(chain string) bool {
	for _, c := range r.Chains() {
		if c == chain {
			return true
		}
	}
	return false
}

// ZonesIn are the zones each side matches in a chain, This firewall left
// out (it is the chain); empty is any zone. The kernel knows no input
// interface for output and no output interface for input.
func (r *FilterRule) ZonesIn(chain string) (from, to []Ref[Zone]) {
	if chain != ChainOutput {
		from, _ = otherZones(r.FromZones)
	}
	if chain != ChainInput {
		to, _ = otherZones(r.ToZones)
	}
	return from, to
}

// Direction is the rule's place in words: in (to the firewall), out (from
// it), forward (through it), or several of them joined by "+".
func (r *FilterRule) Direction() string {
	var out []string
	for _, c := range r.Chains() {
		out = append(out, map[string]string{ChainInput: "in", ChainForward: "forward", ChainOutput: "out"}[c])
	}
	return strings.Join(out, "+")
}

// DeprecatedRuleFields names the schema-3 fields a request body for a
// filter rule or a policy set instance uses (ADR P2: accepted for one
// release); the API says so in its answer.
func DeprecatedRuleFields(body []byte) []string {
	var o map[string]json.RawMessage
	if json.Unmarshal(body, &o) != nil {
		return nil
	}
	var out []string
	for _, f := range []string{"direction", "source_zone", "destination_zone", "source", "destination", "source_nets", "destination_nets", "ports", "port_aliases"} {
		if _, ok := o[f]; ok {
			out = append(out, f)
		}
	}
	return out
}

func (FilterRule) Kind() Kind { return KindFilterRule }

// UnmarshalJSON also reads the rule's older forms, which the API takes for
// one release and stored records of older schemas load as:
//   - schema 3 (ADR P2): direction, source_zone, destination_zone, source
//     and destination become the From and To blocks;
//   - schema 1: source_nets, destination_nets, ports and port_aliases.
//
// An input rule's destination zone and an output rule's source zone were
// never rendered; they are left out, so the kernel's rules stay the same.
func (r *FilterRule) UnmarshalJSON(b []byte) error {
	type plain FilterRule
	var aux struct {
		plain
		Direction       string    `json:"direction"`
		SourceZone      Ref[Zone] `json:"source_zone"`
		DestinationZone Ref[Zone] `json:"destination_zone"`
		Source          []Match   `json:"source"`
		Destination     []Match   `json:"destination"`
		SourceNets      []string  `json:"source_nets"`
		DestinationNets []string  `json:"destination_nets"`
		Ports           []string  `json:"ports"`
		PortAliases     []Match   `json:"port_aliases"`
	}
	// Strict like Decode: an unknown field is a typo, not data.
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&aux); err != nil {
		return err
	}
	*r = FilterRule(aux.plain)
	if aux.Direction != "" || aux.SourceZone.ID != "" || aux.DestinationZone.ID != "" {
		from, to := LegacyZones(aux.Direction, aux.SourceZone, aux.DestinationZone)
		if len(r.FromZones) == 0 {
			r.FromZones = from
		}
		if len(r.ToZones) == 0 {
			r.ToZones = to
		}
	}
	r.FromAddresses = append(append(r.FromAddresses, aux.Source...), LiteralMatches(aux.SourceNets...)...)
	r.ToAddresses = append(append(r.ToAddresses, aux.Destination...), LiteralMatches(aux.DestinationNets...)...)
	r.Services = append(append(r.Services, aux.PortAliases...), LiteralMatches(aux.Ports...)...)
	return nil
}

// LegacyZones turns a schema-3 direction and its two zones into From and
// To zones (ADR P2): in is To This firewall, out is From This firewall;
// the zone the old direction ignored is dropped.
func LegacyZones(direction string, src, dst Ref[Zone]) (from, to []Ref[Zone]) {
	one := func(z Ref[Zone]) []Ref[Zone] {
		if z.ID == "" {
			return nil
		}
		return []Ref[Zone]{z}
	}
	switch direction {
	case "in":
		return one(src), []Ref[Zone]{{ID: ThisFirewall}}
	case "out":
		return []Ref[Zone]{{ID: ThisFirewall}}, one(dst)
	}
	return one(src), one(dst)
}

// Rules checks the rule's sides (model.Validate). Whether an interface
// belongs to a chosen zone needs the model and is a consistency check.
func (r *FilterRule) Rules() []FieldError {
	out := checkMatches("from_addresses", r.FromAddresses, false)
	out = append(out, checkMatches("to_addresses", r.ToAddresses, false)...)
	out = append(out, checkMatches("services", r.Services, true)...)
	if r.SynProxy && r.Negates() {
		out = append(out, FieldError{Field: "syn_proxy", Rule: "negate", Message: "the SYN proxy needs the destinations named; it does not take \"not\" entries"})
	}
	if hasFirewall(r.FromZones) && hasFirewall(r.ToZones) {
		out = append(out, FieldError{Field: "to_zones", Rule: "this_firewall", Message: "This firewall can be on one side only"})
	}
	onlyFW := func(zs []Ref[Zone]) bool { o, _ := otherZones(zs); return hasFirewall(zs) && len(o) == 0 }
	if onlyFW(r.FromZones) && len(r.FromIdentities) > 0 {
		out = append(out, FieldError{Field: "from_identities", Rule: "this_firewall", Message: "traffic the firewall sends belongs to no user; leave Users and groups empty"})
	}
	if onlyFW(r.FromZones) && len(r.FromInterfaces) > 0 {
		out = append(out, FieldError{Field: "from_interfaces", Rule: "this_firewall", Message: "traffic the firewall sends arrives on no interface; leave From interfaces empty"})
	}
	if onlyFW(r.ToZones) && len(r.ToInterfaces) > 0 {
		out = append(out, FieldError{Field: "to_interfaces", Rule: "this_firewall", Message: "traffic to the firewall leaves on no interface; leave To interfaces empty"})
	}
	for _, side := range []struct {
		name string
		l    *Locations
	}{{"from_locations", r.FromLocations}, {"to_locations", r.ToLocations}} {
		if side.l != nil && side.l.Mode == "" && !side.l.Empty() {
			out = append(out, FieldError{Field: side.name + ".mode", Rule: "required", Message: "say include or exclude"})
		}
	}
	return out
}

// NATRule is a destination, source, masquerade or one-to-one translation.
type NATRule struct {
	Meta          `yaml:",inline"`
	Enabled       bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Sequence      int            `json:"sequence" yaml:"sequence" validate:"min=0,max=1000000" ui:"label=Order,order=10"`
	Type          string         `json:"type" yaml:"type" validate:"required,oneof=dnat snat masquerade one_to_one" ui:"label=Type,widget=select,order=20,fact=1"`
	Interface     Ref[Interface] `json:"interface,omitzero" yaml:"interface,omitempty" validate:"-" ui:"label=Interface,widget=ref-picker,ref=interface,role=translates_on,order=30,fact=2"`
	Zone          Ref[Zone]      `json:"zone,omitzero" yaml:"zone,omitempty" validate:"-" ui:"label=Zone,widget=ref-picker,ref=zone,role=translates_on,order=31"`
	Protocol      string         `json:"protocol" yaml:"protocol" validate:"required,oneof=any tcp udp" ui:"label=Protocol,widget=select,order=40"`
	SourceNets    []string       `json:"source_nets,omitempty" yaml:"source_nets,omitempty" validate:"max=64,dive,cidr_or_ip" ui:"label=Source networks,widget=list,list=address,order=50"`
	Destination   string         `json:"destination,omitempty" yaml:"destination,omitempty" validate:"omitempty,cidr_or_ip" ui:"label=Original destination,order=60,fact=3"`
	Port          string         `json:"port,omitempty" yaml:"port,omitempty" validate:"omitempty,portrange" ui:"label=Original port,order=70"`
	TranslateTo   string         `json:"translate_to,omitempty" yaml:"translate_to,omitempty" validate:"required_unless=Type masquerade,omitempty,cidr_or_ip" ui:"label=Translate to,order=80,fact=4"`
	TranslatePort string         `json:"translate_port,omitempty" yaml:"translate_port,omitempty" validate:"omitempty,portrange" ui:"label=Translated port,order=90"`
	Reflection    bool           `json:"reflection,omitempty" yaml:"reflection,omitempty" validate:"-" ui:"label=NAT reflection,order=100,help=Make the forward reachable from inside"`
}

func (NATRule) Kind() Kind { return KindNATRule }

// Gateway is a next hop that can be monitored and grouped for multi-WAN.
type Gateway struct {
	Meta      `yaml:",inline"`
	Enabled   bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interface Ref[Interface] `json:"interface" yaml:"interface" validate:"required" ui:"label=Interface,widget=ref-picker,ref=interface,role=reached_on,order=10,fact=2"`
	Address   string         `json:"address" yaml:"address" validate:"required,ip" ui:"label=Address,order=20,fact=1"`
	VRF       Ref[VRF]       `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=30"`
	Monitor   string         `json:"monitor,omitempty" yaml:"monitor,omitempty" validate:"omitempty,ip" ui:"label=Monitor address,order=40,help=Probed to decide whether the gateway is up"`
	Group     string         `json:"group,omitempty" yaml:"group,omitempty" validate:"omitempty,objname" ui:"label=Gateway group,order=50"`
	Priority  int            `json:"priority,omitempty" yaml:"priority,omitempty" validate:"min=0,max=255" ui:"label=Tier,order=60,help=Lower tiers are preferred; equal tiers balance"`
	Weight    int            `json:"weight,omitempty" yaml:"weight,omitempty" validate:"min=0,max=255" ui:"label=Weight,order=70"`
}

func (Gateway) Kind() Kind { return KindGateway }

// Route is a static route.
type Route struct {
	Meta         `yaml:",inline"`
	Enabled      bool         `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Destination  string       `json:"destination" yaml:"destination" validate:"required,cidr" ui:"label=Destination,order=10,fact=1"`
	Gateway      Ref[Gateway] `json:"gateway,omitzero" yaml:"gateway,omitempty" validate:"required_without=GatewayGroup" ui:"label=Gateway,widget=ref-picker,ref=gateway,role=routes_via,order=20,fact=2"`
	GatewayGroup string       `json:"gateway_group,omitempty" yaml:"gateway_group,omitempty" validate:"omitempty,objname,excluded_with=Gateway" ui:"label=Gateway group,order=25,help=Use the healthy gateways of this group instead of one gateway; the lowest tier wins and equal tiers share the load"`
	VRF          Ref[VRF]     `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=30"`
	Metric       int          `json:"metric,omitempty" yaml:"metric,omitempty" validate:"min=0,max=65535" ui:"label=Metric,order=40"`
}

func (Route) Kind() Kind { return KindRoute }

// BGPNeighbor is one BGP session.
type BGPNeighbor struct {
	Meta              `yaml:",inline"`
	Enabled           bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	LocalAS           uint32          `json:"local_as" yaml:"local_as" validate:"required,min=1" ui:"label=Local AS,order=10"`
	RemoteAS          uint32          `json:"remote_as" yaml:"remote_as" validate:"required,min=1" ui:"label=Remote AS,order=20"`
	Address           string          `json:"address" yaml:"address" validate:"required,ip" ui:"label=Neighbor address,order=30"`
	VRF               Ref[VRF]        `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=40"`
	UpdateSource      Ref[Interface]  `json:"update_source,omitzero" yaml:"update_source,omitempty" validate:"-" ui:"label=Update source,widget=ref-picker,ref=interface,role=speaks_from,order=50"`
	BFD               bool            `json:"bfd,omitempty" yaml:"bfd,omitempty" validate:"-" ui:"label=BFD,order=60"`
	RRClient          bool            `json:"rr_client,omitempty" yaml:"rr_client,omitempty" validate:"-" ui:"label=Route reflector client,order=70"`
	PrefixListIn      []string        `json:"prefix_list_in,omitempty" yaml:"prefix_list_in,omitempty" validate:"max=256,dive,cidr" ui:"label=Accepted prefixes,widget=list,list=address,order=80"`
	PrefixListOut     []string        `json:"prefix_list_out,omitempty" yaml:"prefix_list_out,omitempty" validate:"max=256,dive,cidr" ui:"label=Announced prefixes,widget=list,list=address,order=90"`
	Announce          []string        `json:"announce,omitempty" yaml:"announce,omitempty" validate:"max=256,dive,cidr" ui:"label=Networks to originate,widget=list,list=address,order=95,help=Announced by this router when they are in its routing table"`
	Communities       []string        `json:"communities,omitempty" yaml:"communities,omitempty" validate:"max=32,dive,community" ui:"label=Communities,widget=list,list=text,order=100"`
	SessionCredential Ref[Credential] `json:"session_credential,omitzero" yaml:"session_credential,omitempty" validate:"-" ui:"label=Session password,widget=ref-picker,ref=credential,role=authenticates_with,order=110"`
	SessionSecret     string          `json:"session_secret,omitempty" yaml:"session_secret,omitempty" validate:"max=80" ui:"label=Session password (moved),widget=readonly,order=1109,help=Kept in a credential now; see Session password" secret:"true"`
	HoldTimeSecond    int             `json:"hold_time_seconds,omitempty" yaml:"hold_time_seconds,omitempty" validate:"omitempty,min=3,max=65535" ui:"label=Hold time (s),order=120"`
}

func (BGPNeighbor) Kind() Kind { return KindBGPNeighbor }

// OSPFArea is an OSPFv2/v3 area and the interfaces in it.
type OSPFArea struct {
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Area       string           `json:"area" yaml:"area" validate:"required,ospfarea" ui:"label=Area ID,order=10,help=Dotted quad or number"`
	Interfaces []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=64" ui:"label=Interfaces,widget=ref-picker,ref=interface,role=runs_on,order=20"`
	VRF        Ref[VRF]         `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=30"`
	Stub       bool             `json:"stub,omitempty" yaml:"stub,omitempty" validate:"-" ui:"label=Stub area,order=40"`
	IPv6       bool             `json:"ipv6,omitempty" yaml:"ipv6,omitempty" validate:"-" ui:"label=OSPFv3,order=50"`
}

func (OSPFArea) Kind() Kind { return KindOSPFArea }

// VRF is a routing instance.
type VRF struct {
	Meta  `yaml:",inline"`
	Table uint32 `json:"table" yaml:"table" validate:"required,min=1,max=4294967294" ui:"label=Routing table,order=10"`
	// MeshSlot stretches the VRF across the fabric: every pair of sites
	// that both have it gets tunnels of its own for it.
	MeshSlot int      `json:"mesh_slot,omitempty" yaml:"mesh_slot,omitempty" validate:"min=0,max=3" ui:"label=Fabric slot,order=20,help=1 to 3 stretches the VRF across sites over tunnels of its own; 0 keeps it local"`
	Networks []string `json:"networks,omitempty" yaml:"networks,omitempty" validate:"max=64,dive,cidr" ui:"label=Networks announced into the fabric,widget=list,list=address,order=30,help=Usually set per site through an override"`
}

func (VRF) Kind() Kind { return KindVRF }

// WGTunnel is one WireGuard device. Its private key is never part of the
// model; KeyRef names the entry in the node's secret store.
type WGTunnel struct {
	Meta         `yaml:",inline"`
	Enabled      bool      `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Device       string    `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,fact=1"`
	Mode         string    `json:"mode" yaml:"mode" validate:"required,oneof=road_warrior site_to_site" ui:"label=Mode,widget=select,order=20"`
	ListenPort   int       `json:"listen_port" yaml:"listen_port" validate:"required,min=1,max=65535" ui:"label=Listen port,order=30,fact=2"`
	Addresses    []string  `json:"addresses" yaml:"addresses" validate:"required,min=1,max=8,dive,cidr" ui:"label=Tunnel addresses,widget=list,list=address,order=40,fact=3"`
	PublicKey    string    `json:"public_key" yaml:"public_key" validate:"required,wgkey" ui:"label=Public key,order=50"`
	KeyRef       string    `json:"key_ref,omitempty" yaml:"key_ref,omitempty" validate:"omitempty,objname" ui:"label=Private key entry,widget=readonly,order=60" secret:"true"`
	Zone         Ref[Zone] `json:"zone" yaml:"zone" validate:"required" ui:"label=Zone,widget=ref-picker,ref=zone,role=in_zone,order=70"`
	MTU          int       `json:"mtu,omitempty" yaml:"mtu,omitempty" validate:"omitempty,min=1280,max=9000" ui:"label=MTU,order=80"`
	DNS          []string  `json:"dns,omitempty" yaml:"dns,omitempty" validate:"max=4,dive,ip" ui:"label=DNS servers pushed to clients,widget=list,list=address,ordered=yes,order=90"`
	Endpoint     string    `json:"endpoint,omitempty" yaml:"endpoint,omitempty" validate:"omitempty,hostport" ui:"label=Public endpoint,order=95,help=host:port that clients connect to; written into client configurations"`
	ClientRoutes []string  `json:"client_routes,omitempty" yaml:"client_routes,omitempty" validate:"max=64,dive,cidr" ui:"label=Networks reachable through the tunnel,widget=list,list=address,order=96,help=Pushed to split-tunnel clients; full-tunnel clients route everything"`
}

func (WGTunnel) Kind() Kind { return KindWGTunnel }

// WGPeer is one peer of a tunnel, optionally bound to an identity.
type WGPeer struct {
	Meta         `yaml:",inline"`
	Enabled      bool          `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Tunnel       Ref[WGTunnel] `json:"tunnel" yaml:"tunnel" validate:"required" ui:"label=Tunnel,widget=ref-picker,ref=wg_tunnel,role=belongs_to,order=10,fact=1"`
	PublicKey    string        `json:"public_key" yaml:"public_key" validate:"required,wgkey" ui:"label=Public key,order=20"`
	PresharedRef string        `json:"preshared_ref,omitempty" yaml:"preshared_ref,omitempty" validate:"omitempty,objname" ui:"label=Preshared key entry,widget=readonly,order=30" secret:"true"`
	AllowedIPs   []string      `json:"allowed_ips" yaml:"allowed_ips" validate:"required,min=1,max=64,dive,cidr" ui:"label=Allowed IPs,widget=list,list=address,order=40,fact=2"`
	Endpoint     string        `json:"endpoint,omitempty" yaml:"endpoint,omitempty" validate:"omitempty,hostport" ui:"label=Endpoint,order=50,fact=3"`
	Keepalive    int           `json:"keepalive,omitempty" yaml:"keepalive,omitempty" validate:"min=0,max=65535" ui:"label=Persistent keepalive (s),order=60"`
	FullTunnel   bool          `json:"full_tunnel,omitempty" yaml:"full_tunnel,omitempty" validate:"-" ui:"label=Full tunnel,order=70"`
	User         Ref[User]     `json:"user,omitzero" yaml:"user,omitempty" validate:"-" ui:"label=User,widget=ref-picker,ref=user,role=belongs_to,group=Identity,order=80,fact=4"`
	Groups       []Ref[Group]  `json:"groups,omitempty" yaml:"groups,omitempty" validate:"max=64" ui:"label=Groups,widget=ref-picker,ref=group,role=member_of,group=Identity,order=90"`
	ExpiresAt    *time.Time    `json:"expires_at,omitempty" yaml:"expires_at,omitempty" validate:"-" ui:"label=Expires,widget=datetime,order=100"`
}

func (WGPeer) Kind() Kind { return KindWGPeer }

// User is an identity known to the appliance. Credentials are not stored
// here: local accounts authenticate through the host, others through OIDC.
type User struct {
	Meta     `yaml:",inline"`
	Username string       `json:"username" yaml:"username" validate:"required,objname" ui:"label=Username,order=10"`
	Email    string       `json:"email,omitempty" yaml:"email,omitempty" validate:"omitempty,email" ui:"label=Email,order=20"`
	Source   string       `json:"source" yaml:"source" validate:"required,oneof=local host oidc ldap radius tacacs saml" ui:"label=Identity source,widget=select,order=30,help=local: a password (and code) kept by Testudo on every member; host: the host's PAM stack; oidc and saml: the identity provider; ldap and radius and tacacs: a directory"`
	Subject  string       `json:"subject,omitempty" yaml:"subject,omitempty" validate:"max=255" ui:"label=OIDC subject,widget=readonly,order=40"`
	Groups   []Ref[Group] `json:"groups,omitempty" yaml:"groups,omitempty" validate:"max=64" ui:"label=Groups,widget=ref-picker,ref=group,role=member_of,order=50"`
	Roles    []Ref[Role]  `json:"roles,omitempty" yaml:"roles,omitempty" validate:"max=16" ui:"label=Roles,widget=ref-picker,ref=role,role=has_role,order=60"`
	Disabled bool         `json:"disabled,omitempty" yaml:"disabled,omitempty" validate:"-" ui:"label=Disabled,order=70"`
	// Remote marks a user a single sign-on wrote at their first sign-in
	// (ADR I1 in docs/design/identity): rules and access policies can name
	// them before they are online; without a role they get no console.
	Remote bool `json:"remote,omitempty" yaml:"remote,omitempty" validate:"-" ui:"label=Remote user,widget=readonly,order=75,help=Registered through single sign-on"`
	// MappedGroups are the groups the user's last sign-in mapped from its
	// claims (ADR I2), replaced at every sign-in; MappedAt is when.
	MappedGroups []Ref[Group] `json:"mapped_groups,omitempty" yaml:"mapped_groups,omitempty" validate:"max=128" ui:"label=Mapped groups,widget=ref-picker,ref=group,role=member_of,order=80,help=From the group mapping at the last sign-in; replaced at the next one"`
	MappedAt     *time.Time   `json:"mapped_at,omitempty" yaml:"mapped_at,omitempty" validate:"-" ui:"label=Mapped at,widget=readonly,order=85"`
	LastSignIn   *time.Time   `json:"last_sign_in,omitempty" yaml:"last_sign_in,omitempty" validate:"-" ui:"label=Last sign-in,widget=readonly,order=90"`
}

func (User) Kind() Kind { return KindUser }

// Group is a group of users: given by the model, mapped from an identity
// provider's group (a claim value), and nested in other groups (ADR I2 in
// docs/design/identity). Its roles apply to its members.
type Group struct {
	Meta     `yaml:",inline"`
	Mappings []GroupMapping `json:"mappings,omitempty" yaml:"mappings,omitempty" validate:"max=32,dive" ui:"label=Mapped from,order=10,help=The identity providers' groups whose members are in this group"`
	MemberOf []Ref[Group]   `json:"member_of,omitempty" yaml:"member_of,omitempty" validate:"max=32" ui:"label=Member of,widget=ref-picker,ref=group,role=member_of,order=15,help=Groups this group is in: its members are theirs too"`
	Roles    []Ref[Role]    `json:"roles,omitempty" yaml:"roles,omitempty" validate:"max=16" ui:"label=Roles,widget=ref-picker,ref=role,role=has_role,order=20"`
}

// GroupMapping is one identity provider's group a group stands for: the
// value a sign-in reports (a groups claim, an LDAP or RADIUS group).
type GroupMapping struct {
	Source string `json:"source,omitempty" yaml:"source,omitempty" validate:"omitempty,oneof=oidc saml ldap radius tacacs portal" ui:"label=From,widget=select,order=1,help=Empty: any identity provider"`
	Value  string `json:"value" yaml:"value" validate:"required,max=255" ui:"label=Claim value,order=2,help=As the provider reports it: a name or an object ID"`
	Label  string `json:"label,omitempty" yaml:"label,omitempty" validate:"max=128" ui:"label=Label,order=3,help=What the value is called there (an Entra ID group's name)"`
}

func (Group) Kind() Kind { return KindGroup }

// Maps reports whether a value a sign-in of source reported maps to the
// group. An empty source on either side is any.
func (g *Group) Maps(source, value string) bool {
	for _, m := range g.Mappings {
		if (m.Source == "" || source == "" || m.Source == source) && strings.EqualFold(m.Value, value) {
			return true
		}
	}
	return false
}

// UnmarshalJSON also reads a group of schema 4, which had one claim value
// for any provider (ADR I2), for one release.
func (g *Group) UnmarshalJSON(b []byte) error {
	type plain Group
	var aux struct {
		plain
		Claim string `json:"claim"`
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&aux); err != nil {
		return err
	}
	*g = Group(aux.plain)
	if aux.Claim != "" && !g.Maps("", aux.Claim) {
		g.Mappings = append([]GroupMapping{{Value: aux.Claim}}, g.Mappings...)
	}
	return nil
}

// Role is a named set of permissions of the form "<area>:<read|write>".
type Role struct {
	Meta        `yaml:",inline"`
	Permissions []string `json:"permissions" yaml:"permissions" validate:"required,min=1,max=64,dive,permission" ui:"label=Permissions,widget=multi-select,order=10"`
}

func (Role) Kind() Kind { return KindRole }

// Certificate is a TLS certificate. The private key is not part of the
// model; KeyRef names the entry in the node's secret store.
type Certificate struct {
	Meta      `yaml:",inline"`
	Source    string   `json:"source" yaml:"source" validate:"required,oneof=acme import internal_ca" ui:"label=Source,widget=select,order=10,help=acme: Let's Encrypt obtains and renews it. internal_ca: issued by this appliance's local authority. import: issued elsewhere"`
	Domains   []string `json:"domains" yaml:"domains" validate:"required,min=1,max=100,dive,fqdn_or_wildcard" ui:"label=Domains,widget=list,list=domain,order=20"`
	Challenge string   `json:"challenge,omitempty" yaml:"challenge,omitempty" validate:"required_if=Source acme,omitempty,oneof=http-01 tls-alpn-01 dns-01" ui:"label=Let's Encrypt challenge,widget=select,order=30"`
	Email     string   `json:"email,omitempty" yaml:"email,omitempty" validate:"required_if=Source acme,omitempty,email" ui:"label=Let's Encrypt account email,order=32"`
	Staging   bool     `json:"staging,omitempty" yaml:"staging,omitempty" validate:"-" ui:"label=Use the Let's Encrypt staging environment,order=33,help=For trying a setup out: no rate limits and certificates browsers do not trust"`
	// Another ACME server than Let's Encrypt: a company's internal CA
	// (step-ca and the like) or a test server. Its account and keys are
	// kept apart from Let's Encrypt's.
	ACMEDirectory string     `json:"acme_directory,omitempty" yaml:"acme_directory,omitempty" validate:"omitempty,url,startswith=https://,max=512" ui:"label=ACME directory,order=35,help=Empty is Let's Encrypt; another ACME server's directory URL such as https://ca.example/acme/directory"`
	ACMECA        string     `json:"acme_ca,omitempty" yaml:"acme_ca,omitempty" validate:"omitempty,max=65536" ui:"label=ACME server's authority (PEM),widget=textarea,order=36,help=What that server's own certificate is checked against; empty takes the system's"`
	DNSProvider   string     `json:"dns_provider,omitempty" yaml:"dns_provider,omitempty" validate:"required_if=Challenge dns-01,omitempty,objname" ui:"label=DNS provider,order=34,help=Provider code for the DNS-01 challenge; its credentials come from the proxy's environment"`
	ChainPEM      string     `json:"chain_pem,omitempty" yaml:"chain_pem,omitempty" validate:"required_if=Source import,max=65536" ui:"label=Certificate chain (PEM),widget=textarea,order=40"`
	KeyRef        string     `json:"key_ref,omitempty" yaml:"key_ref,omitempty" validate:"omitempty,objname" ui:"label=Private key entry,widget=readonly,order=50" secret:"true"`
	NotAfter      *time.Time `json:"not_after,omitempty" yaml:"not_after,omitempty" validate:"-" ui:"label=Expires,widget=readonly,order=60"`
}

func (Certificate) Kind() Kind { return KindCertificate }

// LBBackend is one server in a pool.
type LBBackend struct {
	Address string    `json:"address" yaml:"address" validate:"required,hostport" ui:"label=Address,order=10,help=host:port"`
	Weight  int       `json:"weight,omitempty" yaml:"weight,omitempty" validate:"min=0,max=1000" ui:"label=Weight,order=20"`
	Drain   bool      `json:"drain,omitempty" yaml:"drain,omitempty" validate:"-" ui:"label=Drain,order=30,help=Finish existing sessions and accept no new ones"`
	Site    Ref[Site] `json:"site,omitzero" yaml:"site,omitempty" validate:"-" ui:"label=Site,widget=ref-picker,ref=site,role=belongs_to,order=40"`
}

// LBHealthCheck is the active health check of a pool.
type LBHealthCheck struct {
	Type     string `json:"type" yaml:"type" validate:"required,oneof=none tcp http" ui:"label=Type,widget=select,order=10"`
	Path     string `json:"path,omitempty" yaml:"path,omitempty" validate:"required_if=Type http,omitempty,startswith=/" ui:"label=Path,order=20"`
	Interval string `json:"interval,omitempty" yaml:"interval,omitempty" validate:"omitempty,duration" ui:"label=Interval,order=30"`
	Timeout  string `json:"timeout,omitempty" yaml:"timeout,omitempty" validate:"omitempty,duration" ui:"label=Timeout,order=40"`
}

// LBBackendPool is a set of backends with a balancing policy.
type LBBackendPool struct {
	Meta          `yaml:",inline"`
	Algorithm     string        `json:"algorithm" yaml:"algorithm" validate:"required,oneof=weighted_round_robin least_connections" ui:"label=Algorithm,widget=select,order=10"`
	Backends      []LBBackend   `json:"backends,omitempty" yaml:"backends,omitempty" validate:"max=256,dive" ui:"label=Backends,widget=table,order=20"`
	HealthCheck   LBHealthCheck `json:"health_check" yaml:"health_check" validate:"required" ui:"label=Health check,widget=group,order=30"`
	Sticky        bool          `json:"sticky,omitempty" yaml:"sticky,omitempty" validate:"-" ui:"label=Sticky sessions (cookie),order=40"`
	ProxyProtocol string        `json:"proxy_protocol,omitempty" yaml:"proxy_protocol,omitempty" validate:"omitempty,oneof=v1 v2" ui:"label=PROXY protocol,widget=select,order=50"`
}

func (LBBackendPool) Kind() Kind { return KindLBBackendPool }

// LBService is a listener.
type LBService struct {
	Meta        `yaml:",inline"`
	Enabled     bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Zone        Ref[Zone]          `json:"zone" yaml:"zone" validate:"required" ui:"label=Listen zone,widget=ref-picker,ref=zone,role=in_zone,order=10"`
	Address     string             `json:"address,omitempty" yaml:"address,omitempty" validate:"omitempty,ip" ui:"label=Listen address,order=20,help=Empty means every address in the zone"`
	Port        int                `json:"port" yaml:"port" validate:"required,min=1,max=65535" ui:"label=Port,order=30"`
	Protocol    string             `json:"protocol" yaml:"protocol" validate:"required,oneof=http https tcp udp" ui:"label=Protocol,widget=select,order=40"`
	Mode        string             `json:"mode" yaml:"mode" validate:"required,oneof=proxy kernel" ui:"label=Mode,widget=select,order=50,help=kernel balances in the packet filter for high throughput"`
	DefaultPool Ref[LBBackendPool] `json:"default_pool,omitzero" yaml:"default_pool,omitempty" validate:"-" ui:"label=Fallback pool,widget=ref-picker,ref=lb_backend_pool,role=forwards_to,order=60"`
	VRF         Ref[VRF]           `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=70"`
}

func (LBService) Kind() Kind { return KindLBService }

// LBRouter selects a pool for traffic arriving on a service.
type LBRouter struct {
	Meta          `yaml:",inline"`
	Enabled       bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Service       Ref[LBService]     `json:"service" yaml:"service" validate:"required" ui:"label=Service,widget=ref-picker,ref=lb_service,role=routes_for,order=10"`
	Priority      int                `json:"priority,omitempty" yaml:"priority,omitempty" validate:"min=0,max=100000" ui:"label=Priority,order=20"`
	Hosts         []string           `json:"hosts,omitempty" yaml:"hosts,omitempty" validate:"max=100,dive,fqdn_or_wildcard" ui:"label=Host names,widget=list,list=domain,group=Match,order=30"`
	PathPrefix    string             `json:"path_prefix,omitempty" yaml:"path_prefix,omitempty" validate:"omitempty,startswith=/" ui:"label=Path prefix,group=Match,order=40"`
	SNI           []string           `json:"sni,omitempty" yaml:"sni,omitempty" validate:"max=100,dive,fqdn_or_wildcard" ui:"label=SNI names,widget=list,list=domain,group=Match,order=50"`
	TLS           string             `json:"tls" yaml:"tls" validate:"required,oneof=none terminate passthrough" ui:"label=TLS,widget=select,order=60"`
	Certificate   Ref[Certificate]   `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"required_if=TLS terminate" ui:"label=Certificate,widget=ref-picker,ref=certificate,role=signs_with,order=70"`
	Pool          Ref[LBBackendPool] `json:"pool" yaml:"pool" validate:"required" ui:"label=Pool,widget=ref-picker,ref=lb_backend_pool,role=forwards_to,order=80"`
	Middlewares   []Ref[Middleware]  `json:"middlewares,omitempty" yaml:"middlewares,omitempty" validate:"max=16" ui:"label=Middlewares,widget=ref-picker,ref=middleware,role=uses,order=90"`
	RequireGroups []Ref[Group]       `json:"require_groups,omitempty" yaml:"require_groups,omitempty" validate:"max=64" ui:"label=Require login and one of,widget=ref-picker,ref=group,role=admits,group=Identity,order=100"`
}

func (LBRouter) Kind() Kind { return KindLBRouter }

// Middleware is a reusable request-processing step.
type Middleware struct {
	Meta     `yaml:",inline"`
	Type     string            `json:"type" yaml:"type" validate:"required,oneof=headers rate_limit ip_allow_list retry circuit_breaker compress forward_auth redirect" ui:"label=Type,widget=select,order=10"`
	Settings map[string]string `json:"settings,omitempty" yaml:"settings,omitempty" validate:"max=64,dive,keys,objname,endkeys,max=1024" ui:"label=Settings,widget=key-value,order=20"`
}

func (Middleware) Kind() Kind { return KindMiddleware }

// Site is one location of the cluster.
type Site struct {
	Meta         `yaml:",inline"`
	Location     string           `json:"location,omitempty" yaml:"location,omitempty" validate:"max=128" ui:"label=Location,order=10"`
	Voter        Ref[ClusterNode] `json:"voter,omitzero" yaml:"voter,omitempty" validate:"-" ui:"label=Voting node,widget=ref-picker,ref=cluster_node,role=decided_by,order=20"`
	Witness      bool             `json:"witness,omitempty" yaml:"witness,omitempty" validate:"-" ui:"label=Witness only,order=30,help=Votes but carries no traffic"`
	MeshEndpoint string           `json:"mesh_endpoint,omitempty" yaml:"mesh_endpoint,omitempty" validate:"omitempty,hostport" ui:"label=Mesh endpoint,order=40"`
	ASN          uint32           `json:"asn,omitempty" yaml:"asn,omitempty" validate:"-" ui:"label=AS number,order=50,help=Empty uses the fabric's; sites with the same number talk iBGP"`
	Networks     []string         `json:"networks,omitempty" yaml:"networks,omitempty" validate:"max=64,dive,cidr" ui:"label=Networks announced into the fabric,widget=list,list=address,order=60"`
	Hub          bool             `json:"hub,omitempty" yaml:"hub,omitempty" validate:"-" ui:"label=Hub,order=70,help=In a hub-and-spoke fabric spokes connect to hubs only"`
}

func (Site) Kind() Kind { return KindSite }

// ClusterNode is one appliance.
type ClusterNode struct {
	Meta         `yaml:",inline"`
	Site         Ref[Site] `json:"site" yaml:"site" validate:"required" ui:"label=Site,widget=ref-picker,ref=site,role=belongs_to,order=10"`
	Hostname     string    `json:"hostname" yaml:"hostname" validate:"required,hostname_rfc1123" ui:"label=Hostname,order=20"`
	Address      string    `json:"address" yaml:"address" validate:"required,ip" ui:"label=Cluster address,order=30,help=Address on the site mesh"`
	RouterID     string    `json:"router_id,omitempty" yaml:"router_id,omitempty" validate:"omitempty,ipv4" ui:"label=Router ID,order=35,help=For BGP and OSPF; defaults to the cluster address when that is IPv4"`
	VRRPPriority int       `json:"vrrp_priority,omitempty" yaml:"vrrp_priority,omitempty" validate:"min=0,max=254" ui:"label=VRRP priority,order=40"`
	// The node's place in the fabric. The public key is filled in by the
	// node itself; its private key never leaves it.
	SyncAddress   string   `json:"sync_address,omitempty" yaml:"sync_address,omitempty" validate:"omitempty,ip" ui:"label=Address on the HA sync link,group=HA,order=45,help=Where the partner node sends connection state"`
	MeshIndex     int      `json:"mesh_index,omitempty" yaml:"mesh_index,omitempty" validate:"min=0,max=31" ui:"label=Fabric index,group=Fabric,order=50,help=1 to 31 and unique; decides the tunnel addresses and ports of the node"`
	MeshPublicKey string   `json:"mesh_public_key,omitempty" yaml:"mesh_public_key,omitempty" validate:"omitempty,wgkey" ui:"label=Fabric public key,widget=readonly,group=Fabric,order=60"`
	Uplinks       []Uplink `json:"uplinks,omitempty" yaml:"uplinks,omitempty" validate:"max=4,dive" ui:"label=Uplinks,widget=table,group=Fabric,order=70"`
}

// Uplink is one way out of a node that the fabric builds tunnels over.
// Tunnels connect uplinks of the same color: the internet to the internet,
// the MPLS line to the MPLS line.
type Uplink struct {
	Color    string `json:"color" yaml:"color" validate:"required,objname" ui:"label=Color,order=10,help=One of the fabric's colors"`
	Endpoint string `json:"endpoint" yaml:"endpoint" validate:"required,max=253" ui:"label=Address the other sites reach,order=20,help=IP address or host name; the port follows from the fabric"`
}

func (ClusterNode) Kind() Kind { return KindClusterNode }

// FirewallPolicy holds the packet filter's defaults: whether unmatched
// traffic is dropped and which baseline traffic is always let through so the
// operator cannot be locked out.
type FirewallPolicy struct {
	Meta             `yaml:",inline"`
	DefaultDeny      bool     `json:"default_deny" yaml:"default_deny" validate:"-" ui:"label=Drop unmatched traffic,order=10"`
	AllowEstablished bool     `json:"allow_established" yaml:"allow_established" validate:"-" ui:"label=Allow established and related,group=Baseline,order=20"`
	DropInvalid      bool     `json:"drop_invalid" yaml:"drop_invalid" validate:"-" ui:"label=Drop invalid state,group=Baseline,order=30"`
	AllowLoopback    bool     `json:"allow_loopback" yaml:"allow_loopback" validate:"-" ui:"label=Allow loopback,group=Baseline,order=40"`
	AllowICMP        bool     `json:"allow_icmp" yaml:"allow_icmp" validate:"-" ui:"label=Allow ICMP and ICMPv6,group=Baseline,order=50"`
	AllowTCPPorts    []string `json:"allow_tcp_ports,omitempty" yaml:"allow_tcp_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=Always-open TCP ports,widget=list,list=port-range,group=Baseline,order=60,help=Management access such as SSH and the web UI"`
	AllowUDPPorts    []string `json:"allow_udp_ports,omitempty" yaml:"allow_udp_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=Always-open UDP ports,widget=list,list=port-range,group=Baseline,order=70"`
	TCPEstablished   string   `json:"tcp_established_timeout,omitempty" yaml:"tcp_established_timeout,omitempty" validate:"omitempty,duration" ui:"label=Idle timeout for established TCP,group=Connection tracking,order=74,help=Kernel default is 5 days; for example 2h"`
	UDPTimeout       string   `json:"udp_timeout,omitempty" yaml:"udp_timeout,omitempty" validate:"omitempty,duration" ui:"label=Idle timeout for UDP streams,group=Connection tracking,order=75,help=Kernel default is 2 minutes"`
	SynFloodGuard    bool     `json:"syn_flood_guard,omitempty" yaml:"syn_flood_guard,omitempty" validate:"-" ui:"label=SYN flood guard,group=Hardening,order=80"`
	LogDrops         bool     `json:"log_drops,omitempty" yaml:"log_drops,omitempty" validate:"-" ui:"label=Log dropped packets,group=Logging,order=90"`
	LogPrefix        string   `json:"log_prefix,omitempty" yaml:"log_prefix,omitempty" validate:"max=32" ui:"label=Log prefix,group=Logging,order=100"`
	FlowOffload      bool     `json:"flow_offload,omitempty" yaml:"flow_offload,omitempty" validate:"-" ui:"label=Offload established flows,group=Performance,order=110,help=Established TCP and UDP connections take the kernel's fast path and skip the rules; traffic the IPS inspects stays out"`
	HardwareOffload  bool     `json:"hardware_offload,omitempty" yaml:"hardware_offload,omitempty" validate:"-" ui:"label=Offload to the network cards,group=Performance,order=120,help=Only with cards that support it; the ruleset does not load otherwise"`
}

func (FirewallPolicy) Kind() Kind { return KindFirewallPolicy }

// AccessResource is something a just-in-time grant can open: a network
// target, optionally reached through a brokered ssh or rdp session.
type AccessResource struct {
	Meta      `yaml:",inline"`
	Type      string `json:"type" yaml:"type" validate:"required,oneof=network ssh rdp" ui:"label=Type,widget=select,order=10"`
	Target    string `json:"target" yaml:"target" validate:"required,cidr_or_ip" ui:"label=Target,order=20,help=Address or network"`
	Protocol  string `json:"protocol" yaml:"protocol" validate:"required,oneof=any tcp udp" ui:"label=Protocol,widget=select,order=30"`
	Ports     string `json:"ports,omitempty" yaml:"ports,omitempty" validate:"omitempty,portrange" ui:"label=Ports,order=40"`
	Login     string `json:"login,omitempty" yaml:"login,omitempty" validate:"max=64" ui:"label=Login name,order=50"`
	BrokerRef string `json:"broker_ref,omitempty" yaml:"broker_ref,omitempty" validate:"max=128" ui:"label=Broker connection,order=60,help=The broker holds the credentials; none are stored here"`
}

func (AccessResource) Kind() Kind { return KindAccessResource }

// AccessPolicy says who may request access to a resource and under which
// conditions.
type AccessPolicy struct {
	Meta             `yaml:",inline"`
	Resource         Ref[AccessResource] `json:"resource" yaml:"resource" validate:"required" ui:"label=Resource,widget=ref-picker,ref=access_resource,role=gives_access,order=10"`
	Users            []Ref[User]         `json:"users,omitempty" yaml:"users,omitempty" validate:"max=256" ui:"label=Users,widget=ref-picker,ref=user,role=lets_in,order=20"`
	Groups           []Ref[Group]        `json:"groups,omitempty" yaml:"groups,omitempty" validate:"max=64" ui:"label=Groups,widget=ref-picker,ref=group,role=lets_in,order=30"`
	Everyone         bool                `json:"everyone,omitempty" yaml:"everyone,omitempty" validate:"-" ui:"label=Every authenticated user,order=40"`
	MaxDuration      string              `json:"max_duration" yaml:"max_duration" validate:"required,duration" ui:"label=Longest grant,order=50,help=For example 4h"`
	RequiresApproval bool                `json:"requires_approval,omitempty" yaml:"requires_approval,omitempty" validate:"-" ui:"label=Needs approval,order=60"`
	RequiresMFA      bool                `json:"requires_mfa,omitempty" yaml:"requires_mfa,omitempty" validate:"-" ui:"label=Needs a second factor,order=70"`
}

func (AccessPolicy) Kind() Kind { return KindAccessPolicy }

// AccessGrant is access to a resource that one user has for a limited
// time: what an approved request, a policy without approval or a
// break-glass becomes. The packet filter lets the user's WireGuard peers
// reach the resource while the grant exists; the grant is removed when it
// ends, and the connections it allowed are cut.
type AccessGrant struct {
	Meta       `yaml:",inline"`
	Resource   Ref[AccessResource] `json:"resource" yaml:"resource" validate:"required" ui:"label=Resource,widget=ref-picker,ref=access_resource,role=gives_access,order=10"`
	User       Ref[User]           `json:"user" yaml:"user" validate:"required" ui:"label=User,widget=ref-picker,ref=user,role=granted_to,order=20"`
	Ends       *time.Time          `json:"ends" yaml:"ends" validate:"required" ui:"label=Ends,widget=datetime,order=30"`
	Policy     Ref[AccessPolicy]   `json:"policy,omitzero" yaml:"policy,omitempty" validate:"-" ui:"label=Policy,widget=ref-picker,ref=access_policy,role=granted_under,order=40"`
	Reason     string              `json:"reason,omitempty" yaml:"reason,omitempty" validate:"max=512" ui:"label=Justification,order=50"`
	ApprovedBy string              `json:"approved_by,omitempty" yaml:"approved_by,omitempty" validate:"max=128" ui:"label=Approved by,widget=readonly,order=60"`
	BreakGlass bool                `json:"break_glass,omitempty" yaml:"break_glass,omitempty" validate:"-" ui:"label=Break-glass,widget=readonly,order=70"`
	Request    string              `json:"request,omitempty" yaml:"request,omitempty" validate:"max=64" ui:"label=Request,widget=readonly,order=80,help=The request in the access log"`
}

func (AccessGrant) Kind() Kind { return KindAccessGrant }

// PolicyRoute sends traffic that a filter rule marked through a chosen
// gateway or gateway group instead of the main routing table.
type PolicyRoute struct {
	Meta         `yaml:",inline"`
	Enabled      bool         `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Mark         uint32       `json:"mark" yaml:"mark" validate:"required,min=1" ui:"label=Firewall mark,order=10,help=Set by a filter rule; traffic carrying it follows this route"`
	Gateway      Ref[Gateway] `json:"gateway,omitzero" yaml:"gateway,omitempty" validate:"required_without=GatewayGroup" ui:"label=Gateway,widget=ref-picker,ref=gateway,role=routes_via,order=20"`
	GatewayGroup string       `json:"gateway_group,omitempty" yaml:"gateway_group,omitempty" validate:"omitempty,objname,excluded_with=Gateway" ui:"label=Gateway group,order=30"`
	Table        uint32       `json:"table,omitempty" yaml:"table,omitempty" validate:"omitempty,min=1,max=4294967294" ui:"label=Routing table,order=40,help=Chosen automatically when empty"`
}

func (PolicyRoute) Kind() Kind { return KindPolicyRoute }

// OIDCProvider is the identity provider people log in through. The client
// secret is not part of the model; ClientSecretRef names its entry in the
// node's secret store.
type OIDCProvider struct {
	Meta            `yaml:",inline"`
	Enabled         bool     `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Issuer          string   `json:"issuer" yaml:"issuer" validate:"required,url" ui:"label=Issuer URL,order=10,help=The provider's issuer; its discovery document is read from there"`
	ClientID        string   `json:"client_id" yaml:"client_id" validate:"required,max=255" ui:"label=Client ID,order=20"`
	ClientSecretRef string   `json:"client_secret_ref,omitempty" yaml:"client_secret_ref,omitempty" validate:"omitempty,objname" ui:"label=Client secret entry,widget=readonly,order=30,help=Empty for a public client; PKCE is always used" secret:"true"`
	RedirectURL     string   `json:"redirect_url" yaml:"redirect_url" validate:"required,url" ui:"label=Redirect URL,order=40,help=This console's public address followed by /auth/oidc/callback"`
	Scopes          []string `json:"scopes,omitempty" yaml:"scopes,omitempty" validate:"max=16,dive,min=1,max=64" ui:"label=Extra scopes,widget=list,list=text,order=50,help=openid profile and email are always requested"`
	UsernameClaim   string   `json:"username_claim,omitempty" yaml:"username_claim,omitempty" validate:"max=64" ui:"label=Username claim,order=60,help=Default preferred_username"`
	GroupsClaim     string   `json:"groups_claim,omitempty" yaml:"groups_claim,omitempty" validate:"max=64" ui:"label=Groups claim,order=70,help=Default groups; its values are matched against the claim value of groups"`
	SigningAlgs     []string `json:"signing_algs,omitempty" yaml:"signing_algs,omitempty" validate:"max=8,dive,oneof=RS256 RS384 RS512 ES256 ES384 ES512 PS256 PS384 PS512 EdDSA" ui:"label=Accepted signature algorithms,widget=multi-select,order=80,help=Default RS256 and ES256"`
}

func (OIDCProvider) Kind() Kind { return KindOIDCProvider }

// APIToken lets a program call the API. Only a hash of the token is kept.
// A token carries its own permissions, fixed when it is created and never
// more than its creator had.
type APIToken struct {
	Meta        `yaml:",inline"`
	Owner       string     `json:"owner" yaml:"owner" validate:"required,max=255" ui:"label=Owner,widget=readonly,order=10"`
	Permissions []string   `json:"permissions" yaml:"permissions" validate:"required,min=1,max=64,dive,permission" ui:"label=Permissions,widget=multi-select,order=20"`
	Hash        string     `json:"hash" yaml:"hash" validate:"required,min=64,max=64" ui:"label=Token hash,widget=readonly,order=30" secret:"true"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" yaml:"expires_at,omitempty" validate:"-" ui:"label=Expires,order=40"`
	Disabled    bool       `json:"disabled,omitempty" yaml:"disabled,omitempty" validate:"-" ui:"label=Disabled,order=50"`
}

func (APIToken) Kind() Kind { return KindAPIToken }

// WallDisplay is a screen that shows overviews in wall mode (ADR O6,
// docs/design/dashboards/adr-overviews.md): paired once with a code the
// screen shows, it may read the overviews it rotates through for its
// scope and nothing else. The secret it holds is stored as a hash;
// deleting or disabling the object signs the screen out.
type WallDisplay struct {
	Meta      `yaml:",inline"`
	Site      Ref[Site] `json:"site,omitzero" yaml:"site,omitempty" validate:"-" ui:"label=Site,widget=ref-picker,ref=site,role=shows,order=10,help=Empty shows every site"`
	Overviews []string  `json:"overviews" yaml:"overviews" validate:"required,min=1,max=24,dive,oneof=home sites firewall traffic threat interfaces vpn devices netdev logs routing dhcp dns nat hosts services lists sessions lb users health certs integrations access guest nac" ui:"label=Overviews,widget=multi-select,order=20,help=Shown in this order; one stays without rotating"`
	Rotate    int       `json:"rotate_seconds,omitempty" yaml:"rotate_seconds,omitempty" validate:"omitempty,min=15,max=3600" ui:"label=Seconds per overview,order=30,help=Default 60"`
	Hash      string    `json:"hash" yaml:"hash" validate:"required,min=64,max=64" ui:"label=Secret hash,widget=readonly,order=40" secret:"true"`
	PairedBy  string    `json:"paired_by,omitempty" yaml:"paired_by,omitempty" validate:"max=255" ui:"label=Paired by,widget=readonly,order=50"`
	Disabled  bool      `json:"disabled,omitempty" yaml:"disabled,omitempty" validate:"-" ui:"label=Disabled,order=60,help=Signs the screen out until enabled again"`
}

func (WallDisplay) Kind() Kind { return KindWallDisplay }

// Fabric is the network between the sites: a WireGuard tunnel for every
// pair of nodes at different sites (or between every spoke and every hub)
// and every color they share, with BGP over the tunnels. There is one.
type Fabric struct {
	Meta     `yaml:",inline"`
	Enabled  bool      `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Topology string    `json:"topology" yaml:"topology" validate:"required,oneof=full_mesh hub_spoke" ui:"label=Topology,widget=select,order=10"`
	Pool     string    `json:"pool" yaml:"pool" validate:"required,cidr" ui:"label=Address pool,order=20,help=An IPv4 /16 for tunnel and loopback addresses and nothing else"`
	PortBase int       `json:"port_base" yaml:"port_base" validate:"required,min=1024,max=65023" ui:"label=First port,order=30,help=Tunnels listen on this port and the 511 after it"`
	ASN      uint32    `json:"asn" yaml:"asn" validate:"required,min=1" ui:"label=AS number,order=40,help=For sites without their own"`
	Colors   []string  `json:"colors" yaml:"colors" validate:"required,min=1,max=4,dive,objname" ui:"label=Colors,widget=list,list=text,order=50,help=Kinds of uplink such as internet or mpls; at most 4"`
	Zone     Ref[Zone] `json:"zone" yaml:"zone" validate:"required" ui:"label=Zone of the tunnels,widget=ref-picker,ref=zone,role=in_zone,order=60"`
	BFD      bool      `json:"bfd,omitempty" yaml:"bfd,omitempty" validate:"-" ui:"label=BFD,order=70,help=Notice a dead tunnel in about a second instead of a minute and a half"`
	// Path selection: a color is preferred over another when it is better
	// by SwitchMargin milliseconds (and by a fifth) for HoldSeconds.
	SwitchMarginMs int `json:"switch_margin_ms,omitempty" yaml:"switch_margin_ms,omitempty" validate:"omitempty,min=1,max=10000" ui:"label=Switch margin (ms),order=80,help=Default 10"`
	HoldSeconds    int `json:"hold_seconds,omitempty" yaml:"hold_seconds,omitempty" validate:"omitempty,min=1,max=3600" ui:"label=Hold time (s),order=90,help=How long a path has to be better before traffic moves; default 15"`
}

func (Fabric) Kind() Kind { return KindFabric }

// PathPolicy steers marked traffic to the other sites over a chosen kind
// of path. A filter rule sets the mark.
type PathPolicy struct {
	Meta    `yaml:",inline"`
	Enabled bool   `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Mark    uint32 `json:"mark" yaml:"mark" validate:"required,min=1" ui:"label=Firewall mark,order=10,help=Set by a filter rule"`
	Prefer  string `json:"prefer" yaml:"prefer" validate:"required,max=32" ui:"label=Prefer,order=20,help=lowest_latency or lowest_loss or a color"`
	Table   uint32 `json:"table,omitempty" yaml:"table,omitempty" validate:"omitempty,min=1,max=4294967294" ui:"label=Routing table,order=30,help=Chosen automatically when empty"`
}

func (PathPolicy) Kind() Kind { return KindPathPolicy }

// HAPair makes two nodes of a site one router: VRRP moves the virtual
// addresses to whichever node is up, and conntrackd keeps the standby's
// connection table in step over a dedicated link, so connections survive
// the move.
type HAPair struct {
	Meta          `yaml:",inline"`
	Enabled       bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Nodes         []Ref[ClusterNode] `json:"nodes" yaml:"nodes" validate:"required,min=2,max=2" ui:"label=Nodes,widget=ref-picker,ref=cluster_node,role=includes,order=10,help=The first one is preferred unless the nodes set their own VRRP priority"`
	Instances     []VRRPInstance     `json:"instances" yaml:"instances" validate:"required,min=1,max=16,dive" ui:"label=Virtual addresses,widget=table,order=20"`
	SyncInterface Ref[Interface]     `json:"sync_interface" yaml:"sync_interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=syncs_over,label=Sync link,order=30,help=A link between the two nodes that carries nothing else"`
	AdvertMs      int                `json:"advert_ms,omitempty" yaml:"advert_ms,omitempty" validate:"omitempty,min=100,max=40000" ui:"label=Advertisement interval (ms),order=40,help=Default 1000; the standby takes over after about three intervals"`
	Preempt       bool               `json:"preempt,omitempty" yaml:"preempt,omitempty" validate:"-" ui:"label=Take back when the preferred node returns,order=50"`
	// Fencing: a node that is cut off gives the virtual addresses up, so
	// two halves of a split network never both answer for them.
	Witnesses      []string `json:"witnesses,omitempty" yaml:"witnesses,omitempty" validate:"max=8,dive,ip" ui:"label=Witnesses,widget=list,list=address,group=Fencing,order=60,help=Addresses a node must reach to hold the virtual addresses (the upstream router and a core switch say); a node that reaches none of them gives them up"`
	FenceOnCluster bool     `json:"fence_on_cluster,omitempty" yaml:"fence_on_cluster,omitempty" validate:"-" ui:"label=Need the cluster's majority,group=Fencing,order=70,help=A node that has lost contact with the cluster's majority gives the virtual addresses up"`
	Stonith        bool     `json:"stonith,omitempty" yaml:"stonith,omitempty" validate:"-" ui:"label=Power the partner off on takeover,group=Fencing,order=80,help=A node that takes the virtual addresses over from a partner it cannot reach powers that partner off through its fence device"`
}

func (HAPair) Kind() Kind { return KindHAPair }

// VRRPInstance is one set of virtual addresses on one interface. All
// instances of a pair move together.
type VRRPInstance struct {
	Interface  Ref[Interface] `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=runs_on,label=Interface,order=10"`
	VRID       int            `json:"vrid" yaml:"vrid" validate:"required,min=1,max=255" ui:"label=Virtual router ID,order=20,help=Unique on the network segment"`
	VirtualIPs []string       `json:"virtual_ips" yaml:"virtual_ips" validate:"required,min=1,max=16,dive,cidr" ui:"label=Virtual addresses,widget=list,list=address,order=30,help=One address family per instance"`
}

// DHCPScope hands out addresses on one interface, for one address family:
// the family of its subnet. On the nodes of an HA pair both servers run and
// share their leases; the first node of the pair answers while it is up.
type DHCPScope struct {
	Meta         `yaml:",inline"`
	Enabled      bool              `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interface    Ref[Interface]    `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=serves,label=Interface,order=10"`
	Subnet       string            `json:"subnet" yaml:"subnet" validate:"required,cidr" ui:"label=Subnet,order=20,help=The network on the interface such as 192.168.1.0/24 or 2001:db8:1::/64"`
	Pools        []string          `json:"pools,omitempty" yaml:"pools,omitempty" validate:"max=16,dive,iprange" ui:"label=Pools,widget=list,list=address,order=30,help=Address ranges to lease such as 192.168.1.100-192.168.1.199; empty: reservations only"`
	Router       string            `json:"router,omitempty" yaml:"router,omitempty" validate:"omitempty,ip" ui:"label=Default gateway,order=40,help=IPv4 only; default: the interface's virtual address or its own address in the subnet"`
	DNSServers   []string          `json:"dns_servers,omitempty" yaml:"dns_servers,omitempty" validate:"max=8,dive,ip" ui:"label=DNS servers,widget=list,list=address,ordered=yes,order=50,help=Default: this node when its resolver answers on the interface"`
	Domain       string            `json:"domain,omitempty" yaml:"domain,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Domain,order=60,help=Search domain; leased names are registered under it"`
	NTPServers   []string          `json:"ntp_servers,omitempty" yaml:"ntp_servers,omitempty" validate:"max=8,dive,ip" ui:"label=NTP servers,widget=list,list=address,ordered=yes,order=70,help=Default: this node when its NTP service answers on the interface"`
	LeaseSeconds int               `json:"lease_seconds,omitempty" yaml:"lease_seconds,omitempty" validate:"omitempty,min=300,max=2592000" ui:"label=Lease time (s),order=80,help=Default 3600"`
	Reservations []DHCPReservation `json:"reservations,omitempty" yaml:"reservations,omitempty" validate:"max=1024,dive" ui:"label=Reservations,widget=table,order=90"`
	RegisterDNS  bool              `json:"register_dns,omitempty" yaml:"register_dns,omitempty" validate:"-" ui:"label=Register client names in DNS,order=100"`
}

func (DHCPScope) Kind() Kind { return KindDHCPScope }

// DHCPReservation gives one client a fixed address. An IPv4 client is known
// by its hardware address; an IPv6 client by its DUID or hardware address.
type DHCPReservation struct {
	MAC      string `json:"mac,omitempty" yaml:"mac,omitempty" validate:"omitempty,mac" ui:"label=Hardware address,order=10"`
	DUID     string `json:"duid,omitempty" yaml:"duid,omitempty" validate:"omitempty,duid" ui:"label=DUID (IPv6),order=20"`
	Address  string `json:"address" yaml:"address" validate:"required,ip" ui:"label=Address,order=30"`
	Hostname string `json:"hostname,omitempty" yaml:"hostname,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Host name,order=40"`
}

// RouterAdvert announces this node as an IPv6 router on one interface, with
// the prefixes clients configure addresses from.
type RouterAdvert struct {
	Meta      `yaml:",inline"`
	Enabled   bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interface Ref[Interface] `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=serves,label=Interface,order=10"`
	Mode      string         `json:"mode" yaml:"mode" validate:"required,oneof=slaac stateless managed" ui:"label=Address assignment,widget=select,order=20,help=slaac: clients form addresses; stateless: and ask DHCPv6 for options; managed: DHCPv6 assigns addresses"`
	Prefixes  []string       `json:"prefixes,omitempty" yaml:"prefixes,omitempty" validate:"max=8,dive,cidr" ui:"label=Prefixes,widget=list,list=address,order=30,help=/64 prefixes; default: the interface's IPv6 networks"`
	DNS       []string       `json:"dns,omitempty" yaml:"dns,omitempty" validate:"max=4,dive,ip" ui:"label=DNS servers (RDNSS),widget=list,list=address,ordered=yes,order=40,help=Default: this node when its resolver answers on the interface"`
	Domains   []string       `json:"domains,omitempty" yaml:"domains,omitempty" validate:"max=4,dive,hostname_rfc1123" ui:"label=Search domains (DNSSL),widget=list,list=fqdn,ordered=yes,order=50"`
	MTU       int            `json:"mtu,omitempty" yaml:"mtu,omitempty" validate:"omitempty,min=1280,max=65535" ui:"label=Announced MTU,order=60"`
}

func (RouterAdvert) Kind() Kind { return KindRouterAdvert }

// DNSResolver is the node's caching resolver. It answers only on the listed
// interfaces, and only to the networks behind them (plus AllowFrom).
type DNSResolver struct {
	Meta           `yaml:",inline"`
	Enabled        bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interfaces     []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=32" ui:"widget=ref-picker,ref=interface,role=listens_on,label=Answer on interfaces,order=10"`
	Mode           string           `json:"mode" yaml:"mode" validate:"required,oneof=recursive forward" ui:"label=Resolution,widget=select,order=20,help=recursive: ask the root and authoritative servers; forward: ask the upstream servers"`
	Upstreams      []string         `json:"upstreams,omitempty" yaml:"upstreams,omitempty" validate:"required_if=Mode forward,max=8,dive,dnsupstream" ui:"label=Upstream servers,widget=list,list=server,ordered=yes,order=30,help=Address or address#name for DNS over TLS such as 9.9.9.9#dns.quad9.net"`
	TLS            bool             `json:"tls,omitempty" yaml:"tls,omitempty" validate:"-" ui:"label=Upstream over TLS,order=40,help=Port 853; every upstream needs its #name"`
	DNSSEC         bool             `json:"dnssec" yaml:"dnssec" validate:"-" ui:"label=Validate DNSSEC,order=50"`
	LocalDomain    string           `json:"local_domain,omitempty" yaml:"local_domain,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Local domain,order=60,help=Names under it are answered from records and leases only; default home.arpa"`
	DomainForwards []DomainForward  `json:"domain_forwards,omitempty" yaml:"domain_forwards,omitempty" validate:"max=32,dive" ui:"label=Domain forwards,widget=table,order=70"`
	AllowFrom      []string         `json:"allow_from,omitempty" yaml:"allow_from,omitempty" validate:"max=32,dive,cidr" ui:"label=Also answer,widget=list,list=address,order=80,help=Networks reaching the listed interfaces through a router or tunnel"`
	// DNS filtering: names the intelligence sources list are not resolved.
	BlockCategories []string `json:"block_categories,omitempty" yaml:"block_categories,omitempty" validate:"max=16,dive,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other" ui:"label=Block categories,widget=multi-select,group=Filtering,order=100,help=Names the intelligence sources list in these categories are not resolved"`
	BlockConfidence int      `json:"block_confidence,omitempty" yaml:"block_confidence,omitempty" validate:"min=0,max=100" ui:"label=Least confidence,group=Filtering,order=110,help=Only entries the lists are at least this sure of; 0 takes all"`
	BlockAnswer     string   `json:"block_answer,omitempty" yaml:"block_answer,omitempty" validate:"omitempty,oneof=nxdomain nodata" ui:"label=Answer,widget=select,group=Filtering,order=120,help=nxdomain: the name does not exist (default); nodata: it has no records"`
	AllowDomains    []string `json:"allow_domains,omitempty" yaml:"allow_domains,omitempty" validate:"max=512,dive,hostname_rfc1123" ui:"label=Never block,widget=list,list=fqdn,group=Filtering,order=130,help=These domains and the names below them always resolve"`
}

func (DNSResolver) Kind() Kind { return KindDNSResolver }

// DomainForward sends the questions for one domain to its own servers, for
// example an internal directory's domain.
type DomainForward struct {
	Domain  string   `json:"domain" yaml:"domain" validate:"required,hostname_rfc1123" ui:"label=Domain,order=10"`
	Servers []string `json:"servers" yaml:"servers" validate:"required,min=1,max=8,dive,dnsupstream" ui:"label=Servers,widget=list,list=server,ordered=yes,order=20"`
}

// DNSRecord is a name the resolver answers itself. A and AAAA records get
// their reverse entries.
type DNSRecord struct {
	Meta  `yaml:",inline"`
	Host  string `json:"host" yaml:"host" validate:"required,hostname_rfc1123" ui:"label=Name,order=10,help=Fully qualified such as nas.home.arpa"`
	Type  string `json:"type" yaml:"type" validate:"required,oneof=A AAAA CNAME TXT" ui:"label=Type,widget=select,order=20"`
	Value string `json:"value" yaml:"value" validate:"required,max=255" ui:"label=Value,order=30"`
	TTL   int    `json:"ttl,omitempty" yaml:"ttl,omitempty" validate:"omitempty,min=0,max=86400" ui:"label=TTL (s),order=40,help=Default 3600"`
}

func (DNSRecord) Kind() Kind { return KindDNSRecord }

// NTPService keeps the node's clock in step with upstream servers and
// serves time on the listed interfaces.
type NTPService struct {
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interfaces []Ref[Interface] `json:"interfaces,omitempty" yaml:"interfaces,omitempty" validate:"max=32" ui:"widget=ref-picker,ref=interface,role=listens_on,label=Serve time on interfaces,order=10,help=Empty: keep this node's clock only"`
	Servers    []string         `json:"servers,omitempty" yaml:"servers,omitempty" validate:"max=8,dive,hostorip" ui:"label=Servers,widget=list,list=server,ordered=yes,order=20,help=Without servers and pools: the custom time servers of the node settings"`
	Pools      []string         `json:"pools,omitempty" yaml:"pools,omitempty" validate:"max=4,dive,hostname_rfc1123" ui:"label=Pools,widget=list,list=fqdn,order=30,help=Such as 2.debian.pool.ntp.org"`
	NTS        bool             `json:"nts,omitempty" yaml:"nts,omitempty" validate:"-" ui:"label=Authenticate servers with NTS,order=40"`
	AllowFrom  []string         `json:"allow_from,omitempty" yaml:"allow_from,omitempty" validate:"max=32,dive,cidr" ui:"label=Also serve,widget=list,list=address,order=50,help=Networks reaching the listed interfaces through a router or tunnel"`
	ServeOnly  bool             `json:"serve_only,omitempty" yaml:"serve_only,omitempty" validate:"-" ui:"label=Leave the system clock alone,order=60,help=Track time and serve it without setting the clock: when something else sets it"`
}

func (NTPService) Kind() Kind { return KindNTPService }

// NodeSettings are a node's monitoring thresholds and integrations. The
// object with the narrowest scope that applies to a node is the one it
// uses; a value left empty is the built-in default. Whether the node may
// write to the kernel at all stays a switch of the node itself.
type NodeSettings struct {
	Meta               `yaml:",inline"`
	PacketLossPct      float64 `json:"packet_loss_pct,omitempty" yaml:"packet_loss_pct,omitempty" validate:"min=0,max=100" ui:"label=Packet loss threshold (%),group=Thresholds,order=10"`
	DNSLatencyMs       float64 `json:"dns_latency_ms,omitempty" yaml:"dns_latency_ms,omitempty" validate:"min=0" ui:"label=DNS latency threshold (ms),group=Thresholds,order=20"`
	JitterMs           float64 `json:"jitter_ms,omitempty" yaml:"jitter_ms,omitempty" validate:"min=0" ui:"label=Jitter threshold (ms),group=Thresholds,order=30"`
	RTTMs              float64 `json:"rtt_ms,omitempty" yaml:"rtt_ms,omitempty" validate:"min=0" ui:"label=Round-trip threshold (ms),group=Thresholds,order=40"`
	RetransmissionsPct float64 `json:"retransmissions_pct,omitempty" yaml:"retransmissions_pct,omitempty" validate:"min=0,max=100" ui:"label=Retransmissions threshold (%),group=Thresholds,order=50"`
	FlowRetransPct     float64 `json:"flow_retrans_pct,omitempty" yaml:"flow_retrans_pct,omitempty" validate:"min=0,max=100" ui:"label=Retransmissions per flow (%),group=Thresholds,order=60"`
	IncidentCooldown   string  `json:"incident_cooldown,omitempty" yaml:"incident_cooldown,omitempty" validate:"omitempty,duration" ui:"label=Incident cooldown,group=Thresholds,order=70,help=For example 5m"`
	ExpectedDownMbps   float64 `json:"expected_down_mbps,omitempty" yaml:"expected_down_mbps,omitempty" validate:"min=0" ui:"label=Expected download (Mbit/s),group=Thresholds,order=80"`
	ExpectedUpMbps     float64 `json:"expected_up_mbps,omitempty" yaml:"expected_up_mbps,omitempty" validate:"min=0" ui:"label=Expected upload (Mbit/s),group=Thresholds,order=90"`

	IPFIXEnabled     bool   `json:"ipfix_enabled,omitempty" yaml:"ipfix_enabled,omitempty" validate:"-" ui:"label=IPFIX export,group=Flow export,order=110"`
	IPFIXEndpoint    string `json:"ipfix_endpoint,omitempty" yaml:"ipfix_endpoint,omitempty" validate:"omitempty,hostport" ui:"label=IPFIX collector,group=Flow export,order=120"`
	IPFIXIntervalSec int    `json:"ipfix_interval_sec,omitempty" yaml:"ipfix_interval_sec,omitempty" validate:"min=0,max=3600" ui:"label=IPFIX interval (s),group=Flow export,order=130"`
	IPFIXDomainID    uint32 `json:"ipfix_domain_id,omitempty" yaml:"ipfix_domain_id,omitempty" validate:"-" ui:"label=IPFIX observation domain,group=Flow export,order=140"`
	IPFIXProtocol    string `json:"ipfix_protocol,omitempty" yaml:"ipfix_protocol,omitempty" validate:"omitempty,oneof=ipfix netflow9" ui:"label=Flow export protocol,widget=select,group=Flow export,order=145,help=Empty is IPFIX; netflow9 for collectors that only speak NetFlow v9"`
	EBPFEnabled      bool   `json:"ebpf_enabled,omitempty" yaml:"ebpf_enabled,omitempty" validate:"-" ui:"label=eBPF telemetry,group=Flow export,order=150"`

	SentryCredential Ref[Credential] `json:"sentry_credential,omitzero" yaml:"sentry_credential,omitempty" validate:"-" ui:"label=Sentry DSN,widget=ref-picker,ref=credential,role=authenticates_with,group=Integrations,order=210"`
	SentryDSN        string          `json:"sentry_dsn,omitempty" yaml:"sentry_dsn,omitempty" validate:"max=512" ui:"label=Sentry DSN (moved),widget=readonly,group=Integrations,order=2109,help=Kept in a credential now; see Sentry DSN" secret:"true"`

	GuacamoleURL            string          `json:"guacamole_url,omitempty" yaml:"guacamole_url,omitempty" validate:"omitempty,url,max=512" ui:"label=Guacamole URL,group=Integrations,order=220"`
	GuacamoleConnID         string          `json:"guacamole_conn_id,omitempty" yaml:"guacamole_conn_id,omitempty" validate:"max=128" ui:"label=Guacamole connection,group=Integrations,order=230"`
	GuacamoleTemplate       string          `json:"guacamole_template,omitempty" yaml:"guacamole_template,omitempty" validate:"max=512" ui:"label=Connect URL template,group=Integrations,order=240"`
	GuacamoleAPIUser        string          `json:"guacamole_api_user,omitempty" yaml:"guacamole_api_user,omitempty" validate:"max=128" ui:"label=Guacamole API user,group=Integrations,order=250"`
	GuacamoleCredential     Ref[Credential] `json:"guacamole_credential,omitzero" yaml:"guacamole_credential,omitempty" validate:"-" ui:"label=Guacamole API password,widget=ref-picker,ref=credential,role=authenticates_with,group=Integrations,order=260"`
	GuacamoleAPIPassword    string          `json:"guacamole_api_password,omitempty" yaml:"guacamole_api_password,omitempty" validate:"max=256" ui:"label=Guacamole API password (moved),widget=readonly,group=Integrations,order=2609,help=Kept in a credential now; see Guacamole API password" secret:"true"`
	GuacamoleRecordingPath  string          `json:"guacamole_recording_path,omitempty" yaml:"guacamole_recording_path,omitempty" validate:"max=512" ui:"label=Guacamole recording path,group=Integrations,order=270"`
	GuacamoleTypescriptPath string          `json:"guacamole_typescript_path,omitempty" yaml:"guacamole_typescript_path,omitempty" validate:"max=512" ui:"label=Guacamole typescript path,group=Integrations,order=280"`

	MaxMindEnabled      bool            `json:"maxmind_enabled,omitempty" yaml:"maxmind_enabled,omitempty" validate:"-" ui:"label=MaxMind databases,group=GeoIP,order=310"`
	MaxMindDBDir        string          `json:"maxmind_db_dir,omitempty" yaml:"maxmind_db_dir,omitempty" validate:"max=512" ui:"label=Database directory,group=GeoIP,order=320"`
	MaxMindAccountID    string          `json:"maxmind_account_id,omitempty" yaml:"maxmind_account_id,omitempty" validate:"max=64" ui:"label=Account ID,group=GeoIP,order=330"`
	MaxMindCredential   Ref[Credential] `json:"maxmind_credential,omitzero" yaml:"maxmind_credential,omitempty" validate:"-" ui:"label=License key,widget=ref-picker,ref=credential,role=authenticates_with,group=GeoIP,order=340"`
	MaxMindLicenseKey   string          `json:"maxmind_license_key,omitempty" yaml:"maxmind_license_key,omitempty" validate:"max=128" ui:"label=License key (moved),widget=readonly,group=GeoIP,order=3409,help=Kept in a credential now; see License key" secret:"true"`
	MaxMindEditions     string          `json:"maxmind_editions,omitempty" yaml:"maxmind_editions,omitempty" validate:"max=256" ui:"label=Editions,group=GeoIP,order=350,help=Edition IDs separated by commas"`
	MaxMindAutoUpdate   bool            `json:"maxmind_auto_update,omitempty" yaml:"maxmind_auto_update,omitempty" validate:"-" ui:"label=Update automatically,group=GeoIP,order=360"`
	MaxMindRefreshHours int             `json:"maxmind_refresh_hours,omitempty" yaml:"maxmind_refresh_hours,omitempty" validate:"min=0,max=8760" ui:"label=Update every (hours),group=GeoIP,order=370"`

	// How the node itself resolves names and keeps time, and what DHCP
	// hands out when a scope does not say (ADR 0015). Empty is "system".
	DNSMode               string   `json:"dns_mode,omitempty" yaml:"dns_mode,omitempty" validate:"omitempty,oneof=system custom" ui:"label=DNS servers this firewall uses,widget=select,group=Name resolution & time,order=410,help=system: the built-in resolver when it runs here and otherwise the operating system's servers (what DHCP on the uplink learned)"`
	DNSServers            []string `json:"dns_servers,omitempty" yaml:"dns_servers,omitempty" validate:"required_if=DNSMode custom,max=8,dive,dnsupstream" ui:"label=Custom DNS servers,widget=list,list=server,ordered=yes,group=Name resolution & time,order=420,help=Address and optionally @port; #name for DNS over TLS such as 9.9.9.9#dns.quad9.net"`
	SearchDomains         []string `json:"search_domains,omitempty" yaml:"search_domains,omitempty" validate:"max=6,dive,fqdn_or_wildcard" ui:"label=Search domains,widget=list,list=domain,ordered=yes,group=Name resolution & time,order=430"`
	NTPMode               string   `json:"ntp_mode,omitempty" yaml:"ntp_mode,omitempty" validate:"omitempty,oneof=system custom" ui:"label=Time sources,widget=select,group=Name resolution & time,order=440,help=system: the time service's servers when it runs here and otherwise the operating system's"`
	NTPServers            []string `json:"ntp_servers,omitempty" yaml:"ntp_servers,omitempty" validate:"required_if=NTPMode custom,max=8,dive,ntpserver" ui:"label=Custom time servers,widget=list,list=server,ordered=yes,group=Name resolution & time,order=450,help=Host or address; nts: in front for NTS such as nts:time.cloudflare.com"`
	TimeZone              string   `json:"time_zone,omitempty" yaml:"time_zone,omitempty" validate:"omitempty,tzname" ui:"label=Time zone,group=Name resolution & time,order=460,help=For the console and logs such as Europe/Berlin; empty is the operating system's"`
	DHCPDefaultDNS        string   `json:"dhcp_default_dns,omitempty" yaml:"dhcp_default_dns,omitempty" validate:"omitempty,oneof=this_firewall global custom" ui:"label=DHCP hands out as DNS,widget=select,group=Name resolution & time,order=470,help=this_firewall: the interface's address; global: the servers this firewall uses; custom: the list below"`
	DHCPDefaultDNSServers []string `json:"dhcp_default_dns_servers,omitempty" yaml:"dhcp_default_dns_servers,omitempty" validate:"required_if=DHCPDefaultDNS custom,max=8,dive,ip" ui:"label=DHCP custom DNS servers,widget=list,list=address,ordered=yes,group=Name resolution & time,order=475"`
	DHCPDefaultNTP        string   `json:"dhcp_default_ntp,omitempty" yaml:"dhcp_default_ntp,omitempty" validate:"omitempty,oneof=this_firewall global" ui:"label=DHCP hands out as NTP,widget=select,group=Name resolution & time,order=480"`
	DHCPDefaultDomain     string   `json:"dhcp_default_domain,omitempty" yaml:"dhcp_default_domain,omitempty" validate:"omitempty,fqdn_or_wildcard" ui:"label=DHCP domain,group=Name resolution & time,order=490"`
	DHCPDefaultLease      string   `json:"dhcp_default_lease,omitempty" yaml:"dhcp_default_lease,omitempty" validate:"omitempty,duration" ui:"label=DHCP lease,group=Name resolution & time,order=495,help=Such as 12h; empty is 1h"`
	// The sign-in page (docs/design/components/LoginPage).
	LoginNotice       string `json:"login_notice,omitempty" yaml:"login_notice,omitempty" validate:"max=600" ui:"label=Sign-in notice,widget=textarea,group=Sign-in page,order=500,help=Shown beside the sign-in form; the first line is bold; at most four lines"`
	LoginHideIdentity bool   `json:"login_hide_identity,omitempty" yaml:"login_hide_identity,omitempty" validate:"-" ui:"label=Hide this node's name and version before sign-in,group=Sign-in page,order=510"`
	// The active scan's SNMPv2c probe (network devices ADR N2): off unless a
	// community is named here.
	ScanSNMPCommunity Ref[Credential] `json:"scan_snmp_community,omitzero" yaml:"scan_snmp_community,omitempty" validate:"-" ui:"label=SNMPv2c community for scans,widget=ref-picker,ref=credential,role=authenticates_with,group=Network scan,order=590,help=Active scans ask every host they find for its name with this community in clear text; empty: no SNMP. Switches are read with SNMPv3 profiles under Network devices"`
	// The morning summary (docs/design/dashboards/adr-overviews.md): once a
	// day what the Overview says, by mail, webhook or both. The cluster's
	// leader sends it.
	SummaryAt                string          `json:"summary_at,omitempty" yaml:"summary_at,omitempty" validate:"omitempty,datetime=15:04" ui:"label=Send at,group=Morning summary,order=600,help=Local time such as 07:30; empty sends none"`
	SummaryMailTo            []string        `json:"summary_mail_to,omitempty" yaml:"summary_mail_to,omitempty" validate:"max=16,dive,email" ui:"label=Mail to,widget=list,list=email,group=Morning summary,order=610"`
	SummaryMailServer        string          `json:"summary_mail_server,omitempty" yaml:"summary_mail_server,omitempty" validate:"required_with=SummaryMailTo,omitempty,hostport" ui:"label=Mail server,group=Morning summary,order=620,help=host:port (STARTTLS when offered)"`
	SummaryMailUser          string          `json:"summary_mail_user,omitempty" yaml:"summary_mail_user,omitempty" validate:"max=256" ui:"label=Mail user,group=Morning summary,order=630"`
	SummaryMailCredential    Ref[Credential] `json:"summary_mail_credential,omitzero" yaml:"summary_mail_credential,omitempty" validate:"-" ui:"label=Mail password,widget=ref-picker,ref=credential,role=authenticates_with,group=Morning summary,order=640"`
	SummaryMailFrom          string          `json:"summary_mail_from,omitempty" yaml:"summary_mail_from,omitempty" validate:"required_with=SummaryMailTo,omitempty,email" ui:"label=Sender,group=Morning summary,order=650"`
	SummaryWebhook           string          `json:"summary_webhook,omitempty" yaml:"summary_webhook,omitempty" validate:"omitempty,url,max=512" ui:"label=Webhook,group=Morning summary,order=660,help=Receives a JSON POST whose text field Slack and Mattermost show; a secret in the address belongs in a credential of type query"`
	SummaryWebhookCredential Ref[Credential] `json:"summary_webhook_credential,omitzero" yaml:"summary_webhook_credential,omitempty" validate:"-" ui:"label=Webhook credential,widget=ref-picker,ref=credential,role=authenticates_with,group=Morning summary,order=670"`
}

func (NodeSettings) Kind() Kind { return KindNodeSettings }

// Bond joins network devices of a node into one link: LACP (802.3ad) with
// a switch, or active-backup without one. Testudo creates the device and
// enslaves the members; an interface of the model gives it addresses.
type Bond struct {
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Device     string           `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Name of the bond such as bond0"`
	Members    []Ref[Interface] `json:"members" yaml:"members" validate:"required,min=1,max=16" ui:"widget=ref-picker,ref=interface,role=built_on,label=Members,order=20,help=Devices joined into the bond"`
	Mode       string           `json:"mode" yaml:"mode" validate:"required,oneof=802.3ad active-backup balance-rr balance-xor broadcast balance-tlb balance-alb" ui:"label=Mode,widget=select,order=30,help=802.3ad is LACP with a switch"`
	LACPRate   string           `json:"lacp_rate,omitempty" yaml:"lacp_rate,omitempty" validate:"omitempty,oneof=slow fast" ui:"label=LACP rate,widget=select,order=40"`
	HashPolicy string           `json:"hash_policy,omitempty" yaml:"hash_policy,omitempty" validate:"omitempty,oneof=layer2 layer2+3 layer3+4 encap2+3 encap3+4" ui:"label=Transmit hash,widget=select,order=50"`
	MIIMon     int              `json:"miimon,omitempty" yaml:"miimon,omitempty" validate:"min=0,max=10000" ui:"label=Link check interval (ms),order=60,help=Empty is 100"`
	Primary    Ref[Interface]   `json:"primary,omitzero" yaml:"primary,omitempty" validate:"-" ui:"widget=ref-picker,ref=interface,role=uses,label=Primary member,order=70,help=For active-backup and the balance-tlb and balance-alb modes"`
}

func (Bond) Kind() Kind { return KindBond }

// Bridge switches between network devices of a node.
type Bridge struct {
	Meta          `yaml:",inline"`
	Enabled       bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Device        string           `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Name of the bridge such as br0"`
	Ports         []Ref[Interface] `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=64" ui:"widget=ref-picker,ref=interface,role=built_on,label=Ports,order=20"`
	STP           bool             `json:"stp,omitempty" yaml:"stp,omitempty" validate:"-" ui:"label=Spanning tree,order=30"`
	VLANFiltering bool             `json:"vlan_filtering,omitempty" yaml:"vlan_filtering,omitempty" validate:"-" ui:"label=VLAN-aware,order=40"`
}

func (Bridge) Kind() Kind { return KindBridge }

// VLAN is a tagged sub-interface of a node's device.
type VLAN struct {
	Meta     `yaml:",inline"`
	Enabled  bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Device   string         `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Name such as eth0.100"`
	Parent   Ref[Interface] `json:"parent" yaml:"parent" validate:"required" ui:"widget=ref-picker,ref=interface,role=built_on,label=Parent device,order=20"`
	VID      int            `json:"vid" yaml:"vid" validate:"required,min=1,max=4094" ui:"label=VLAN ID,order=30"`
	Protocol string         `json:"protocol,omitempty" yaml:"protocol,omitempty" validate:"omitempty,oneof=802.1q 802.1ad" ui:"label=Protocol,widget=select,order=40,help=802.1ad for an outer tag (QinQ)"`
}

func (VLAN) Kind() Kind { return KindVLAN }

// PPPoE is a dial-up link over Ethernet to a provider: a PPP device (such
// as ppp0) that an interface of the model can put in a zone.
type PPPoE struct {
	Meta         `yaml:",inline"`
	Enabled      bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Device       string          `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Name of the PPP device such as ppp0"`
	Parent       Ref[Interface]  `json:"parent" yaml:"parent" validate:"required" ui:"widget=ref-picker,ref=interface,role=built_on,label=Ethernet device,order=20"`
	Username     string          `json:"username" yaml:"username" validate:"required,max=128" ui:"label=User name,order=30"`
	Credential   Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Password,widget=ref-picker,ref=credential,role=authenticates_with,order=40"`
	Password     string          `json:"password,omitempty" yaml:"password,omitempty" validate:"max=128" ui:"label=Password (moved),widget=readonly,order=409,help=Kept in a credential now; see Password" secret:"true"`
	ServiceName  string          `json:"service_name,omitempty" yaml:"service_name,omitempty" validate:"max=64" ui:"label=Service name,order=50,help=Only when the provider asks for one"`
	MTU          int             `json:"mtu,omitempty" yaml:"mtu,omitempty" validate:"omitempty,min=576,max=1500" ui:"label=MTU,order=60,help=Empty is 1492"`
	DefaultRoute bool            `json:"default_route,omitempty" yaml:"default_route,omitempty" validate:"-" ui:"label=Default route,order=70"`
	PeerDNS      bool            `json:"peer_dns,omitempty" yaml:"peer_dns,omitempty" validate:"-" ui:"label=Use the provider's name servers,order=80"`
	IPv6         bool            `json:"ipv6,omitempty" yaml:"ipv6,omitempty" validate:"-" ui:"label=IPv6,order=90,help=Negotiates a link-local address; the prefix comes by DHCPv6"`
}

func (PPPoE) Kind() Kind { return KindPPPoE }

// DHCPRelay passes DHCP requests of clients on the listed interfaces to
// DHCP servers elsewhere, for IPv4 and IPv6 alike: the family of each
// server decides. An interface is either relayed or served by a DHCP scope
// of the same family.
type DHCPRelay struct {
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interfaces []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=64" ui:"widget=ref-picker,ref=interface,role=listens_on,label=Client interfaces,order=10"`
	Servers    []string         `json:"servers" yaml:"servers" validate:"required,min=1,max=8,dive,ip" ui:"label=DHCP servers,widget=list,list=address,order=20,help=IPv4 or IPv6 addresses"`
}

func (DHCPRelay) Kind() Kind { return KindDHCPRelay }

// DHCPv6Client asks a provider's DHCPv6 server on an upstream interface
// for an address, a delegated prefix, or both. Each delegation gives one
// /64 of the prefix to a LAN interface, by subnet number; a router
// advertisement for that interface announces whatever prefix it has.
type DHCPv6Client struct {
	Meta         `yaml:",inline"`
	Enabled      bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interface    Ref[Interface]     `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=client_on,label=Upstream interface,order=10"`
	Address      bool               `json:"address,omitempty" yaml:"address,omitempty" validate:"-" ui:"label=Ask for an address,order=20"`
	PrefixLength int                `json:"prefix_length,omitempty" yaml:"prefix_length,omitempty" validate:"omitempty,min=40,max=64" ui:"label=Delegated prefix length,order=30,help=Empty asks for no prefix; 56 is common"`
	Delegate     []PrefixAssignment `json:"delegate,omitempty" yaml:"delegate,omitempty" validate:"max=64,dive" ui:"label=LAN interfaces,order=40"`
}

// PrefixAssignment gives one /64 of a delegated prefix to an interface.
type PrefixAssignment struct {
	Interface Ref[Interface] `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=delegates_to,label=Interface,order=10"`
	SubnetID  int            `json:"subnet_id" yaml:"subnet_id" validate:"min=0,max=65535" ui:"label=Subnet number,order=20,help=Which /64 of the prefix"`
}

func (DHCPv6Client) Kind() Kind { return KindDHCPv6Client }

// LogExport sends records of the chosen categories to a log collector or
// SIEM: syslog or CEF over UDP, TCP or TLS, or JSON lines.
type LogExport struct {
	Meta       `yaml:",inline"`
	Enabled    bool     `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Address    string   `json:"address" yaml:"address" validate:"required,hostport" ui:"label=Collector,order=10,help=host:port"`
	Transport  string   `json:"transport" yaml:"transport" validate:"required,oneof=udp tcp tls" ui:"label=Transport,widget=select,order=20"`
	Format     string   `json:"format" yaml:"format" validate:"required,oneof=rfc5424 cef json" ui:"label=Format,widget=select,order=30,help=Syslog with structured data or CEF in syslog or one JSON object per line"`
	Categories []string `json:"categories" yaml:"categories" validate:"required,min=1,max=5,dive,oneof=firewall alerts audit access config" ui:"label=What to send,widget=checkboxes,order=40"`
	Facility   string   `json:"facility,omitempty" yaml:"facility,omitempty" validate:"omitempty,oneof=local0 local1 local2 local3 local4 local5 local6 local7" ui:"label=Syslog facility,widget=select,order=50,help=Empty is local4"`
	CA         string   `json:"ca,omitempty" yaml:"ca,omitempty" validate:"max=16384" ui:"label=CA certificates (PEM),widget=textarea,order=60,help=For TLS; empty uses the system's"`
	ServerName string   `json:"server_name,omitempty" yaml:"server_name,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Server name,order=70,help=For TLS when it differs from the collector's host"`
}

func (LogExport) Kind() Kind { return KindLogExport }

// SNMPUser is an SNMPv3 user of the node's SNMP agent: authenticated with
// SHA-256 and encrypted with AES, read-only. Community strings (SNMPv1 and
// v2c) are not offered.
type SNMPUser struct {
	Meta           `yaml:",inline"`
	Username       string          `json:"username" yaml:"username" validate:"required,objname,max=32" ui:"label=User name,order=10"`
	AuthCredential Ref[Credential] `json:"auth_credential,omitzero" yaml:"auth_credential,omitempty" validate:"-" ui:"label=Authentication password,widget=ref-picker,ref=credential,role=authenticates_with,order=20"`
	AuthPassword   string          `json:"auth_password" yaml:"auth_password" validate:"max=128" ui:"label=Authentication password (moved),widget=readonly,order=209,help=Kept in a credential now; see Authentication password" secret:"true"`
	PrivCredential Ref[Credential] `json:"priv_credential,omitzero" yaml:"priv_credential,omitempty" validate:"-" ui:"label=Privacy password,widget=ref-picker,ref=credential,role=authenticates_with,order=30"`
	PrivPassword   string          `json:"priv_password" yaml:"priv_password" validate:"max=128" ui:"label=Privacy password (moved),widget=readonly,order=309,help=Kept in a credential now; see Privacy password" secret:"true"`
}

func (SNMPUser) Kind() Kind { return KindSNMPUser }

// SNMPAgent answers SNMPv3 requests on the listed interfaces, from the
// listed networks only: the interface counters, addresses and routes of
// the node (IF-MIB, IP-MIB and the like), read-only.
type SNMPAgent struct {
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interfaces []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=16" ui:"widget=ref-picker,ref=interface,role=listens_on,label=Interfaces,order=10"`
	AllowFrom  []string         `json:"allow_from" yaml:"allow_from" validate:"required,min=1,max=32,dive,cidr" ui:"label=Allowed networks,widget=list,list=address,order=20,help=The monitoring systems"`
	Users      []Ref[SNMPUser]  `json:"users" yaml:"users" validate:"required,min=1,max=16" ui:"label=Users,widget=ref-picker,ref=snmp_user,role=answers,order=30"`
	Location   string           `json:"location,omitempty" yaml:"location,omitempty" validate:"max=255" ui:"label=Location,order=40"`
	Contact    string           `json:"contact,omitempty" yaml:"contact,omitempty" validate:"max=255" ui:"label=Contact,order=50"`
}

func (SNMPAgent) Kind() Kind { return KindSNMPAgent }

// IPsecTunnel is a route-based IKEv2 site-to-site tunnel to another
// firewall, a cloud VPN gateway or a partner. Its traffic goes through an
// XFRM device of its own, which an interface of the model puts in a zone;
// the networks behind the peer are routed through that device.
type IPsecTunnel struct {
	Meta           `yaml:",inline"`
	Enabled        bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Device         string          `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=The tunnel's device such as ipsec0"`
	InterfaceID    int             `json:"interface_id" yaml:"interface_id" validate:"required,min=1,max=65535" ui:"label=Interface ID,order=15,help=Unique per node; ties the tunnel to its device"`
	LocalAddress   string          `json:"local_address,omitempty" yaml:"local_address,omitempty" validate:"omitempty,ip" ui:"label=Local address,order=20,help=Empty uses the address the route to the peer leaves from"`
	RemoteAddress  string          `json:"remote_address,omitempty" yaml:"remote_address,omitempty" validate:"omitempty,max=253" ui:"label=Peer address,order=30,help=Address or host name; empty only answers a peer that connects"`
	LocalID        string          `json:"local_id,omitempty" yaml:"local_id,omitempty" validate:"max=255" ui:"label=Local identity,order=40,help=Empty is the local address"`
	RemoteID       string          `json:"remote_id,omitempty" yaml:"remote_id,omitempty" validate:"max=255" ui:"label=Peer identity,order=50,help=Empty is the peer address"`
	Credential     Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Pre-shared key,widget=ref-picker,ref=credential,role=authenticates_with,order=60"`
	PSK            string          `json:"psk" yaml:"psk" validate:"max=256" ui:"label=Pre-shared key (moved),widget=readonly,order=609,help=Kept in a credential now; see Pre-shared key" secret:"true"`
	LocalNetworks  []string        `json:"local_networks,omitempty" yaml:"local_networks,omitempty" validate:"max=32,dive,cidr" ui:"label=Local networks,widget=list,list=address,order=70,help=Empty is everything (0.0.0.0/0 and ::/0)"`
	RemoteNetworks []string        `json:"remote_networks" yaml:"remote_networks" validate:"required,min=1,max=32,dive,cidr" ui:"label=Remote networks,widget=list,list=address,order=80,help=Routed through the tunnel"`
	IKEProposals   []string        `json:"ike_proposals,omitempty" yaml:"ike_proposals,omitempty" validate:"max=8,dive,max=128" ui:"label=IKE proposals,widget=list,list=text,ordered=yes,order=90,help=Empty is aes256gcm16-prfsha384-ecp384 and aes256-sha256-modp2048"`
	ESPProposals   []string        `json:"esp_proposals,omitempty" yaml:"esp_proposals,omitempty" validate:"max=8,dive,max=128" ui:"label=ESP proposals,widget=list,list=text,ordered=yes,order=100,help=Empty is aes256gcm16-ecp384 and aes256-sha256-modp2048"`
	StartAction    string          `json:"start_action,omitempty" yaml:"start_action,omitempty" validate:"omitempty,oneof=start trap none" ui:"label=Start,widget=select,order=110,help=start brings it up at once; trap on the first packet; none waits for the peer"`
	DPDDelay       string          `json:"dpd_delay,omitempty" yaml:"dpd_delay,omitempty" validate:"omitempty,duration" ui:"label=Dead peer detection,order=120,help=Empty is 30s"`
}

func (IPsecTunnel) Kind() Kind { return KindIPsecTunnel }

// LDAPDirectory proves console logins against an LDAP directory or Active
// Directory; the groups it reports map to the model's groups by their
// claim value (the group's common name or its DN). Directories are tried
// in the order of their Order, after the local users.
type LDAPDirectory struct {
	Meta           `yaml:",inline"`
	Enabled        bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Order          int             `json:"order,omitempty" yaml:"order,omitempty" validate:"min=0,max=1000" ui:"label=Order,order=8,help=Lower is asked first"`
	URL            string          `json:"url" yaml:"url" validate:"required,url,max=512" ui:"label=Server,order=10,help=ldaps://dc1.example.com or ldap://... with StartTLS"`
	StartTLS       bool            `json:"start_tls,omitempty" yaml:"start_tls,omitempty" validate:"-" ui:"label=StartTLS,order=20,help=For an ldap:// URL"`
	CA             string          `json:"ca,omitempty" yaml:"ca,omitempty" validate:"max=16384" ui:"label=CA certificates (PEM),widget=textarea,order=30,help=Empty uses the system's"`
	BindDN         string          `json:"bind_dn" yaml:"bind_dn" validate:"required,max=512" ui:"label=Service account DN,order=40"`
	Credential     Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Service account password,widget=ref-picker,ref=credential,role=authenticates_with,order=50"`
	BindPassword   string          `json:"bind_password" yaml:"bind_password" validate:"max=256" ui:"label=Service account password (moved),widget=readonly,order=509,help=Kept in a credential now; see Service account password" secret:"true"`
	UserBase       string          `json:"user_base" yaml:"user_base" validate:"required,max=512" ui:"label=User base DN,order=60"`
	UserFilter     string          `json:"user_filter,omitempty" yaml:"user_filter,omitempty" validate:"max=512" ui:"label=User filter,order=70,help=With {user} for the name; empty is the Active Directory filter on sAMAccountName"`
	GroupAttribute string          `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"omitempty,max=64" ui:"label=Group attribute,order=80,help=Empty is memberOf"`
	NestedGroups   bool            `json:"nested_groups,omitempty" yaml:"nested_groups,omitempty" validate:"-" ui:"label=Nested groups (Active Directory),order=90"`
	GroupBase      string          `json:"group_base,omitempty" yaml:"group_base,omitempty" validate:"max=512" ui:"label=Group base DN,order=100,help=For nested groups; empty is the user base"`
}

func (LDAPDirectory) Kind() Kind { return KindLDAPDirectory }

// RADIUSServer proves console logins against RADIUS servers (with PAP and
// a Message-Authenticator); the groups come from the answer's Filter-Id or
// Class attribute.
type RADIUSServer struct {
	Meta           `yaml:",inline"`
	Enabled        bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Order          int             `json:"order,omitempty" yaml:"order,omitempty" validate:"min=0,max=1000" ui:"label=Order,order=8,help=Lower is asked first"`
	Servers        []string        `json:"servers" yaml:"servers" validate:"required,min=1,max=4,dive,hostport" ui:"label=Servers,widget=list,list=server,ordered=yes,order=10,help=host:port tried in order"`
	Credential     Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Shared secret,widget=ref-picker,ref=credential,role=authenticates_with,order=20"`
	Secret         string          `json:"secret" yaml:"secret" validate:"max=128" ui:"label=Shared secret (moved),widget=readonly,order=209,help=Kept in a credential now; see Shared secret" secret:"true"`
	NASIdentifier  string          `json:"nas_identifier,omitempty" yaml:"nas_identifier,omitempty" validate:"max=64" ui:"label=NAS identifier,order=30"`
	GroupAttribute string          `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"omitempty,oneof=Filter-Id Class" ui:"label=Group attribute,widget=select,order=40,help=Empty is Filter-Id"`
}

func (RADIUSServer) Kind() Kind { return KindRADIUSServer }

// TACACSServer proves console logins against TACACS+ servers (PAP); the
// groups come from an authorization request for the console's service.
type TACACSServer struct {
	Meta           `yaml:",inline"`
	Enabled        bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Order          int             `json:"order,omitempty" yaml:"order,omitempty" validate:"min=0,max=1000" ui:"label=Order,order=8,help=Lower is asked first"`
	Servers        []string        `json:"servers" yaml:"servers" validate:"required,min=1,max=4,dive,hostport" ui:"label=Servers,widget=list,list=server,ordered=yes,order=10,help=host:port tried in order; without TLS TACACS+ is not encrypted so keep it on a management network"`
	Credential     Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Shared secret,widget=ref-picker,ref=credential,role=authenticates_with,order=20"`
	Secret         string          `json:"secret,omitempty" yaml:"secret,omitempty" validate:"max=128" ui:"label=Shared secret (moved),widget=readonly,order=209,help=Kept in a credential now; see Shared secret" secret:"true"`
	Service        string          `json:"service,omitempty" yaml:"service,omitempty" validate:"max=64" ui:"label=Authorization service,order=30,help=Empty is testudo"`
	GroupAttribute string          `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"max=64" ui:"label=Group attribute,order=40,help=The attribute value pair that names a group; empty is group"`
	// TLS: TACACS+ over TLS 1.3 (RFC 9887), usually on port 300.
	TLS         bool             `json:"tls,omitempty" yaml:"tls,omitempty" validate:"-" ui:"label=Over TLS,group=TLS,order=50,help=TACACS+ over TLS 1.3 (RFC 9887); servers usually listen on port 300"`
	ServerCA    string           `json:"server_ca,omitempty" yaml:"server_ca,omitempty" validate:"max=65536" ui:"label=Server authority (PEM),widget=textarea,group=TLS,order=60,help=The certificates the servers' certificates are checked against; empty is the system's"`
	Certificate Ref[Certificate] `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"-" ui:"label=Client certificate,widget=ref-picker,ref=certificate,role=signs_with,group=TLS,order=70,help=Offered to servers that ask for one"`
}

func (TACACSServer) Kind() Kind { return KindTACACSServer }

// IntelSource is a source of network intelligence: a country or AS
// database, a provider's list of its service ranges, or a threat list. Its
// importer turns the download into the one record format every consumer
// reads; the records are kept on the node and fetched again at the
// source's pace, never per lookup.
type IntelSource struct {
	Meta       `yaml:",inline"`
	Enabled    bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Importer   string          `json:"importer" yaml:"importer" validate:"required,oneof=lines csv json stix21 addresses domains urls urlhaus-csv urlhaus-csv-hosts spamhaus-drop dbip-country-csv dbip-asn-csv iptoasn mmdb aws gcp azure m365 github fastly" ui:"label=Format,widget=select,order=10,help=lines csv json and stix21 read any feed as the fields under Format say; the others are one provider's format"`
	Transport  string          `json:"transport,omitempty" yaml:"transport,omitempty" validate:"omitempty,oneof=https upload local" ui:"label=From,widget=select,order=15,help=https (empty): fetched from the URL; upload: a file sent to the source; local: the entries below"`
	URL        string          `json:"url,omitempty" yaml:"url,omitempty" validate:"omitempty,url,max=1024" ui:"label=URL,order=20,help={token} stands for the token and {yyyy} and {mm} for the month; needed when it is fetched"`
	Entries    []string        `json:"entries,omitempty" yaml:"entries,omitempty" validate:"max=4096,dive,min=1,max=2048" ui:"label=Entries,widget=list,list=indicator,order=25,help=For local: one address or network or domain or URL each"`
	Token      string          `json:"token,omitempty" yaml:"token,omitempty" validate:"max=512" ui:"label=Token (moved),widget=readonly,order=31,help=Kept in a credential now; see Credential" secret:"true"`
	Credential Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Credential,widget=ref-picker,ref=credential,role=authenticates_with,order=30,help=The key or token the source asks for; it goes into {token} in the URL or as the credential's type says"`
	Refresh    string          `json:"refresh,omitempty" yaml:"refresh,omitempty" validate:"omitempty,duration" ui:"label=Refresh,order=40,help=Empty is the format's own pace; sources are never asked more often than the format allows"`
	Category   string          `json:"category,omitempty" yaml:"category,omitempty" validate:"omitempty,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other" ui:"label=Threat category,widget=select,order=50,help=For a threat list: what its entries are"`
	Service    string          `json:"service,omitempty" yaml:"service,omitempty" validate:"max=128" ui:"label=Service,order=60,help=For a list of a service's ranges: its name such as cloudflare"`
	Confidence int             `json:"confidence,omitempty" yaml:"confidence,omitempty" validate:"min=0,max=100" ui:"label=Confidence,order=70,help=1 to 100: how sure the list is of its entries"`
	Priority   int             `json:"priority,omitempty" yaml:"priority,omitempty" validate:"min=0,max=1000" ui:"label=Priority,order=80,help=Where sources disagree on a country or an AS the lower wins"`
	License    string          `json:"license,omitempty" yaml:"license,omitempty" validate:"max=256" ui:"label=License,order=90,help=The terms the data comes under"`

	// How a generic format (lines, csv, json, stix21) reads the feed.
	ValueType      string `json:"value_type,omitempty" yaml:"value_type,omitempty" validate:"omitempty,oneof=net domain url" ui:"label=Entries are,widget=select,group=Format,order=110,help=net domain or url; empty: each told by its form"`
	ValueColumn    int    `json:"value_column,omitempty" yaml:"value_column,omitempty" validate:"min=0,max=64" ui:"label=Value column,group=Format,order=120,help=csv: the column of the value counting from 1; empty is the first"`
	CategoryColumn int    `json:"category_column,omitempty" yaml:"category_column,omitempty" validate:"min=0,max=64" ui:"label=Category column,group=Format,order=130"`
	TagsColumn     int    `json:"tags_column,omitempty" yaml:"tags_column,omitempty" validate:"min=0,max=64" ui:"label=Tags column,group=Format,order=140"`
	Delimiter      string `json:"delimiter,omitempty" yaml:"delimiter,omitempty" validate:"omitempty,oneof=comma semicolon tab pipe" ui:"label=Separator,widget=select,group=Format,order=150,help=csv: empty is a comma"`
	SkipHeader     bool   `json:"skip_header,omitempty" yaml:"skip_header,omitempty" validate:"-" ui:"label=First row is a header,group=Format,order=160"`
	JSONPath       string `json:"json_path,omitempty" yaml:"json_path,omitempty" validate:"max=256" ui:"label=JSON path,group=Format,order=170,help=json: dotted names to the values such as data.ip; empty: the document is a list of values"`
}

// Rules are what the tags cannot say: a fetched source needs its URL, a
// local one its entries, a generic format no provider's preset.
func (s *IntelSource) Rules() []FieldError {
	var out []FieldError
	switch s.Transport {
	case "", "https":
		if s.URL == "" {
			out = append(out, FieldError{Field: "url", Rule: "required", Message: "a fetched source needs its URL"})
		}
	case "local":
		if len(s.Entries) == 0 {
			out = append(out, FieldError{Field: "entries", Rule: "required", Message: "a local source needs at least one entry"})
		}
	}
	return out
}

func (IntelSource) Kind() Kind { return KindIntelSource }

// IPSPolicy runs Suricata on the node's forwarded traffic: inline, where
// what its rules drop is dropped, or on a copy, where it only reports.
// Only traffic the packet filter lets through is inspected.
type IPSPolicy struct {
	Meta             `yaml:",inline"`
	Enabled          bool                 `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Mode             string               `json:"mode" yaml:"mode" validate:"required,oneof=ips ids" ui:"label=Mode,widget=select,order=10,help=ips: inline and what the rules drop is dropped; ids: a copy is inspected and nothing is dropped"`
	Zones            []Ref[Zone]          `json:"zones" yaml:"zones" validate:"required,min=1,max=32" ui:"label=Zones,widget=ref-picker,ref=zone,role=protects,order=20,help=Forwarded traffic from or to these zones is inspected"`
	FailClosed       bool                 `json:"fail_closed,omitempty" yaml:"fail_closed,omitempty" validate:"-" ui:"label=Fail closed,order=30,help=Without it traffic passes uninspected while Suricata is down or cannot keep up"`
	Threads          int                  `json:"threads,omitempty" yaml:"threads,omitempty" validate:"min=0,max=16" ui:"label=Workers,order=40,help=Queues and workers for ips; empty is 1"`
	Queue            int                  `json:"queue,omitempty" yaml:"queue,omitempty" validate:"min=0,max=65000" ui:"label=First queue,order=50,help=The first NFQUEUE number; empty is 0"`
	RuleSources      []Ref[IPSRuleSource] `json:"rule_sources,omitempty" yaml:"rule_sources,omitempty" validate:"max=16" ui:"label=Rule sources,widget=ref-picker,ref=ips_rule_source,role=uses,order=60"`
	Drop             []string             `json:"drop,omitempty" yaml:"drop,omitempty" validate:"max=256,dive,min=3,max=256" ui:"label=Drop,widget=list,list=text,order=70,help=Rules that drop in ips mode: all or sid:<n> or classtype:<name> or msg:<prefix>; the others alert"`
	Disable          []string             `json:"disable,omitempty" yaml:"disable,omitempty" validate:"max=1024,dive,min=3,max=256" ui:"label=Disable,widget=list,list=text,order=80,help=Rules that do not run: sid:<n> or classtype:<name> or msg:<prefix>"`
	Enable           []string             `json:"enable,omitempty" yaml:"enable,omitempty" validate:"max=1024,dive,min=3,max=256" ui:"label=Enable,widget=list,list=text,order=90,help=Rules the source ships turned off that run here"`
	ThreatCategories []string             `json:"threat_categories,omitempty" yaml:"threat_categories,omitempty" validate:"max=16,dive,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other" ui:"label=Threat domains,widget=multi-select,order=100,help=Domains the intelligence sources list in these categories are looked for in DNS questions and TLS server names and HTTP hosts"`
	HomeNets         []string             `json:"home_nets,omitempty" yaml:"home_nets,omitempty" validate:"max=64,dive,cidr" ui:"label=Home networks,widget=list,list=address,order=110,help=Empty is the private ranges"`
}

func (IPSPolicy) Kind() Kind { return KindIPSPolicy }

// IPSRuleSource is a published rule set for Suricata, kept on the node and
// fetched again at its pace (Emerging Threats Open, for example).
type IPSRuleSource struct {
	Meta       `yaml:",inline"`
	Enabled    bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	URL        string          `json:"url" yaml:"url" validate:"required,url,max=1024" ui:"label=URL,order=10,help=A .rules file or an archive of them; {token} stands for the token"`
	Token      string          `json:"token,omitempty" yaml:"token,omitempty" validate:"max=512" ui:"label=Token (moved),widget=readonly,order=21,help=Kept in a credential now; see Credential" secret:"true"`
	Credential Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Credential,widget=ref-picker,ref=credential,role=authenticates_with,order=20,help=An oinkcode or access token if the source needs one"`
	Refresh    string          `json:"refresh,omitempty" yaml:"refresh,omitempty" validate:"omitempty,duration" ui:"label=Refresh,order=30,help=Empty is daily; never more often than hourly"`
	License    string          `json:"license,omitempty" yaml:"license,omitempty" validate:"max=256" ui:"label=License,order=40"`
}

func (IPSRuleSource) Kind() Kind { return KindIPSRuleSource }

// AppRule accepts or drops connections by what the IPS recognises on them:
// the application and the server name the client asks for (TLS and QUIC
// server names, HTTP hosts). It runs on the nodes whose IPS inspects the
// traffic inline. An accept wins over a drop, and the connection it
// accepts skips the IPS's other rules.
type AppRule struct {
	Meta            `yaml:",inline"`
	Enabled         bool     `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Action          string   `json:"action" yaml:"action" validate:"required,oneof=accept drop" ui:"label=Action,widget=select,order=10,help=accept wins over drop and the connection skips the other IPS rules"`
	Applications    []string `json:"applications,omitempty" yaml:"applications,omitempty" validate:"max=32,dive,oneof=http http2 tls quic ssh dns ftp tftp smtp imap smb dcerpc nfs ntp ike krb5 dhcp snmp sip rfb rdp telnet mqtt bittorrent-dht" ui:"label=Applications,widget=multi-select,order=20,help=Empty is any application the server names are seen in"`
	ServerNames     []string `json:"server_names,omitempty" yaml:"server_names,omitempty" validate:"max=256,dive,fqdn_or_wildcard" ui:"label=Server names,widget=list,list=domain,order=30,help=example.com matches it and its subdomains; *.example.com only the subdomains; looked for in TLS and QUIC server names and HTTP hosts"`
	Source          []ObjRef `json:"source,omitempty" yaml:"source,omitempty" validate:"max=64" ui:"label=Source,widget=ref-picker,ref=alias|host|host_group,role=matches_from,group=Match,order=40,help=Aliases of addresses: hosts and networks and URL tables and intel and users; empty is any"`
	SourceNets      []string `json:"source_nets,omitempty" yaml:"source_nets,omitempty" validate:"max=64,dive,cidr_or_ip" ui:"label=Source networks,widget=list,list=address,group=Match,order=41"`
	Destination     []ObjRef `json:"destination,omitempty" yaml:"destination,omitempty" validate:"max=64" ui:"label=Destination,widget=ref-picker,ref=alias|host|host_group,role=matches_to,group=Match,order=50,help=Aliases of addresses: hosts and networks and URL tables and intel and users; empty is any"`
	DestinationNets []string `json:"destination_nets,omitempty" yaml:"destination_nets,omitempty" validate:"max=64,dive,cidr_or_ip" ui:"label=Destination networks,widget=list,list=address,group=Match,order=51"`
}

func (AppRule) Kind() Kind { return KindAppRule }

// XDPFilter drops packets from the networks of its aliases in the driver,
// before the packet filter and connection tracking see them: the first
// line against floods from hostile networks. It lets everything through
// again when Testudo stops.
type XDPFilter struct {
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Interfaces []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=16" ui:"widget=ref-picker,ref=interface,role=runs_on,label=Interfaces,order=10,help=Usually the uplinks"`
	Mode       string           `json:"mode,omitempty" yaml:"mode,omitempty" validate:"omitempty,oneof=native generic" ui:"label=Mode,widget=select,order=20,help=native: in the driver; generic: after it on any device; empty tries native first"`
	Aliases    []ObjRef         `json:"aliases" yaml:"aliases" validate:"max=32" ui:"label=Drop from,widget=ref-picker,ref=alias|host|host_group,role=drops,order=30,help=Aliases of addresses and networks: lists and intel selections and URL tables"`
	TCPPorts   []string         `json:"tcp_ports,omitempty" yaml:"tcp_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=TCP ports,widget=list,list=port-range,order=40,help=Packets to these destination ports are dropped; only ports nothing behind the interfaces uses"`
	UDPPorts   []string         `json:"udp_ports,omitempty" yaml:"udp_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=UDP ports,widget=list,list=port-range,order=50,help=Packets to these destination ports are dropped"`
	// UDPSourcePorts are the services reflection floods come from.
	UDPSourcePorts []string `json:"udp_source_ports,omitempty" yaml:"udp_source_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=UDP source ports,widget=list,list=port-range,order=60,help=Packets from these ports are dropped: reflection floods such as 11211 (memcached) or 19 (chargen); never 53 or 123 if the node or its clients ask DNS or NTP servers outside"`
	SYNRate        int      `json:"syn_rate,omitempty" yaml:"syn_rate,omitempty" validate:"min=0,max=1000000" ui:"label=Connection attempts per second,order=70,help=TCP connection attempts one source (an IPv4 address or an IPv6 /64) may make a second; more are dropped until the next second; empty is no limit"`
}

func (XDPFilter) Kind() Kind { return KindXDPFilter }

// FenceDevice powers one node off: its server's management controller
// (Redfish) or a fence agent (IPMI, a switched power strip, a hypervisor).
// An HA pair with STONITH uses the partner's device when it takes over.
type FenceDevice struct {
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Node       Ref[ClusterNode] `json:"node" yaml:"node" validate:"required" ui:"label=Node,widget=ref-picker,ref=cluster_node,role=fences,order=10,help=The node this device powers off"`
	Type       string           `json:"type" yaml:"type" validate:"required,oneof=redfish agent" ui:"label=Type,widget=select,order=20,help=redfish: the server's controller (iDRAC or iLO or XCC and most others); agent: a fence agent of the fence-agents package"`
	Address    string           `json:"address,omitempty" yaml:"address,omitempty" validate:"required_if=Type redfish,max=512" ui:"label=Address,order=30,help=The controller's address such as https://bmc1.example; for an agent its ip option"`
	Username   string           `json:"username,omitempty" yaml:"username,omitempty" validate:"max=128" ui:"label=User,order=40"`
	Credential Ref[Credential]  `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Password,widget=ref-picker,ref=credential,role=authenticates_with,order=50"`
	Password   string           `json:"password,omitempty" yaml:"password,omitempty" validate:"max=256" ui:"label=Password (moved),widget=readonly,order=509,help=Kept in a credential now; see Password" secret:"true"`
	System     string           `json:"system,omitempty" yaml:"system,omitempty" validate:"max=256" ui:"label=Redfish system,order=60,help=Its path such as /redfish/v1/Systems/1; empty takes the controller's first"`
	CA         string           `json:"ca,omitempty" yaml:"ca,omitempty" validate:"max=65536" ui:"label=Controller authority (PEM),widget=textarea,order=70,help=What the controller's certificate is checked against; empty is the system's"`
	Insecure   bool             `json:"insecure,omitempty" yaml:"insecure,omitempty" validate:"-" ui:"label=Do not check the certificate,order=75,help=Only for a controller with a self-signed certificate on an isolated network"`
	Agent      string           `json:"agent,omitempty" yaml:"agent,omitempty" validate:"required_if=Type agent,max=64" ui:"label=Fence agent,order=80,help=Such as fence_ipmilan or fence_apc_snmp"`
	Options    []string         `json:"options,omitempty" yaml:"options,omitempty" validate:"max=32,dive,max=256" ui:"label=Agent options,widget=list,list=kv,order=90,help=The fence agent's options such as lanplus 1 or plug 4; stored as key=value"`
	Action     string           `json:"action,omitempty" yaml:"action,omitempty" validate:"omitempty,oneof=off reboot" ui:"label=Action,widget=select,order=100,help=off (the default) is confirmed before the takeover is called done; reboot is not"`
}

func (FenceDevice) Kind() Kind { return KindFenceDevice }

// CaptivePortal holds the devices on the networks of its zones until their
// user signs in on its page: with a voucher, an account of a directory,
// by accepting the terms, or by registering an email address. Until then
// they reach DHCP, DNS, the portal and the walled garden; their web
// requests are sent to the portal. A signed-in device is a user on the
// network for its session (identity aliases name it).
type CaptivePortal struct {
	Meta            `yaml:",inline"`
	Enabled         bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Zones           []Ref[Zone]     `json:"zones" yaml:"zones" validate:"required,min=1,max=16" ui:"label=Zones,widget=ref-picker,ref=zone,role=protects,order=10,help=The guest networks held at the portal"`
	Methods         []string        `json:"methods" yaml:"methods" validate:"required,min=1,max=4,dive,oneof=vouchers directory terms register" ui:"label=Sign-in,widget=multi-select,order=20,help=vouchers: codes staff hand out; directory: accounts of the console's users and directories; terms: accepting the terms; register: a code sent to an email address"`
	Port            int             `json:"port,omitempty" yaml:"port,omitempty" validate:"omitempty,min=1,max=65535" ui:"label=Port,order=30,help=Where the node serves the portal page; empty is 8008"`
	Title           string          `json:"title,omitempty" yaml:"title,omitempty" validate:"max=128" ui:"label=Title,order=40"`
	Terms           string          `json:"terms,omitempty" yaml:"terms,omitempty" validate:"max=16384" ui:"label=Terms of use,widget=textarea,order=50,help=Shown on the page; every guest accepts them when set"`
	Remediation     string          `json:"remediation,omitempty" yaml:"remediation,omitempty" validate:"max=4096" ui:"label=What to do in quarantine,widget=textarea,order=55,help=Shown to a device in network access quarantine with the reason. Such a device cannot sign in here"`
	Duration        string          `json:"duration,omitempty" yaml:"duration,omitempty" validate:"omitempty,duration" ui:"label=Session length,order=60,help=How long a sign-in lasts; empty is 8h; a voucher has its own"`
	Garden          []ObjRef        `json:"garden,omitempty" yaml:"garden,omitempty" validate:"max=16" ui:"label=Walled garden,widget=ref-picker,ref=alias|host|host_group,role=lets_through,order=70,help=Destinations guests reach before signing in"`
	DirectoryGroups []Ref[Group]    `json:"directory_groups,omitempty" yaml:"directory_groups,omitempty" validate:"max=16" ui:"label=Directory groups,widget=ref-picker,ref=group,role=admits,group=Directory,order=80,help=Only members of these groups sign in with an account; empty is every account"`
	RegisterDomains []string        `json:"register_domains,omitempty" yaml:"register_domains,omitempty" validate:"max=32,dive,fqdn_or_wildcard" ui:"label=Email domains,widget=list,list=domain,group=Registration,order=90,help=Only addresses of these domains register; empty is any"`
	SMTPServer      string          `json:"smtp_server,omitempty" yaml:"smtp_server,omitempty" validate:"omitempty,hostport" ui:"label=Mail server,group=Registration,order=100,help=host:port that sends the codes (STARTTLS when offered)"`
	SMTPUser        string          `json:"smtp_user,omitempty" yaml:"smtp_user,omitempty" validate:"max=256" ui:"label=Mail user,group=Registration,order=110"`
	SMTPCredential  Ref[Credential] `json:"smtp_credential,omitzero" yaml:"smtp_credential,omitempty" validate:"-" ui:"label=Mail password,widget=ref-picker,ref=credential,role=authenticates_with,group=Registration,order=120"`
	SMTPPassword    string          `json:"smtp_password,omitempty" yaml:"smtp_password,omitempty" validate:"max=256" ui:"label=Mail password (moved),widget=readonly,group=Registration,order=1209,help=Kept in a credential now; see Mail password" secret:"true"`
	SMTPFrom        string          `json:"smtp_from,omitempty" yaml:"smtp_from,omitempty" validate:"omitempty,email" ui:"label=Sender,group=Registration,order=130"`
}

func (CaptivePortal) Kind() Kind { return KindCaptivePortal }

// VoucherBatch is a set of voucher codes for a captive portal, made from a
// key the cluster keeps: the console shows them for printing. A code is
// good for its duration from its first use, on up to Devices devices at a
// time.
type VoucherBatch struct {
	Meta       `yaml:",inline"`
	Enabled    bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Portal     Ref[CaptivePortal] `json:"portal" yaml:"portal" validate:"required" ui:"label=Portal,widget=ref-picker,ref=captive_portal,role=belongs_to,order=10"`
	Count      int                `json:"count" yaml:"count" validate:"required,min=1,max=1000" ui:"label=Codes,order=20"`
	Duration   string             `json:"duration" yaml:"duration" validate:"required,duration" ui:"label=Duration,order=30,help=How long a code lasts from its first use such as 24h"`
	Devices    int                `json:"devices,omitempty" yaml:"devices,omitempty" validate:"omitempty,min=1,max=16" ui:"label=Devices per code,order=40,help=Empty is 1"`
	ValidUntil string             `json:"valid_until,omitempty" yaml:"valid_until,omitempty" validate:"omitempty,datetime=2006-01-02" ui:"label=Usable until,order=50,help=The last day a code can be first used such as 2027-06-30; empty is no end"`
}

func (VoucherBatch) Kind() Kind { return KindVoucherBatch }

// RolloutPolicy says how a change spreads over the cluster: which member
// tries it first (the canary) and how many members may fail to apply it
// before it is taken back everywhere.
type RolloutPolicy struct {
	Meta       `yaml:",inline"`
	CanaryNode Ref[ClusterNode] `json:"canary_node,omitzero" yaml:"canary_node,omitempty" validate:"-" ui:"label=Canary node,widget=ref-picker,ref=cluster_node,role=tries_first,order=10,help=The member that applies a change first; empty is the leader"`
	CanarySite Ref[Site]        `json:"canary_site,omitzero" yaml:"canary_site,omitempty" validate:"-" ui:"label=Canary site,widget=ref-picker,ref=site,role=tries_first,order=20,help=Or a member of this site; the first that answers"`
	MaxFailed  int              `json:"max_failed,omitempty" yaml:"max_failed,omitempty" validate:"min=0,max=64" ui:"label=Members that may fail,order=30,help=How many members may fail to apply a change before it is taken back everywhere; 0 needs all"`
}

func (RolloutPolicy) Kind() Kind { return KindRolloutPolicy }

// SAMLProvider is a SAML 2.0 identity provider the console's login page
// offers (Entra ID, AD FS, Keycloak, Okta...). Its metadata is kept in
// the model, so a login fetches nothing; the groups its answer lists map
// to the model's groups by their claim value.
type SAMLProvider struct {
	Meta              `yaml:",inline"`
	Enabled           bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	ConsoleURL        string           `json:"console_url" yaml:"console_url" validate:"required,url,max=512" ui:"label=Console address,order=10,help=This console's public address; the provider posts to it under /auth/saml/acs and reads its metadata at /auth/saml/metadata"`
	EntityID          string           `json:"entity_id,omitempty" yaml:"entity_id,omitempty" validate:"max=512" ui:"label=Entity ID,order=20,help=How the provider knows the console; empty is the metadata address"`
	IdPMetadata       string           `json:"idp_metadata" yaml:"idp_metadata" validate:"required_without=IdPMetadataURL,max=262144" ui:"label=Provider metadata (XML),widget=textarea,order=30,help=Or fetch it from an address below"`
	IdPMetadataURL    string           `json:"idp_metadata_url,omitempty" yaml:"idp_metadata_url,omitempty" validate:"omitempty,url,max=1024" ui:"label=Provider metadata address,order=31,help=Fetched daily and kept on the node; taken only signed by the certificate below"`
	IdPMetadataSigner string           `json:"idp_metadata_signer,omitempty" yaml:"idp_metadata_signer,omitempty" validate:"required_with=IdPMetadataURL,max=16384" ui:"label=Metadata signing certificate (PEM),widget=textarea,order=32,help=The certificate the provider or the federation signs its metadata with"`
	UsernameAttribute string           `json:"username_attribute,omitempty" yaml:"username_attribute,omitempty" validate:"max=256" ui:"label=User name attribute,order=40,help=Empty uses the subject's NameID"`
	GroupsAttribute   string           `json:"groups_attribute,omitempty" yaml:"groups_attribute,omitempty" validate:"max=256" ui:"label=Groups attribute,order=50,help=Empty looks for groups and memberOf and the Entra ID groups claim"`
	Certificate       Ref[Certificate] `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"-" ui:"label=Signing certificate,widget=ref-picker,ref=certificate,role=signs_with,order=60,help=Its key signs requests and decrypts assertions; empty sends requests unsigned"`
}

func (SAMLProvider) Kind() Kind { return KindSAMLProvider }

// RADIUSAccounting takes RADIUS accounting from switches and access points
// that authenticate users (802.1X) and from VPN concentrators: who is
// behind which address. Identity aliases turn that into addresses for the
// packet filter.
type RADIUSAccounting struct {
	Meta           `yaml:",inline"`
	Enabled        bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Listen         string             `json:"listen,omitempty" yaml:"listen,omitempty" validate:"omitempty,hostport" ui:"label=Listen on,order=10,help=Empty is :1813"`
	Clients        []string           `json:"clients" yaml:"clients" validate:"required,min=1,max=64,dive,cidr" ui:"label=Clients,widget=list,list=address,order=20,help=Networks of the switches and access points that report"`
	Credential     Ref[Credential]    `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Shared secret,widget=ref-picker,ref=credential,role=authenticates_with,order=30"`
	Secret         string             `json:"secret" yaml:"secret" validate:"max=128" ui:"label=Shared secret (moved),widget=readonly,order=309,help=Kept in a credential now; see Shared secret" secret:"true"`
	GroupAttribute string             `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"omitempty,oneof=Class Filter-Id" ui:"label=Group attribute,widget=select,order=40,help=Where a report carries the user's groups"`
	Directory      Ref[LDAPDirectory] `json:"directory,omitzero" yaml:"directory,omitempty" validate:"-" ui:"label=Group lookup,widget=ref-picker,ref=ldap_directory,role=looks_up,order=50,help=A directory that finds the groups of users whose report carries none"`
	SessionTimeout string             `json:"session_timeout,omitempty" yaml:"session_timeout,omitempty" validate:"omitempty,duration" ui:"label=Session timeout,order=60,help=How long a session lives without an update; empty is 12h"`
}

func (RADIUSAccounting) Kind() Kind { return KindRADIUSAcct }

// Rules refuses new and changed accounting listeners: FreeRADIUS takes all
// RADIUS traffic now (network access R9); the store moves the old ones to
// RADIUS clients that only report accounting.
func (a *RADIUSAccounting) Rules() []FieldError {
	return []FieldError{{Field: "clients", Rule: "moved",
		Message: "RADIUS accounting is received by FreeRADIUS now: add a RADIUS client with Accounting only instead"}}
}
