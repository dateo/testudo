package model

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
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

	KindFirewallPolicy  Kind = "firewall_policy"
	KindAccessResource  Kind = "access_resource"
	KindHolidayCalendar Kind = "holiday_calendar"
	KindMDMConnection   Kind = "mdm_connection"
	KindAccessPolicy    Kind = "access_policy"
	KindPolicyRoute     Kind = "policy_route"
	KindOIDCProvider    Kind = "oidc_provider"
	KindAPIToken        Kind = "api_token"
	KindWallDisplay     Kind = "wall_display"
	KindFabric          Kind = "fabric"
	KindPathPolicy      Kind = "path_policy"
	KindHAPair          Kind = "ha_pair"
	KindDHCPScope       Kind = "dhcp_scope"
	KindRouterAdvert    Kind = "router_advert"
	KindDNSResolver     Kind = "dns_resolver"
	KindDNSRecord       Kind = "dns_record"
	KindNTPService      Kind = "ntp_service"
	KindAccessGrant     Kind = "access_grant"
	KindNodeSettings    Kind = "node_settings"
	KindBond            Kind = "bond"
	KindBridge          Kind = "bridge"
	KindVLAN            Kind = "vlan"
	KindPPPoE           Kind = "pppoe"
	KindDHCPRelay       Kind = "dhcp_relay"
	KindDHCPv6Client    Kind = "dhcpv6_client"
	KindLogExport       Kind = "log_export"
	KindSNMPUser        Kind = "snmp_user"
	KindSNMPAgent       Kind = "snmp_agent"
	KindIPsecTunnel     Kind = "ipsec_tunnel"
	KindLDAPDirectory   Kind = "ldap_directory"
	KindRADIUSServer    Kind = "radius_server"
	KindSAMLProvider    Kind = "saml_provider"
	KindRADIUSAcct      Kind = "radius_accounting"
	KindTACACSServer    Kind = "tacacs_server"
	KindIntelSource     Kind = "intel_source"
	KindIPSPolicy       Kind = "ips_policy"
	KindIPSRuleSource   Kind = "ips_rule_source"
	KindAppRule         Kind = "app_rule"
	KindXDPFilter       Kind = "xdp_filter"
	KindRolloutPolicy   Kind = "rollout_policy"
	KindFenceDevice     Kind = "fence_device"
	KindCaptivePortal   Kind = "captive_portal"
	KindVoucherBatch    Kind = "voucher_batch"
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
	register("holiday-calendars", "Holiday calendar", "access/calendars", allLevels, func() Entity { return &HolidayCalendar{} })
	register("mdm-connections", "MDM connection", "access/mdm", allLevels, func() Entity { return &MDMConnection{} })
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
	// A site's front desk makes the vouchers of its site (#154).
	register("voucher-batches", "Guest vouchers", "access/vouchers", globalOrSite, func() Entity { return &VoucherBatch{} })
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
	_         KindDesc `kind:"name=interface,label=Interface,group=interfaces,perm=interfaces.interface,ai=read,risk=high" doc:"Interface binds a kernel network device on one node to a zone and says how it is configured: addresses, a DHCP client, the MTU, the link state. What is not set is left as the node has it; a disabled interface is not configured by Testudo at all."`
	Meta      `yaml:",inline"`
	Device    string    `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Kernel device name such as eth0,fact=1" doc:"Kernel device name such as eth0." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Zone      Ref[Zone] `json:"zone,omitzero" yaml:"zone,omitempty" validate:"-" ui:"label=Zone,widget=ref-picker,ref=zone,role=in_zone,order=20,fact=2" ref:"role=in_zone" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The zone the interface is in, which the filter rules name; empty is no zone."`
	Addresses []string  `json:"addresses,omitempty" yaml:"addresses,omitempty" validate:"max=64,dive,cidr" ui:"label=Addresses,widget=list,list=address,order=30,help=IPv4 or IPv6 in CIDR form,fact=3" doc:"IPv4 or IPv6 in CIDR form." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	DHCP      bool      `json:"dhcp,omitempty" yaml:"dhcp,omitempty" validate:"-" ui:"label=DHCP client,order=40,help=Gets an IPv4 address and routes from the network" doc:"Gets an IPv4 address and routes from the network." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Down      bool      `json:"down,omitempty" yaml:"down,omitempty" validate:"-" ui:"label=Link down,order=45,help=Takes the link down" doc:"Takes the link down." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	MTU       int       `json:"mtu,omitempty" yaml:"mtu,omitempty" validate:"omitempty,min=576,max=65535" ui:"label=MTU,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"bytes" doc:"The largest packet the interface sends; empty leaves the device's own."`
	VRF       Ref[VRF]  `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=60" ref:"role=in_vrf" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The VRF the interface belongs to; empty is the main routing table."`
	Enabled   bool      `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled interface is not configured by Testudo at all."`
}

func (Interface) Kind() Kind { return KindInterface }

// Zone groups interfaces and tunnels that share a trust level.
type Zone struct {
	_             KindDesc `kind:"name=zone,label=Zone,group=firewall,perm=firewall.zone,ai=read+propose,risk=low" doc:"Zone groups interfaces and tunnels that share a trust level."`
	Meta          `yaml:",inline"`
	DefaultAction string `json:"default_action" yaml:"default_action" validate:"required,oneof=accept drop reject" ui:"label=Default action,widget=select,order=10,help=Applied to traffic entering from this zone that no rule matches,fact=1" doc:"Applied to traffic entering from this zone that no rule matches." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	IntraZone     bool   `json:"intra_zone,omitempty" yaml:"intra_zone,omitempty" validate:"-" ui:"label=Allow traffic inside the zone,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Lets traffic between interfaces of the zone through without a rule."`
	AntiSpoof     bool   `json:"anti_spoof,omitempty" yaml:"anti_spoof,omitempty" validate:"-" ui:"label=Reverse-path check,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Drops packets whose source would not be routed back out the interface they came in on."`
}

func (Zone) Kind() Kind { return KindZone }

// Alias is a named set of hosts, networks or ports, or a set filled at run
// time: from a URL, the intelligence sources (countries, autonomous
// systems, services, threats), or the addresses of users and groups.
type Alias struct {
	_       KindDesc `kind:"name=alias,label=Alias,group=firewall,perm=firewall.alias,ai=read+propose,risk=low" doc:"Alias is a named set of hosts, networks or ports, or a set filled at run time: from a URL, the intelligence sources (countries, autonomous systems, services, threats), the addresses of users and groups, or what DNS names resolve to."`
	Meta    `yaml:",inline"`
	Type    string       `json:"type" yaml:"type" validate:"required,oneof=host network port url_table geoip identity intel fqdn" ui:"label=Type,widget=select,order=10,help=geoip: the networks of the listed countries (two-letter codes) from a country source of External data; identity: the addresses users are behind now (from RADIUS accounting and WireGuard peers); intel: networks the intelligence sources know (countries and autonomous systems and services and threats); fqdn: what DNS names resolve to now (kept current by their TTL)" doc:"Geoip: the networks of the listed countries (two-letter codes) from a country source of the intelligence sources; identity: the addresses users are behind now (from RADIUS accounting and WireGuard peers); intel: networks the intelligence sources know (countries and autonomous systems and services and threats); fqdn: the addresses DNS names resolve to now, asked again by their TTL (between 1 minute and 1 hour) and loaded without a reload." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Entries []string     `json:"entries,omitempty" yaml:"entries,omitempty" validate:"max=65536,dive,required,max=64" ui:"label=Entries,widget=list,list=alias,order=20,help=Addresses or networks or port ranges or ISO country codes depending on type; for fqdn DNS names; for identity user names and group:<group>; for intel country:DE or asn:3320 or service:aws&region:eu-central-1 or category:c2&confidence:80 or source:<source>" doc:"Addresses or networks or port ranges or ISO country codes depending on type; for fqdn DNS names; for identity user names and group:<group>; for intel country:DE or asn:3320 or service:aws&region:eu-central-1 or category:c2&confidence:80 or source:<source>." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Members []Ref[Alias] `json:"members,omitempty" yaml:"members,omitempty" validate:"max=64" ui:"label=Nested aliases,widget=ref-picker,ref=alias,role=includes,order=30" ref:"role=includes" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Other aliases whose content this one includes."`
	URL     string       `json:"url,omitempty" yaml:"url,omitempty" validate:"required_if=Type url_table,omitempty,url" ui:"label=URL,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url" doc:"The address the content of a URL table alias is fetched from."`
	Refresh string       `json:"refresh,omitempty" yaml:"refresh,omitempty" validate:"omitempty,duration" ui:"label=Refresh interval,order=50,help=For example 1h" doc:"For example 1h." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (Alias) Kind() Kind { return KindAlias }

// FilterRule is one ordered packet-filter rule. It matches From one side
// To the other (ADR P2 in docs/development/design-system/policy): zones (This firewall is a
// zone of its own), the interfaces that narrow them, addresses and
// locations; the kernel chain follows from the zones (Chains).
type FilterRule struct {
	_              KindDesc `kind:"name=filter_rule,label=Filter rule,group=firewall,perm=firewall.filter_rule,ai=read+propose,risk=high" doc:"FilterRule is one ordered packet-filter rule. It matches From one side To the other (ADR P2 in docs/development/design-system/policy): zones (This firewall is a zone of its own), the interfaces that narrow them, addresses and locations; the kernel chain follows from the zones (Chains)."`
	Meta           `yaml:",inline"`
	Sequence       int           `json:"sequence" yaml:"sequence" validate:"min=0,max=1000000" ui:"label=Order,order=10,help=Rules are evaluated from low to high" doc:"Rules are evaluated from low to high." sensitive:"none" perm:"field=order" audit:"diff" ai:"read,propose" unit:"none"`
	Enabled        bool          `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=enable" audit:"diff" ai:"read,propose" doc:"A disabled rule is kept but not rendered into the firewall."`
	Action         string        `json:"action" yaml:"action" validate:"required,oneof=accept drop reject inspect" ui:"label=Action,widget=select,order=20,fact=1,help=inspect: accept and hand to the intrusion prevention while it runs" doc:"Inspect: accept and hand to the intrusion prevention while it runs." sensitive:"none" perm:"field=action" audit:"diff" ai:"read,propose"`
	FromZones      []Ref[Zone]   `json:"from_zones,omitempty" yaml:"from_zones,omitempty" validate:"max=32" ui:"label=From zones,widget=ref-picker,ref=zone,role=matches_from,group=From,order=40,fact=2,help=Empty is any zone; This firewall for traffic the firewall sends" doc:"Empty is any zone; This firewall for traffic the firewall sends." ref:"role=matches_from" sensitive:"none" perm:"field=from" audit:"diff" ai:"read,propose"`
	FromInterfaces []ObjRef      `json:"from_interfaces,omitempty" yaml:"from_interfaces,omitempty" validate:"max=32" ui:"label=From interfaces,widget=ref-picker,ref=interface|wg_tunnel,role=arrives_on,group=From,order=45,help=Narrow the zones they belong to: traffic arriving on these interfaces" doc:"Narrow the zones they belong to: traffic arriving on these interfaces." ref:"role=arrives_on" sensitive:"none" perm:"field=from" audit:"diff" ai:"read,propose"`
	FromAddresses  []Match       `json:"from_addresses,omitempty" yaml:"from_addresses,omitempty" validate:"max=64" ui:"label=From addresses,widget=match-picker,ref=alias|host|host_group,literals=address,role=matches_from,group=From,order=50,help=Hosts and groups and lists or typed addresses and networks; empty is any" doc:"Hosts and groups and lists or typed addresses and networks; empty is any." sensitive:"none" perm:"field=from" audit:"diff" ai:"read,propose"`
	FromIdentities []ObjRef      `json:"from_identities,omitempty" yaml:"from_identities,omitempty" validate:"max=64" ui:"label=Users and groups,widget=ref-picker,ref=user|group|wg_peer,role=matches_from,group=From,order=52,help=Only traffic Testudo can tie to one of these; traffic without a known user does not match" doc:"Only traffic Testudo can tie to one of these; traffic without a known user does not match." ref:"role=matches_from" sensitive:"none" perm:"field=from" audit:"diff" ai:"read,propose"`
	FromLocations  *Locations    `json:"from_locations,omitempty" yaml:"from_locations,omitempty" validate:"omitempty" ui:"label=From locations,group=From,order=55,help=Countries regions and autonomous systems of the source address" doc:"Countries regions and autonomous systems of the source address." sensitive:"none" perm:"field=from" audit:"diff" ai:"read,propose"`
	ToZones        []Ref[Zone]   `json:"to_zones,omitempty" yaml:"to_zones,omitempty" validate:"max=32" ui:"label=To zones,widget=ref-picker,ref=zone,role=matches_to,group=To,order=60,fact=3,help=Empty is any zone; This firewall for traffic addressed to the firewall" doc:"Empty is any zone; This firewall for traffic addressed to the firewall." ref:"role=matches_to" sensitive:"none" perm:"field=to" audit:"diff" ai:"read,propose"`
	ToInterfaces   []ObjRef      `json:"to_interfaces,omitempty" yaml:"to_interfaces,omitempty" validate:"max=32" ui:"label=To interfaces,widget=ref-picker,ref=interface|wg_tunnel,role=leaves_on,group=To,order=65,help=Narrow the zones they belong to: traffic leaving on these interfaces" doc:"Narrow the zones they belong to: traffic leaving on these interfaces." ref:"role=leaves_on" sensitive:"none" perm:"field=to" audit:"diff" ai:"read,propose"`
	ToAddresses    []Match       `json:"to_addresses,omitempty" yaml:"to_addresses,omitempty" validate:"max=64" ui:"label=To addresses,widget=match-picker,ref=alias|host|host_group,literals=address,role=matches_to,group=To,order=70,help=Hosts and groups and lists or typed addresses and networks; empty is any" doc:"Hosts and groups and lists or typed addresses and networks; empty is any." sensitive:"none" perm:"field=to" audit:"diff" ai:"read,propose"`
	ToLocations    *Locations    `json:"to_locations,omitempty" yaml:"to_locations,omitempty" validate:"omitempty" ui:"label=To locations,group=To,order=75,help=Countries regions and autonomous systems of the destination address" doc:"Countries regions and autonomous systems of the destination address." sensitive:"none" perm:"field=to" audit:"diff" ai:"read,propose"`
	Protocol       string        `json:"protocol" yaml:"protocol" validate:"required,oneof=any tcp udp icmp icmpv6" ui:"label=Protocol,widget=select,group=Match,order=80" sensitive:"none" perm:"field=match" audit:"diff" ai:"read,propose" doc:"The protocol matched: any, tcp, udp, icmp or icmpv6."`
	Services       []Match       `json:"services,omitempty" yaml:"services,omitempty" validate:"max=64" ui:"label=Services,widget=match-picker,ref=service|service_group|alias,literals=port,role=matches_ports,group=Match,order=90,fact=4,help=Services and service groups or typed ports and ranges such as 8000-8100 with the rule's protocol" doc:"Services and service groups or typed ports and ranges such as 8000-8100 with the rule's protocol." sensitive:"none" perm:"field=match" audit:"diff" ai:"read,propose"`
	States         []string      `json:"states,omitempty" yaml:"states,omitempty" validate:"max=4,dive,oneof=new established related invalid" ui:"label=Connection states,widget=multi-select,group=Options,order=100" sensitive:"none" perm:"field=match" audit:"diff" ai:"read,propose" doc:"The connection states matched; empty matches every state."`
	Tunnel         Ref[WGTunnel] `json:"tunnel,omitzero" yaml:"tunnel,omitempty" validate:"-" ui:"label=Only via tunnel,widget=ref-picker,ref=wg_tunnel,role=through,group=Options,order=110" ref:"role=through" sensitive:"none" perm:"field=match" audit:"diff" ai:"read,propose" doc:"Matches only traffic that came through this WireGuard tunnel."`
	Log            bool          `json:"log,omitempty" yaml:"log,omitempty" validate:"-" ui:"label=Log matches,group=Options,order=120" sensitive:"none" perm:"field=logging" audit:"diff" ai:"read,propose" doc:"Logs every packet the rule matches."`
	RateLimit      string        `json:"rate_limit,omitempty" yaml:"rate_limit,omitempty" validate:"omitempty,ratelimit" ui:"label=Rate limit,group=Options,order=130,help=For example 10/second" doc:"For example 10/second." sensitive:"none" perm:"field=options" audit:"diff" ai:"read"`
	Mark           uint32        `json:"mark,omitempty" yaml:"mark,omitempty" validate:"-" ui:"label=Firewall mark,group=Options,order=140,help=Used by policy routing" doc:"Used by policy routing." sensitive:"none" perm:"field=options" audit:"diff" ai:"read" unit:"none"`
	// EndsAt makes the rule temporary (ADR O7): it stops matching at this
	// time and stays in the model, marked Ended, until it is deleted or
	// extended.
	EndsAt   *time.Time `json:"ends_at,omitempty" yaml:"ends_at,omitempty" validate:"-" ui:"label=Ends,widget=datetime,group=Options,order=150,help=A temporary rule stops matching at this time and stays here marked Ended" doc:"EndsAt makes the rule temporary (ADR O7): it stops matching at this time and stays in the model, marked Ended, until it is deleted or extended." sensitive:"none" perm:"field=schedule" audit:"diff" ai:"read" format:"datetime"`
	SynProxy bool       `json:"syn_proxy,omitempty" yaml:"syn_proxy,omitempty" validate:"-" ui:"label=SYN proxy,group=Options,order=145,help=The firewall completes the TCP handshake itself and connects to the server only for clients that complete it: against floods from spoofed addresses; for accept rules over tcp with destination addresses and ports; while a rule uses it the kernel no longer picks up TCP connections it did not see begin" doc:"The firewall completes the TCP handshake itself and connects to the server only for clients that complete it: against floods from spoofed addresses; for accept rules over tcp with destination addresses and ports; while a rule uses it the kernel no longer picks up TCP connections it did not see begin." sensitive:"none" perm:"field=options" audit:"diff" ai:"read"`
	Owner    string     `json:"owner,omitempty" yaml:"owner,omitempty" validate:"max=128" ui:"label=Owner,widget=readonly,group=Options,order=150" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"What made the rule (a grant, a wizard, a policy set); empty when a person did. Set by the server."`
	Tags     []string   `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=16,dive,objname" ui:"label=Purpose tags,widget=list,list=text,order=8,help=What the rule is for such as pci or backup; the rule table filters by them" doc:"What the rule is for such as pci or backup; the rule table filters by them." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Ticket   string     `json:"ticket,omitempty" yaml:"ticket,omitempty" validate:"max=128" ui:"label=Ticket,order=9,help=The change request or ticket the rule answers" doc:"The change request or ticket the rule answers." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

// Locations is one side's location match (ADR P3): countries, regions and
// autonomous systems, included or excluded.
type Locations struct {
	Mode      string           `json:"mode,omitempty" yaml:"mode,omitempty" validate:"omitempty,oneof=include exclude" ui:"label=Match,widget=select,order=10,help=include: only from or to these; exclude: not from or to these" doc:"Include: only from or to these; exclude: not from or to these." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Countries []string         `json:"countries,omitempty" yaml:"countries,omitempty" validate:"max=256,dive,country" ui:"label=Countries,widget=list,list=text,order=20,help=ISO 3166-1 codes such as DE" doc:"ISO 3166-1 codes such as DE." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Regions   []Ref[GeoRegion] `json:"regions,omitempty" yaml:"regions,omitempty" validate:"max=32" ui:"label=Regions,widget=ref-picker,ref=geo_region,role=located_in,order=30" ref:"role=located_in" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Geographic regions matched, by their countries."`
	ASNs      []string         `json:"asns,omitempty" yaml:"asns,omitempty" validate:"max=256,dive,asn" ui:"label=Networks (AS),widget=list,list=asn,order=40,help=Autonomous systems such as AS14061" doc:"Autonomous systems such as AS14061." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// ExcludeNetworkKinds keeps out the networks of these kinds, whatever
	// the mode (ADR 0032, E10): "Not from: hosting networks".
	ExcludeNetworkKinds []string `json:"exclude_network_kinds,omitempty" yaml:"exclude_network_kinds,omitempty" validate:"max=5,dive,oneof=hosting cloud access business education" ui:"label=Not from these network kinds,widget=multi-select,order=50,help=Hosting and cloud networks are servers anyone can rent: leaving them out keeps a country's or network's rule to its people" doc:"Network kinds whose addresses the rule leaves out on this side, whatever the mode: their ranges come from the external data (the cloud providers, a curated hosting list, PeeringDB when it is on, licensed databases)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read,propose"`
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
// From block (ADR I3 in docs/development/design-system/identity), never an object.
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
	_           KindDesc `kind:"name=nat_rule,label=NAT rule,group=firewall,perm=firewall.nat_rule,ai=read,risk=high" doc:"NATRule is a destination, source, masquerade or one-to-one translation."`
	Meta        `yaml:",inline"`
	Enabled     bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=enable" audit:"diff" ai:"read" doc:"A disabled rule is kept but not rendered."`
	Sequence    int            `json:"sequence" yaml:"sequence" validate:"min=0,max=1000000" ui:"label=Order,order=10" sensitive:"none" perm:"field=order" audit:"diff" ai:"read" unit:"none" doc:"Where the rule stands; the lowest number is checked first."`
	Type        string         `json:"type" yaml:"type" validate:"required,oneof=dnat snat masquerade one_to_one" ui:"label=Type,widget=select,order=20,fact=1" sensitive:"none" perm:"field=translation" audit:"diff" ai:"read" doc:"The translation: dnat, snat, masquerade or one_to_one."`
	Interface   Ref[Interface] `json:"interface,omitzero" yaml:"interface,omitempty" validate:"-" ui:"label=Interface,widget=ref-picker,ref=interface,role=translates_on,order=30,fact=2" ref:"role=translates_on" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" doc:"The interface the translation happens on; empty takes the zone's."`
	Zone        Ref[Zone]      `json:"zone,omitzero" yaml:"zone,omitempty" validate:"-" ui:"label=Zone,widget=ref-picker,ref=zone,role=translates_on,order=31" ref:"role=translates_on" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" doc:"The zone whose interfaces the translation happens on."`
	Protocol    string         `json:"protocol" yaml:"protocol" validate:"required,oneof=any tcp udp" ui:"label=Protocol,widget=select,order=40" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" doc:"The protocol matched: any, tcp or udp."`
	SourceNets  []string       `json:"source_nets,omitempty" yaml:"source_nets,omitempty" validate:"max=64,dive,cidr_or_ip" ui:"label=Source networks,widget=list,list=address,order=50" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" format:"ip-or-cidr" doc:"The source networks matched; empty matches any."`
	Destination string         `json:"destination,omitempty" yaml:"destination,omitempty" validate:"omitempty,cidr_or_ip" ui:"label=Original destination,order=60,fact=3" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" format:"ip-or-cidr" doc:"The original destination matched; empty matches any."`
	Port        string         `json:"port,omitempty" yaml:"port,omitempty" validate:"omitempty,portrange" ui:"label=Original port,order=70" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" format:"port-range" doc:"The original destination port matched; empty matches any."`
	TranslateTo string         `json:"translate_to,omitempty" yaml:"translate_to,omitempty" validate:"omitempty,cidr_or_ip" ui:"label=Translate to,order=80,fact=4" sensitive:"none" perm:"field=translation" audit:"diff" ai:"read" format:"ip-or-cidr" doc:"The address the traffic is translated to; empty for masquerade or with a host."`
	// TranslateHost is the host a port forward leads to (I3 of
	// docs/decisions/0033-journeys.md): its address is the translation's
	// and follows it.
	TranslateHost Ref[Host] `json:"translate_host,omitzero" yaml:"translate_host,omitempty" validate:"-" ui:"label=Translate to host,widget=ref-picker,ref=host,role=forwards_to,order=85,help=Instead of an address: the host's address and it follows the host" ref:"role=forwards_to" sensitive:"none" perm:"field=translation" audit:"diff" ai:"read" doc:"Instead of an address: the host's address and it follows the host."`
	TranslatePort string    `json:"translate_port,omitempty" yaml:"translate_port,omitempty" validate:"omitempty,portrange" ui:"label=Translated port,order=90" sensitive:"none" perm:"field=translation" audit:"diff" ai:"read" format:"port-range" doc:"The port the destination is changed to; empty keeps it."`
	Reflection    bool      `json:"reflection,omitempty" yaml:"reflection,omitempty" validate:"-" ui:"label=NAT reflection,order=100,help=Make the forward reachable from inside" doc:"Make the forward reachable from inside." sensitive:"none" perm:"field=translation" audit:"diff" ai:"read"`
}

func (NATRule) Kind() Kind { return KindNATRule }

// Gateway is a next hop that can be monitored and grouped for multi-WAN.
type Gateway struct {
	_         KindDesc `kind:"name=gateway,label=Gateway,group=routing,perm=routing.gateway,ai=read+propose,risk=medium" doc:"Gateway is a next hop that can be monitored and grouped for multi-WAN."`
	Meta      `yaml:",inline"`
	Enabled   bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled gateway is not used for routes."`
	Interface Ref[Interface] `json:"interface" yaml:"interface" validate:"required" ui:"label=Interface,widget=ref-picker,ref=interface,role=reached_on,order=10,fact=2" ref:"role=reached_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interface the gateway is reached on."`
	Address   string         `json:"address" yaml:"address" validate:"required,ip" ui:"label=Address,order=20,fact=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip" doc:"The gateway's address on its interface."`
	VRF       Ref[VRF]       `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=30" ref:"role=in_vrf" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The VRF the gateway routes for; empty is the main table."`
	Monitor   string         `json:"monitor,omitempty" yaml:"monitor,omitempty" validate:"omitempty,ip" ui:"label=Monitor address,order=40,help=Probed to decide whether the gateway is up" doc:"Probed to decide whether the gateway is up." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	Group     string         `json:"group,omitempty" yaml:"group,omitempty" validate:"omitempty,objname" ui:"label=Gateway group,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Gateways of one group share the traffic (the lowest tier) or back each other up (higher tiers); empty is a group of its own."`
	Priority  int            `json:"priority,omitempty" yaml:"priority,omitempty" validate:"min=0,max=255" ui:"label=Tier,order=60,help=Lower tiers are preferred; equal tiers balance" doc:"Lower tiers are preferred; equal tiers balance." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Weight    int            `json:"weight,omitempty" yaml:"weight,omitempty" validate:"min=0,max=255" ui:"label=Weight (not used),widget=readonly,order=70,help=Not used: the gateways of a group's lowest tier share the traffic equally; a higher tier is the backup" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" readonly:"true" deprecated:"replaced_by=priority" doc:"Not used: the gateways of one tier share the traffic equally (FRR's static routes carry no weight), and a backup is a gateway of a higher tier."`
}

func (Gateway) Kind() Kind { return KindGateway }

// Route is a static route.
type Route struct {
	_            KindDesc `kind:"name=route,label=Static route,group=routing,perm=routing.route,ai=read+propose,risk=low" doc:"Route is a static route."`
	Meta         `yaml:",inline"`
	Enabled      bool         `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled route is kept but not configured."`
	Destination  string       `json:"destination" yaml:"destination" validate:"required,cidr" ui:"label=Destination,order=10,fact=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr" doc:"The network the route leads to."`
	Gateway      Ref[Gateway] `json:"gateway,omitzero" yaml:"gateway,omitempty" validate:"required_without=GatewayGroup" ui:"label=Gateway,widget=ref-picker,ref=gateway,role=routes_via,order=20,fact=2" ref:"role=routes_via" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The gateway the route goes through; set it or a gateway group."`
	GatewayGroup string       `json:"gateway_group,omitempty" yaml:"gateway_group,omitempty" validate:"omitempty,objname,excluded_with=Gateway" ui:"label=Gateway group,order=25,help=Use the healthy gateways of this group instead of one gateway; the lowest tier wins and equal tiers share the load" doc:"Use the healthy gateways of this group instead of one gateway; the lowest tier wins and equal tiers share the load." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	VRF          Ref[VRF]     `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=30" ref:"role=in_vrf" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The VRF the route is in; empty is the main table."`
	Metric       int          `json:"metric,omitempty" yaml:"metric,omitempty" validate:"min=0,max=65535" ui:"label=Metric,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"The route's preference; the lowest metric wins. Empty is 0."`
}

func (Route) Kind() Kind { return KindRoute }

// BGPNeighbor is one BGP session.
type BGPNeighbor struct {
	_                 KindDesc `kind:"name=bgp_neighbor,label=BGP neighbor,group=routing,perm=routing.bgp_neighbor,ai=read+propose,risk=medium" doc:"BGPNeighbor is one BGP session."`
	Meta              `yaml:",inline"`
	Enabled           bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled neighbor is kept but not configured."`
	LocalAS           uint32          `json:"local_as" yaml:"local_as" validate:"required,min=1" ui:"label=Local AS,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count" doc:"The AS number this router speaks for in the session."`
	RemoteAS          uint32          `json:"remote_as" yaml:"remote_as" validate:"required,min=1" ui:"label=Remote AS,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count" doc:"The neighbor's AS number; the same as the local AS makes it an iBGP session."`
	Address           string          `json:"address" yaml:"address" validate:"required,ip" ui:"label=Neighbor address,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip" doc:"The neighbor's address the BGP session is made with."`
	VRF               Ref[VRF]        `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=40" ref:"role=in_vrf" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The VRF the session runs in; empty is the main routing table."`
	UpdateSource      Ref[Interface]  `json:"update_source,omitzero" yaml:"update_source,omitempty" validate:"-" ui:"label=Update source,widget=ref-picker,ref=interface,role=speaks_from,order=50" ref:"role=speaks_from" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interface whose address the session is made from; empty lets the kernel choose."`
	BFD               bool            `json:"bfd,omitempty" yaml:"bfd,omitempty" validate:"-" ui:"label=BFD,order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Watches the path with BFD, so a failure takes the session down within a second."`
	RRClient          bool            `json:"rr_client,omitempty" yaml:"rr_client,omitempty" validate:"-" ui:"label=Route reflector client,order=70" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Treats the neighbor as a route reflector client (iBGP)."`
	PrefixListIn      []string        `json:"prefix_list_in,omitempty" yaml:"prefix_list_in,omitempty" validate:"max=256,dive,cidr" ui:"label=Accepted prefixes,widget=list,list=address,order=80" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr" doc:"Prefixes accepted from the neighbor; empty accepts none unless a route map says otherwise."`
	PrefixListOut     []string        `json:"prefix_list_out,omitempty" yaml:"prefix_list_out,omitempty" validate:"max=256,dive,cidr" ui:"label=Announced prefixes,widget=list,list=address,order=90" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr" doc:"Prefixes announced to the neighbor; empty announces only what is originated."`
	Announce          []string        `json:"announce,omitempty" yaml:"announce,omitempty" validate:"max=256,dive,cidr" ui:"label=Networks to originate,widget=list,list=address,order=95,help=Announced by this router when they are in its routing table" doc:"Announced by this router when they are in its routing table." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	Communities       []string        `json:"communities,omitempty" yaml:"communities,omitempty" validate:"max=32,dive,community" ui:"label=Communities,widget=list,list=text,order=100" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"BGP communities attached to the routes announced to this neighbor."`
	SessionCredential Ref[Credential] `json:"session_credential,omitzero" yaml:"session_credential,omitempty" validate:"-" ui:"label=Session password,widget=ref-picker,ref=credential,role=authenticates_with,order=110" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential holding the session's TCP MD5 password; empty uses none."`
	SessionSecret     string          `json:"session_secret,omitempty" yaml:"session_secret,omitempty" validate:"max=80" ui:"label=Session password (moved),widget=readonly,order=1109,help=Kept in a credential now; see Session password" secret:"true" doc:"Kept in a credential now; see Session password." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=session_credential"`
	HoldTimeSecond    int             `json:"hold_time_seconds,omitempty" yaml:"hold_time_seconds,omitempty" validate:"omitempty,min=3,max=65535" ui:"label=Hold time (s),order=120" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"s" doc:"How long without a message before the session is declared down; empty takes FRR's default (180 s)."`
}

func (BGPNeighbor) Kind() Kind { return KindBGPNeighbor }

// OSPFArea is an OSPFv2/v3 area and the interfaces in it.
type OSPFArea struct {
	_          KindDesc `kind:"name=ospf_area,label=OSPF area,group=routing,perm=routing.ospf_area,ai=read+propose,risk=medium" doc:"OSPFArea is an OSPFv2/v3 area and the interfaces in it."`
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled area is not configured."`
	Area       string           `json:"area" yaml:"area" validate:"required,ospfarea" ui:"label=Area ID,order=10,help=Dotted quad or number" doc:"Dotted quad or number." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Interfaces []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=64" ui:"label=Interfaces,widget=ref-picker,ref=interface,role=runs_on,order=20" ref:"role=runs_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interfaces OSPF runs on in this area."`
	VRF        Ref[VRF]         `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=30" ref:"role=in_vrf" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The VRF the area routes for; empty is the main table."`
	Stub       bool             `json:"stub,omitempty" yaml:"stub,omitempty" validate:"-" ui:"label=Stub area,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Makes the area a stub: no external routes are flooded into it."`
	IPv6       bool             `json:"ipv6,omitempty" yaml:"ipv6,omitempty" validate:"-" ui:"label=OSPFv3,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Runs OSPFv3 for IPv6 instead of OSPFv2."`
}

func (OSPFArea) Kind() Kind { return KindOSPFArea }

// VRF is a routing instance.
type VRF struct {
	_     KindDesc `kind:"name=vrf,label=VRF,group=routing,perm=routing.vrf,ai=read+propose,risk=medium" doc:"VRF is a routing instance."`
	Meta  `yaml:",inline"`
	Table uint32 `json:"table" yaml:"table" validate:"required,min=1,max=4294967294" ui:"label=Routing table,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"The kernel routing table of the VRF."`
	// MeshSlot stretches the VRF across the fabric: every pair of sites
	// that both have it gets tunnels of its own for it.
	MeshSlot int      `json:"mesh_slot,omitempty" yaml:"mesh_slot,omitempty" validate:"min=0,max=3" ui:"label=Fabric slot,order=20,help=1 to 3 stretches the VRF across sites over tunnels of its own; 0 keeps it local" doc:"MeshSlot stretches the VRF across the fabric: every pair of sites that both have it gets tunnels of its own for it." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Networks []string `json:"networks,omitempty" yaml:"networks,omitempty" validate:"max=64,dive,cidr" ui:"label=Networks announced into the fabric,widget=list,list=address,order=30,help=Usually set per site through an override" doc:"Usually set per site through an override." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
}

func (VRF) Kind() Kind { return KindVRF }

// WGTunnel is one WireGuard device. Its private key is never part of the
// model; KeyRef names the entry in the node's secret store.
type WGTunnel struct {
	_            KindDesc `kind:"name=wg_tunnel,label=WireGuard tunnel,group=vpn,perm=vpn.wg_tunnel,ai=read,risk=high" doc:"WGTunnel is one WireGuard device. Its private key is never part of the model; KeyRef names the entry in the node's secret store."`
	Meta         `yaml:",inline"`
	Enabled      bool      `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled tunnel is kept but not configured."`
	Device       string    `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,fact=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The kernel device the tunnel is, such as wg0."`
	Mode         string    `json:"mode" yaml:"mode" validate:"required,oneof=road_warrior site_to_site" ui:"label=Mode,widget=select,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What the tunnel is for: road_warrior (people's devices) or site_to_site."`
	ListenPort   int       `json:"listen_port" yaml:"listen_port" validate:"required,min=1,max=65535" ui:"label=Listen port,order=30,fact=2" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" format:"port" doc:"The UDP port the tunnel listens on."`
	Addresses    []string  `json:"addresses" yaml:"addresses" validate:"required,min=1,max=8,dive,cidr" ui:"label=Tunnel addresses,widget=list,list=address,order=40,fact=3" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr" doc:"The tunnel's own addresses."`
	PublicKey    string    `json:"public_key" yaml:"public_key" validate:"required,wgkey" ui:"label=Public key,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"wireguard-key" doc:"The tunnel's WireGuard public key, which clients need."`
	KeyRef       string    `json:"key_ref,omitempty" yaml:"key_ref,omitempty" validate:"omitempty,objname" ui:"label=Private key entry,widget=readonly,order=60" secret:"true" sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" doc:"The entry of the node's secret store holding the tunnel's private key; the key itself never enters the model."`
	Zone         Ref[Zone] `json:"zone" yaml:"zone" validate:"required" ui:"label=Zone,widget=ref-picker,ref=zone,role=in_zone,order=70" ref:"role=in_zone" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The zone the tunnel is in, which the filter rules name."`
	MTU          int       `json:"mtu,omitempty" yaml:"mtu,omitempty" validate:"omitempty,min=1280,max=9000" ui:"label=MTU,order=80" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"bytes" doc:"The tunnel's MTU; empty takes WireGuard's default (1420)."`
	DNS          []string  `json:"dns,omitempty" yaml:"dns,omitempty" validate:"max=4,dive,ip" ui:"label=DNS servers pushed to clients,widget=list,list=address,ordered=yes,order=90" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip" doc:"The DNS servers given to clients in their configuration."`
	Endpoint     string    `json:"endpoint,omitempty" yaml:"endpoint,omitempty" validate:"omitempty,hostport" ui:"label=Public endpoint,order=95,help=host:port that clients connect to; written into client configurations" doc:"Host:port that clients connect to; written into client configurations." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port"`
	ClientRoutes []string  `json:"client_routes,omitempty" yaml:"client_routes,omitempty" validate:"max=64,dive,cidr" ui:"label=Networks reachable through the tunnel,widget=list,list=address,order=96,help=Pushed to split-tunnel clients; full-tunnel clients route everything" doc:"Pushed to split-tunnel clients; full-tunnel clients route everything." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	// GroupResources (#145): per group of its users, resources whose
	// addresses the clients of members always route into the tunnel,
	// beside their standing access and grants in force. They only route:
	// what a member may reach is still up to policies and grants.
	GroupResources []TunnelGroupResources `json:"group_resources,omitempty" yaml:"group_resources,omitempty" validate:"max=32,dive" ui:"label=Routes per group,widget=table,order=97,help=Resources whose addresses the members of a group always route into the tunnel; what they may reach is still up to policies and grants" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Per group of its users, resources whose addresses the clients of members always route into the tunnel, beside their standing access and grants in force; they only route, what a member may reach is still up to policies and grants."`
}

func (WGTunnel) Kind() Kind { return KindWGTunnel }

// TunnelGroupResources are the resources a group's members always route
// into a tunnel (#145).
type TunnelGroupResources struct {
	Group     Ref[Group]            `json:"group" yaml:"group" validate:"required" ui:"label=Group,widget=ref-picker,ref=group,role=routes_for_members_of,order=10" ref:"role=routes_for_members_of" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The group whose members get the routes."`
	Resources []Ref[AccessResource] `json:"resources" yaml:"resources" validate:"required,min=1,max=64" ui:"label=Resources,widget=ref-picker,ref=access_resource,role=routed_by,order=20" ref:"role=routed_by" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The resources whose addresses the members' clients route into the tunnel."`
}

// WGPeer is one peer of a tunnel, optionally bound to an identity.
type WGPeer struct {
	_            KindDesc `kind:"name=wg_peer,label=WireGuard peer,group=vpn,perm=vpn.wg_peer,actions=export,ai=read,risk=high" doc:"WGPeer is one peer of a tunnel, optionally bound to an identity."`
	Meta         `yaml:",inline"`
	Enabled      bool              `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled peer cannot connect."`
	Tunnel       Ref[WGTunnel]     `json:"tunnel" yaml:"tunnel" validate:"required" ui:"label=Tunnel,widget=ref-picker,ref=wg_tunnel,role=belongs_to,order=10,fact=1" ref:"role=belongs_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The tunnel the peer belongs to."`
	PublicKey    string            `json:"public_key" yaml:"public_key" validate:"required,wgkey" ui:"label=Public key,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"wireguard-key" doc:"The peer's WireGuard public key."`
	PresharedRef string            `json:"preshared_ref,omitempty" yaml:"preshared_ref,omitempty" validate:"omitempty,objname" ui:"label=Preshared key entry,widget=readonly,order=30" secret:"true" sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" doc:"The entry of the node's secret store holding the peer's preshared key; the key itself never enters the model."`
	AllowedIPs   []string          `json:"allowed_ips" yaml:"allowed_ips" validate:"required,min=1,max=64,dive,cidr" ui:"label=Allowed IPs,widget=list,list=address,order=40,fact=2" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr" doc:"The addresses the peer may send from and that are routed to it."`
	Endpoint     string            `json:"endpoint,omitempty" yaml:"endpoint,omitempty" validate:"omitempty,hostport" ui:"label=Endpoint,order=50,fact=3" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port" doc:"Where the peer is reached; empty waits for it to connect."`
	Keepalive    int               `json:"keepalive,omitempty" yaml:"keepalive,omitempty" validate:"min=0,max=65535" ui:"label=Persistent keepalive (s),order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count" doc:"Sends a keepalive this often, for peers behind NAT; 0 sends none."`
	FullTunnel   bool              `json:"full_tunnel,omitempty" yaml:"full_tunnel,omitempty" validate:"-" ui:"label=Full tunnel,order=70" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Sends all of the client's traffic through the tunnel, not only the routes of the tunnel."`
	User         Ref[User]         `json:"user,omitzero" yaml:"user,omitempty" validate:"-" ui:"label=User,widget=ref-picker,ref=user,role=belongs_to,group=Identity,order=80,fact=4" ref:"role=belongs_to" sensitive:"none" perm:"field=identity" audit:"diff" ai:"read" doc:"The person the peer belongs to; access grants for them open for this peer."`
	Device       Ref[MobileDevice] `json:"mobile_device,omitzero" yaml:"mobile_device,omitempty" validate:"-" ui:"label=Phone,widget=ref-picker,ref=mobile_device,role=belongs_to,group=Identity,order=85,help=The Testudo app's own peer on this phone (ADR 0042); unpairing the phone removes it" ref:"role=belongs_to" sensitive:"none" perm:"field=identity" audit:"diff" ai:"read" doc:"The Testudo app's own peer on this phone (ADR 0042); unpairing the phone removes it."`
	Groups       []Ref[Group]      `json:"groups,omitempty" yaml:"groups,omitempty" validate:"max=64" ui:"label=Groups,widget=ref-picker,ref=group,role=member_of,group=Identity,order=90" ref:"role=member_of" sensitive:"none" perm:"field=identity" audit:"diff" ai:"read" doc:"Groups whose filter rules apply to the peer's traffic."`
	ExpiresAt    *time.Time        `json:"expires_at,omitempty" yaml:"expires_at,omitempty" validate:"-" ui:"label=Expires,widget=datetime,order=100" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"datetime" doc:"When the peer stops working; empty never."`
}

func (WGPeer) Kind() Kind { return KindWGPeer }

// User is an identity known to the appliance. Credentials are not stored
// here: local accounts authenticate through the host, others through OIDC.
type User struct {
	_        KindDesc `kind:"name=user,label=User,group=iam,perm=iam.user,ai=read,risk=high" doc:"User is an identity known to the appliance. Credentials are not stored here: local accounts authenticate through the host, others through OIDC."`
	Meta     `yaml:",inline"`
	Username string       `json:"username" yaml:"username" validate:"required,objname" ui:"label=Username,order=10" sensitive:"personal" perm:"field=general" audit:"diff" ai:"read" doc:"The name the user signs in with."`
	Email    string       `json:"email,omitempty" yaml:"email,omitempty" validate:"omitempty,email" ui:"label=Email,order=20" sensitive:"personal" perm:"field=general" audit:"diff" ai:"read" format:"email" doc:"The user's mail address, for notifications."`
	Source   string       `json:"source" yaml:"source" validate:"required,oneof=local host oidc ldap radius tacacs saml" ui:"label=Identity source,widget=select,order=30,help=local: a password (and code) kept by Testudo on every member; host: the host's PAM stack; oidc and saml: the identity provider; ldap and radius and tacacs: a directory" doc:"Local: a password (and code) kept by Testudo on every member; host: the host's PAM stack; oidc and saml: the identity provider; ldap and radius and tacacs: a directory." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Subject  string       `json:"subject,omitempty" yaml:"subject,omitempty" validate:"max=255" ui:"label=OIDC subject,widget=readonly,order=40" sensitive:"personal" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The user's subject at the OIDC provider; set at the first sign-in."`
	Groups   []Ref[Group] `json:"groups,omitempty" yaml:"groups,omitempty" validate:"max=64" ui:"label=Groups,widget=ref-picker,ref=group,role=member_of,order=50" ref:"role=member_of" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The groups the user is a member of."`
	Roles    []Ref[Role]  `json:"roles,omitempty" yaml:"roles,omitempty" validate:"max=16" ui:"label=Roles,widget=ref-picker,ref=role,role=has_role,order=60" ref:"role=has_role" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The roles the user has directly, besides those of their groups."`
	Disabled bool         `json:"disabled,omitempty" yaml:"disabled,omitempty" validate:"-" ui:"label=Disabled,order=70" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled user cannot sign in; their sessions end."`
	// Remote marks a user a single sign-on wrote at their first sign-in
	// (ADR I1 in docs/development/design-system/identity): rules and access policies can name
	// them before they are online; without a role they get no console.
	Remote bool `json:"remote,omitempty" yaml:"remote,omitempty" validate:"-" ui:"label=Remote user,widget=readonly,order=75,help=Registered through single sign-on" doc:"Remote marks a user a single sign-on wrote at their first sign-in (ADR I1 in docs/development/design-system/identity): rules and access policies can name them before they are online; without a role they get no console." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server"`
	// MappedGroups are the groups the user's last sign-in mapped from its
	// claims (ADR I2), replaced at every sign-in; MappedAt is when.
	MappedGroups []Ref[Group] `json:"mapped_groups,omitempty" yaml:"mapped_groups,omitempty" validate:"max=128" ui:"label=Mapped groups,widget=ref-picker,ref=group,role=member_of,order=80,help=From the group mapping at the last sign-in; replaced at the next one" doc:"MappedGroups are the groups the user's last sign-in mapped from its claims (ADR I2), replaced at every sign-in; MappedAt is when." ref:"role=member_of" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	MappedAt     *time.Time   `json:"mapped_at,omitempty" yaml:"mapped_at,omitempty" validate:"-" ui:"label=Mapped at,widget=readonly,order=85" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"datetime" readonly:"true" generated:"server" doc:"When the identity provider's groups were last mapped onto the user; set by the server."`
	LastSignIn   *time.Time   `json:"last_sign_in,omitempty" yaml:"last_sign_in,omitempty" validate:"-" ui:"label=Last sign-in,widget=readonly,order=90" sensitive:"personal" perm:"field=general" audit:"diff" ai:"read" format:"datetime" readonly:"true" generated:"server" doc:"When the user last signed in; set by the server."`
}

func (User) Kind() Kind { return KindUser }

// Group is a group of users: given by the model, mapped from an identity
// provider's group (a claim value), and nested in other groups (ADR I2 in
// docs/development/design-system/identity). Its roles apply to its members.
type Group struct {
	_        KindDesc `kind:"name=group,label=Group,group=iam,perm=iam.group,ai=read,risk=high" doc:"Group is a group of users: given by the model, mapped from an identity provider's group (a claim value), and nested in other groups (ADR I2 in docs/development/design-system/identity). Its roles apply to its members."`
	Meta     `yaml:",inline"`
	Mappings []GroupMapping `json:"mappings,omitempty" yaml:"mappings,omitempty" validate:"max=32,dive" ui:"label=Mapped from,order=10,help=The identity providers' groups whose members are in this group" doc:"The identity providers' groups whose members are in this group." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	MemberOf []Ref[Group]   `json:"member_of,omitempty" yaml:"member_of,omitempty" validate:"max=32" ui:"label=Member of,widget=ref-picker,ref=group,role=member_of,order=15,help=Groups this group is in: its members are theirs too" doc:"Groups this group is in: its members are theirs too." ref:"role=member_of" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Roles    []Ref[Role]    `json:"roles,omitempty" yaml:"roles,omitempty" validate:"max=16" ui:"label=Roles,widget=ref-picker,ref=role,role=has_role,order=20" ref:"role=has_role" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The roles every member of the group has."`
}

// GroupMapping is one identity provider's group a group stands for: the
// value a sign-in reports (a groups claim, an LDAP or RADIUS group).
type GroupMapping struct {
	Source string `json:"source,omitempty" yaml:"source,omitempty" validate:"omitempty,oneof=oidc saml ldap radius tacacs portal" ui:"label=From,widget=select,order=1,help=Empty: any identity provider" doc:"Empty: any identity provider." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Value  string `json:"value" yaml:"value" validate:"required,max=255" ui:"label=Claim value,order=2,help=As the provider reports it: a name or an object ID" doc:"As the provider reports it: a name or an object ID." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Label  string `json:"label,omitempty" yaml:"label,omitempty" validate:"max=128" ui:"label=Label,order=3,help=What the value is called there (an Entra ID group's name)" doc:"What the value is called there (an Entra ID group's name)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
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
	_           KindDesc `kind:"name=role,label=Role,group=iam,perm=iam.role,ai=read,risk=high" doc:"Role is a named set of permissions of the form \"<area>:<read|write>\"."`
	Meta        `yaml:",inline"`
	Permissions []string `json:"permissions" yaml:"permissions" validate:"required,min=1,max=64,dive,permission" ui:"label=Permissions,widget=multi-select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What the role may do, as permissions (area:verb, optionally @site or @node)."`
	// RequireMFA: its members sign in with a second factor, where the
	// sign-in settings let Testudo ask for its code.
	RequireMFA bool `json:"require_mfa,omitempty" yaml:"require_mfa,omitempty" validate:"-" ui:"label=Members need a second factor,order=20,help=Its members sign in with a one-time code; which sources Testudo asks is in Sign-in settings (local users when there are none)" doc:"Its members sign in with a one-time code from an authenticator app, when they come from a source the sign-in settings let Testudo ask (local users when there are no settings). Who has none yet gets a session that can only set one up." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (Role) Kind() Kind { return KindRole }

// Certificate is a TLS certificate. The private key is not part of the
// model; KeyRef names the entry in the node's secret store.
type Certificate struct {
	_         KindDesc `kind:"name=certificate,label=Certificate,group=pki,perm=pki.certificate,ai=read,risk=high" doc:"Certificate is a TLS certificate. The private key is not part of the model; KeyRef names the entry in the node's secret store."`
	Meta      `yaml:",inline"`
	Source    string   `json:"source" yaml:"source" validate:"required,oneof=acme import internal_ca" ui:"label=Source,widget=select,order=10,help=acme: Let's Encrypt obtains and renews it. internal_ca: issued by this appliance's local authority. import: issued elsewhere" doc:"Acme: Let's Encrypt obtains and renews it. internal_ca: issued by this appliance's local authority." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Domains   []string `json:"domains" yaml:"domains" validate:"required,min=1,max=100,dive,fqdn_or_wildcard" ui:"label=Domains,widget=list,list=domain,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The names the certificate is for; a wildcard covers one label (*.example.com)."`
	Challenge string   `json:"challenge,omitempty" yaml:"challenge,omitempty" validate:"required_if=Source acme,omitempty,oneof=http-01 tls-alpn-01 dns-01" ui:"label=Let's Encrypt challenge,widget=select,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How Let's Encrypt checks the domains are ours: http-01, tls-alpn-01 or dns-01."`
	Email     string   `json:"email,omitempty" yaml:"email,omitempty" validate:"required_if=Source acme,omitempty,email" ui:"label=Let's Encrypt account email,order=32" sensitive:"personal" perm:"field=general" audit:"diff" ai:"read" format:"email" doc:"The account address Let's Encrypt writes to about expiry and problems."`
	Staging   bool     `json:"staging,omitempty" yaml:"staging,omitempty" validate:"-" ui:"label=Use the Let's Encrypt staging environment,order=33,help=For trying a setup out: no rate limits and certificates browsers do not trust" doc:"For trying a setup out: no rate limits and certificates browsers do not trust." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// Another ACME server than Let's Encrypt: a company's internal CA
	// (step-ca and the like) or a test server. Its account and keys are
	// kept apart from Let's Encrypt's.
	ACMEDirectory string `json:"acme_directory,omitempty" yaml:"acme_directory,omitempty" validate:"omitempty,url,startswith=https://,max=512" ui:"label=ACME directory,order=35,help=Empty is Let's Encrypt; another ACME server's directory URL such as https://ca.example/acme/directory" doc:"Another ACME server than Let's Encrypt: a company's internal CA (step-ca and the like) or a test server. Its account and keys are kept apart from Let's Encrypt's." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	ACMECA        string `json:"acme_ca,omitempty" yaml:"acme_ca,omitempty" validate:"omitempty,max=65536" ui:"label=ACME server's authority (PEM),widget=textarea,order=36,help=What that server's own certificate is checked against; empty takes the system's" doc:"What that server's own certificate is checked against; empty takes the system's." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	DNSProvider   string `json:"dns_provider,omitempty" yaml:"dns_provider,omitempty" validate:"omitempty,objname" ui:"label=DNS provider,order=34,help=Provider code for the DNS-01 challenge with its credentials in the proxy's environment; or name a dynamic DNS entry instead" doc:"Provider code for the DNS-01 challenge; its credentials come from the proxy's environment. A dynamic DNS entry (DNS from) is the way to give them from the model."    sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// DNSFrom names a dynamic DNS entry whose provider and credential
	// answer the DNS-01 challenge (ADR 0035, DD6).
	DNSFrom  Ref[DynamicDNS] `json:"dns_from,omitzero" yaml:"dns_from,omitempty" validate:"-" ui:"label=DNS from,widget=ref-picker,ref=dynamic_dns,role=validates_with,order=34,help=DNS-01 through a dynamic DNS entry: its provider (cloudflare or desec or rfc2136 or duckdns) and its credential; wildcards and lines with port 80 closed" ref:"role=validates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For the DNS-01 challenge: a dynamic DNS entry whose provider (cloudflare, desec, rfc2136 or duckdns) and credential set the challenge's TXT record, in place of a provider code with credentials in the proxy's environment. Its credential reaches the proxy as an environment file the privileged side writes (0600), never in the rendered configuration."`
	ChainPEM string          `json:"chain_pem,omitempty" yaml:"chain_pem,omitempty" validate:"required_if=Source import,max=65536" ui:"label=Certificate chain (PEM),widget=textarea,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The certificate and its intermediates in PEM, for an imported or issued certificate."`
	KeyRef   string          `json:"key_ref,omitempty" yaml:"key_ref,omitempty" validate:"omitempty,objname" ui:"label=Private key entry,widget=readonly,order=50" secret:"true" sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" doc:"The entry of the node's secret store holding the private key; the key itself never enters the model."`
	NotAfter *time.Time      `json:"not_after,omitempty" yaml:"not_after,omitempty" validate:"-" ui:"label=Expires,widget=readonly,order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"datetime" readonly:"true" generated:"server" doc:"When the certificate expires; set from the certificate."`
}

func (Certificate) Kind() Kind { return KindCertificate }

// LBBackend is one server in a pool.
type LBBackend struct {
	Address string    `json:"address" yaml:"address" validate:"required,hostport" ui:"label=Address,order=10,help=host:port" doc:"Host:port." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port"`
	Weight  int       `json:"weight,omitempty" yaml:"weight,omitempty" validate:"min=0,max=1000" ui:"label=Weight,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"The backend's share of connections; 0 takes it out of rotation."`
	Drain   bool      `json:"drain,omitempty" yaml:"drain,omitempty" validate:"-" ui:"label=Drain,order=30,help=Finish existing sessions and accept no new ones" doc:"Finish existing sessions and accept no new ones." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Site    Ref[Site] `json:"site,omitzero" yaml:"site,omitempty" validate:"-" ui:"label=Site,widget=ref-picker,ref=site,role=belongs_to,order=40" ref:"role=belongs_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The site the backend is at; backends of the local site are preferred."`
}

// LBHealthCheck is the active health check of a pool.
type LBHealthCheck struct {
	Type     string `json:"type" yaml:"type" validate:"required,oneof=none tcp http" ui:"label=Type,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How a backend is checked: none, a TCP connection or an HTTP request."`
	Path     string `json:"path,omitempty" yaml:"path,omitempty" validate:"required_if=Type http,omitempty,startswith=/" ui:"label=Path,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The HTTP path an http check asks for."`
	Interval string `json:"interval,omitempty" yaml:"interval,omitempty" validate:"omitempty,duration" ui:"label=Interval,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How often a backend is checked, such as 10s; empty takes 10s."`
	Timeout  string `json:"timeout,omitempty" yaml:"timeout,omitempty" validate:"omitempty,duration" ui:"label=Timeout,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How long a check waits for an answer, such as 3s; empty takes 5s."`
}

// LBBackendPool is a set of backends with a balancing policy.
type LBBackendPool struct {
	_             KindDesc `kind:"name=lb_backend_pool,label=Backend pool,group=loadbalancer,perm=loadbalancer.lb_backend_pool,actions=diagnose,ai=read+propose,risk=medium" doc:"LBBackendPool is a set of backends with a balancing policy."`
	Meta          `yaml:",inline"`
	Algorithm     string        `json:"algorithm" yaml:"algorithm" validate:"required,oneof=weighted_round_robin least_connections" ui:"label=Algorithm,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How connections are spread over the backends."`
	Backends      []LBBackend   `json:"backends,omitempty" yaml:"backends,omitempty" validate:"max=256,dive" ui:"label=Backends,widget=table,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The servers behind the pool."`
	HealthCheck   LBHealthCheck `json:"health_check" yaml:"health_check" validate:"required" ui:"label=Health check,widget=group,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How the pool checks that a backend works."`
	Sticky        bool          `json:"sticky,omitempty" yaml:"sticky,omitempty" validate:"-" ui:"label=Sticky sessions (cookie),order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Keeps a client on the same backend with a cookie."`
	ProxyProtocol string        `json:"proxy_protocol,omitempty" yaml:"proxy_protocol,omitempty" validate:"omitempty,oneof=v1 v2" ui:"label=PROXY protocol,widget=select,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Sends the client's address to the backends with the PROXY protocol v1 or v2; empty sends none."`
	// BackendTLS is how the proxy speaks to the backends: plain HTTP, or
	// HTTPS with or without checking their certificate (issue #12).
	BackendTLS string `json:"backend_tls,omitempty" yaml:"backend_tls,omitempty" validate:"omitempty,oneof=verify skip_verify" ui:"label=HTTPS to the backends,widget=select,group=Backend TLS,order=60,help=Empty: plain HTTP. verify: HTTPS with the backends' certificates checked. skip_verify: HTTPS without the check (self-signed appliances; anyone on the path can pose as the backend)" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How the proxy speaks to the backends of an HTTP service: empty is plain HTTP; verify is HTTPS with each backend's certificate checked against the backend authority (or the system's authorities) and the backend name; skip_verify is HTTPS without that check, for appliances with self-signed certificates, where anyone on the path to the backend can pose as it."`
	// BackendCA is what the backends' certificates are checked against.
	BackendCA Ref[CertificateAuthority] `json:"backend_ca,omitzero" yaml:"backend_ca,omitempty" validate:"-" ui:"label=Backend authority,widget=ref-picker,ref=certificate_authority,role=trusts,group=Backend TLS,order=61,help=With verify: the authority that issued the backends' certificates; empty takes the system's" ref:"role=trusts" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"With verify: the authority whose certificates the backends present (one of this appliance's or an external chain); empty takes the system's authorities."`
	// BackendServerName is the name sent to the backends and checked on
	// their certificates.
	BackendServerName string `json:"backend_server_name,omitempty" yaml:"backend_server_name,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Backend name,group=Backend TLS,order=62,help=With HTTPS: the name sent in SNI and checked on the certificate; empty is each backend's host" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn" doc:"With HTTPS: the name sent to the backends (SNI) and checked on their certificates; empty is each backend's host as written."`
}

func (LBBackendPool) Kind() Kind { return KindLBBackendPool }

// LBService is a listener.
type LBService struct {
	_           KindDesc `kind:"name=lb_service,label=Load balancer service,group=loadbalancer,perm=loadbalancer.lb_service,ai=read+propose,risk=medium" doc:"LBService is a listener."`
	Meta        `yaml:",inline"`
	Enabled     bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled service is not served."`
	Zone        Ref[Zone]          `json:"zone" yaml:"zone" validate:"required" ui:"label=Listen zone,widget=ref-picker,ref=zone,role=in_zone,order=10" ref:"role=in_zone" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The zone whose clients reach the service; its interfaces are where it listens."`
	Address     string             `json:"address,omitempty" yaml:"address,omitempty" validate:"omitempty,ip" ui:"label=Listen address,order=20,help=Empty means every address in the zone" doc:"Empty means every address in the zone." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	Port        int                `json:"port" yaml:"port" validate:"required,min=1,max=65535" ui:"label=Port,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" format:"port" doc:"The port the service listens on."`
	Protocol    string             `json:"protocol" yaml:"protocol" validate:"required,oneof=http https tcp udp" ui:"label=Protocol,widget=select,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What the service speaks: http, https, tcp or udp."`
	Mode        string             `json:"mode" yaml:"mode" validate:"required,oneof=proxy kernel" ui:"label=Mode,widget=select,order=50,help=kernel balances in the packet filter for high throughput" doc:"Kernel balances in the packet filter for high throughput." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	DefaultPool Ref[LBBackendPool] `json:"default_pool,omitzero" yaml:"default_pool,omitempty" validate:"-" ui:"label=Fallback pool,widget=ref-picker,ref=lb_backend_pool,role=forwards_to,order=60" ref:"role=forwards_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Where requests no router matches go; empty answers them with an error."`
	VRF         Ref[VRF]           `json:"vrf,omitzero" yaml:"vrf,omitempty" validate:"-" ui:"label=VRF,widget=ref-picker,ref=vrf,role=in_vrf,order=70" ref:"role=in_vrf" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The VRF the service listens in; empty is the main table."`
}

func (LBService) Kind() Kind { return KindLBService }

// LBRouter selects a pool for traffic arriving on a service.
type LBRouter struct {
	_             KindDesc `kind:"name=lb_router,label=Router,group=loadbalancer,perm=loadbalancer.lb_router,ai=read+propose,risk=low" doc:"LBRouter selects a pool for traffic arriving on a service."`
	Meta          `yaml:",inline"`
	Enabled       bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled router routes nothing."`
	Service       Ref[LBService]     `json:"service" yaml:"service" validate:"required" ui:"label=Service,widget=ref-picker,ref=lb_service,role=routes_for,order=10" ref:"role=routes_for" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The service whose traffic the router routes."`
	Priority      int                `json:"priority,omitempty" yaml:"priority,omitempty" validate:"min=0,max=100000" ui:"label=Priority,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"Which router wins when several match; the highest number first."`
	Hosts         []string           `json:"hosts,omitempty" yaml:"hosts,omitempty" validate:"max=100,dive,fqdn_or_wildcard" ui:"label=Host names,widget=list,list=domain,group=Match,order=30" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" doc:"The host names the router answers for; empty matches any."`
	PathPrefix    string             `json:"path_prefix,omitempty" yaml:"path_prefix,omitempty" validate:"omitempty,startswith=/" ui:"label=Path prefix,group=Match,order=40" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" doc:"The path the request must start with; empty matches any."`
	SNI           []string           `json:"sni,omitempty" yaml:"sni,omitempty" validate:"max=100,dive,fqdn_or_wildcard" ui:"label=SNI names,widget=list,list=domain,group=Match,order=50" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" doc:"The TLS server names matched when TLS passes through; empty matches any."`
	TLS           string             `json:"tls" yaml:"tls" validate:"required,oneof=none terminate passthrough" ui:"label=TLS,widget=select,order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What happens to TLS: none (plain), terminate (the proxy decrypts with the certificate) or passthrough (by SNI, still encrypted)."`
	Certificate   Ref[Certificate]   `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"required_if=TLS terminate" ui:"label=Certificate,widget=ref-picker,ref=certificate,role=signs_with,order=70" ref:"role=signs_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The certificate presented when the router terminates TLS."`
	Pool          Ref[LBBackendPool] `json:"pool" yaml:"pool" validate:"required" ui:"label=Pool,widget=ref-picker,ref=lb_backend_pool,role=forwards_to,order=80" ref:"role=forwards_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The backend pool the router forwards to."`
	Middlewares   []Ref[Middleware]  `json:"middlewares,omitempty" yaml:"middlewares,omitempty" validate:"max=16" ui:"label=Middlewares,widget=ref-picker,ref=middleware,role=uses,order=90" ref:"role=uses" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Middlewares applied to the router's requests, in order."`
	RequireGroups []Ref[Group]       `json:"require_groups,omitempty" yaml:"require_groups,omitempty" validate:"max=64" ui:"label=Require login and one of,widget=ref-picker,ref=group,role=admits,group=Identity,order=100" ref:"role=admits" sensitive:"none" perm:"field=identity" audit:"diff" ai:"read" doc:"Requires a login and membership of one of these groups; empty requires no login."`
}

func (LBRouter) Kind() Kind { return KindLBRouter }

// Middleware is a reusable request-processing step.
type Middleware struct {
	_        KindDesc `kind:"name=middleware,label=Middleware,group=loadbalancer,perm=loadbalancer.middleware,ai=read+propose,risk=low" doc:"Middleware is a reusable request-processing step."`
	Meta     `yaml:",inline"`
	Type     string            `json:"type" yaml:"type" validate:"required,oneof=headers rate_limit ip_allow_list retry circuit_breaker compress forward_auth redirect" ui:"label=Type,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What the middleware does to requests, such as rate_limit or forward_auth."`
	Settings map[string]string `json:"settings,omitempty" yaml:"settings,omitempty" validate:"max=64,dive,keys,objname,endkeys,max=1024" ui:"label=Settings,widget=key-value,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The middleware's settings by name, as its type takes them."`
}

func (Middleware) Kind() Kind { return KindMiddleware }

// Site is one location of the cluster.
type Site struct {
	_            KindDesc `kind:"name=site,label=Site,group=cluster,perm=cluster.site,ai=read+propose,risk=low" doc:"Site is one location of the cluster."`
	Meta         `yaml:",inline"`
	Location     string           `json:"location,omitempty" yaml:"location,omitempty" validate:"max=128" ui:"label=Location,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Where the site is, for people."`
	Voter        Ref[ClusterNode] `json:"voter,omitzero" yaml:"voter,omitempty" validate:"-" ui:"label=Voting node,widget=ref-picker,ref=cluster_node,role=decided_by,order=20" ref:"role=decided_by" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The node that breaks a tie in the cluster's vote for this site."`
	Witness      bool             `json:"witness,omitempty" yaml:"witness,omitempty" validate:"-" ui:"label=Witness only,order=30,help=Votes but carries no traffic" doc:"Votes but carries no traffic." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	MeshEndpoint string           `json:"mesh_endpoint,omitempty" yaml:"mesh_endpoint,omitempty" validate:"omitempty,hostport" ui:"label=Mesh endpoint,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port" doc:"The address and port the other sites reach this site's fabric at; empty when it only connects out."`
	ASN          uint32           `json:"asn,omitempty" yaml:"asn,omitempty" validate:"-" ui:"label=AS number,order=50,help=Empty uses the fabric's; sites with the same number talk iBGP" doc:"Empty uses the fabric's; sites with the same number talk iBGP." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Networks     []string         `json:"networks,omitempty" yaml:"networks,omitempty" validate:"max=64,dive,cidr" ui:"label=Networks announced into the fabric,widget=list,list=address,order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr" doc:"The networks this site announces to the other sites."`
	Hub          bool             `json:"hub,omitempty" yaml:"hub,omitempty" validate:"-" ui:"label=Hub,order=70,help=In a hub-and-spoke fabric spokes connect to hubs only" doc:"In a hub-and-spoke fabric spokes connect to hubs only." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (Site) Kind() Kind { return KindSite }

// ClusterNode is one appliance.
type ClusterNode struct {
	_            KindDesc `kind:"name=cluster_node,label=Cluster node,group=cluster,perm=cluster.cluster_node,actions=diagnose,ai=read,risk=high" doc:"ClusterNode is one appliance."`
	Meta         `yaml:",inline"`
	Site         Ref[Site] `json:"site" yaml:"site" validate:"required" ui:"label=Site,widget=ref-picker,ref=site,role=belongs_to,order=10" ref:"role=belongs_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The site the node belongs to."`
	Hostname     string    `json:"hostname" yaml:"hostname" validate:"required,hostname_rfc1123" ui:"label=Hostname,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn" doc:"The node's host name, as the node itself reports it."`
	Address      string    `json:"address" yaml:"address" validate:"required,ip" ui:"label=Cluster address,order=30,help=Address on the site mesh" doc:"Address on the site mesh." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	RouterID     string    `json:"router_id,omitempty" yaml:"router_id,omitempty" validate:"omitempty,ipv4" ui:"label=Router ID,order=35,help=For BGP and OSPF; defaults to the cluster address when that is IPv4" doc:"For BGP and OSPF; defaults to the cluster address when that is IPv4." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	VRRPPriority int       `json:"vrrp_priority,omitempty" yaml:"vrrp_priority,omitempty" validate:"min=0,max=254" ui:"label=VRRP priority,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"The node's priority in VRRP elections; the highest wins. Empty takes 100."`
	// The node's place in the fabric. The public key is filled in by the
	// node itself; its private key never leaves it.
	SyncAddress   string   `json:"sync_address,omitempty" yaml:"sync_address,omitempty" validate:"omitempty,ip" ui:"label=Address on the HA sync link,group=HA,order=45,help=Where the partner node sends connection state" doc:"The node's place in the fabric. The public key is filled in by the node itself; its private key never leaves it." sensitive:"none" perm:"field=ha" audit:"diff" ai:"read" format:"ip"`
	MeshIndex     int      `json:"mesh_index,omitempty" yaml:"mesh_index,omitempty" validate:"min=0,max=31" ui:"label=Fabric index,group=Fabric,order=50,help=1 to 31 and unique; decides the tunnel addresses and ports of the node" doc:"1 to 31 and unique; decides the tunnel addresses and ports of the node." sensitive:"none" perm:"field=fabric" audit:"diff" ai:"read" unit:"none"`
	MeshPublicKey string   `json:"mesh_public_key,omitempty" yaml:"mesh_public_key,omitempty" validate:"omitempty,wgkey" ui:"label=Fabric public key,widget=readonly,group=Fabric,order=60" sensitive:"none" perm:"field=fabric" audit:"diff" ai:"read" format:"wireguard-key" readonly:"true" generated:"server" doc:"The node's WireGuard public key on the fabric; set by the node, whose private key never leaves it."`
	Uplinks       []Uplink `json:"uplinks,omitempty" yaml:"uplinks,omitempty" validate:"max=4,dive" ui:"label=Uplinks,widget=table,group=Fabric,order=70" sensitive:"none" perm:"field=fabric" audit:"diff" ai:"read" doc:"The node's internet uplinks the fabric's tunnels run over (up to four)."`
}

// Uplink is one way out of a node that the fabric builds tunnels over.
// Tunnels connect uplinks of the same color: the internet to the internet,
// the MPLS line to the MPLS line.
type Uplink struct {
	Color    string `json:"color" yaml:"color" validate:"required,objname" ui:"label=Color,order=10,help=One of the fabric's colors" doc:"One of the fabric's colors." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Endpoint string `json:"endpoint" yaml:"endpoint" validate:"required,max=253" ui:"label=Address the other sites reach,order=20,help=IP address or host name; the port follows from the fabric" doc:"IP address or host name; the port follows from the fabric." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (ClusterNode) Kind() Kind { return KindClusterNode }

// FirewallPolicy holds the packet filter's defaults: whether unmatched
// traffic is dropped and which baseline traffic is always let through so the
// operator cannot be locked out.
type FirewallPolicy struct {
	_                KindDesc `kind:"name=firewall_policy,label=Firewall policy,group=firewall,perm=firewall.firewall_policy,ai=read,risk=high" doc:"FirewallPolicy holds the packet filter's defaults: whether unmatched traffic is dropped and which baseline traffic is always let through so the operator cannot be locked out."`
	Meta             `yaml:",inline"`
	DefaultDeny      bool     `json:"default_deny" yaml:"default_deny" validate:"-" ui:"label=Drop unmatched traffic,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Drops what no rule allows; turning it on is confirmed or rolls back after 60 s."`
	AllowEstablished bool     `json:"allow_established" yaml:"allow_established" validate:"-" ui:"label=Allow established and related,group=Baseline,order=20" sensitive:"none" perm:"field=baseline" audit:"diff" ai:"read" doc:"Lets replies and related traffic of allowed connections through before any rule."`
	DropInvalid      bool     `json:"drop_invalid" yaml:"drop_invalid" validate:"-" ui:"label=Drop invalid state,group=Baseline,order=30" sensitive:"none" perm:"field=baseline" audit:"diff" ai:"read" doc:"Drops packets connection tracking cannot place in a connection."`
	AllowLoopback    bool     `json:"allow_loopback" yaml:"allow_loopback" validate:"-" ui:"label=Allow loopback,group=Baseline,order=40" sensitive:"none" perm:"field=baseline" audit:"diff" ai:"read" doc:"Lets the firewall's own loopback traffic through."`
	AllowICMP        bool     `json:"allow_icmp" yaml:"allow_icmp" validate:"-" ui:"label=Allow ICMP and ICMPv6,group=Baseline,order=50" sensitive:"none" perm:"field=baseline" audit:"diff" ai:"read" doc:"Lets ICMP and ICMPv6 through before any rule, as networks need it."`
	AllowTCPPorts    []string `json:"allow_tcp_ports,omitempty" yaml:"allow_tcp_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=Always-open TCP ports,widget=list,list=port-range,group=Baseline,order=60,help=Management access such as SSH and the web UI" doc:"Management access such as SSH and the web UI." sensitive:"none" perm:"field=baseline" audit:"diff" ai:"read" format:"port-range"`
	AllowUDPPorts    []string `json:"allow_udp_ports,omitempty" yaml:"allow_udp_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=Always-open UDP ports,widget=list,list=port-range,group=Baseline,order=70" sensitive:"none" perm:"field=baseline" audit:"diff" ai:"read" format:"port-range" doc:"UDP ports always open on the firewall itself, besides what the rules open."`
	// ManagementZones keep SSH and the console to the zones given (an
	// appliance: the LAN). Empty: from every zone. A cluster member's
	// own two ports stay open from every zone either way.
	ManagementZones []Ref[Zone] `json:"management_zones,omitempty" yaml:"management_zones,omitempty" validate:"max=32" ui:"label=Management from,widget=ref-picker,ref=zone,role=managed_from,group=Baseline,order=65,help=SSH and the console only from these zones; empty is every zone" doc:"SSH and the console are reachable only from these zones; empty is every zone. The cluster's own ports stay open from every zone." ref:"role=managed_from" sensitive:"none" perm:"field=baseline" audit:"diff" ai:"read"`
	TCPEstablished  string      `json:"tcp_established_timeout,omitempty" yaml:"tcp_established_timeout,omitempty" validate:"omitempty,duration" ui:"label=Idle timeout for established TCP,group=Connection tracking,order=74,help=Kernel default is 5 days; for example 2h" doc:"Kernel default is 5 days; for example 2h." sensitive:"none" perm:"field=connection_tracking" audit:"diff" ai:"read"`
	UDPTimeout      string      `json:"udp_timeout,omitempty" yaml:"udp_timeout,omitempty" validate:"omitempty,duration" ui:"label=Idle timeout for UDP streams,group=Connection tracking,order=75,help=Kernel default is 2 minutes" doc:"Kernel default is 2 minutes." sensitive:"none" perm:"field=connection_tracking" audit:"diff" ai:"read"`
	SynFloodGuard   bool        `json:"syn_flood_guard,omitempty" yaml:"syn_flood_guard,omitempty" validate:"-" ui:"label=SYN flood guard,group=Hardening,order=80" sensitive:"none" perm:"field=hardening" audit:"diff" ai:"read" doc:"Limits the rate of new TCP connections per source to blunt SYN floods."`
	LogDrops        bool        `json:"log_drops,omitempty" yaml:"log_drops,omitempty" validate:"-" ui:"label=Log dropped packets,group=Logging,order=90" sensitive:"none" perm:"field=logging" audit:"diff" ai:"read" doc:"Logs the packets the policy drops at the end of a chain."`
	LogPrefix       string      `json:"log_prefix,omitempty" yaml:"log_prefix,omitempty" validate:"max=32" ui:"label=Log prefix,group=Logging,order=100" sensitive:"none" perm:"field=logging" audit:"diff" ai:"read" doc:"The prefix of the firewall's log lines; empty takes \"testudo\"."`
	FlowOffload     bool        `json:"flow_offload,omitempty" yaml:"flow_offload,omitempty" validate:"-" ui:"label=Offload established flows,group=Performance,order=110,help=Established TCP and UDP connections take the kernel's fast path and skip the rules; traffic the IPS inspects stays out" doc:"Established TCP and UDP connections take the kernel's fast path and skip the rules; traffic the IPS inspects stays out." sensitive:"none" perm:"field=performance" audit:"diff" ai:"read"`
	HardwareOffload bool        `json:"hardware_offload,omitempty" yaml:"hardware_offload,omitempty" validate:"-" ui:"label=Offload to the network cards,group=Performance,order=120,help=Only with cards that support it; the ruleset does not load otherwise" doc:"Only with cards that support it; the ruleset does not load otherwise." sensitive:"none" perm:"field=performance" audit:"diff" ai:"read"`
}

func (FirewallPolicy) Kind() Kind { return KindFirewallPolicy }

// AccessResource is something a just-in-time grant can open: a network
// target, optionally reached through a brokered ssh or rdp session, or a
// web application behind the proxy. Users may reach it by its names and a
// virtual address of its own (docs/decisions/0036-access-by-name.md).
type AccessResource struct {
	_    KindDesc `kind:"name=access_resource,label=Access resource,group=access,perm=access.access_resource,ai=read,risk=high" doc:"AccessResource is something a just-in-time grant can open: a network target, optionally reached through a brokered ssh or rdp session, or a web application behind the proxy (https). Users may reach it by its DNS names and a virtual address of its own."`
	Meta `yaml:",inline"`
	Type string `json:"type" yaml:"type" validate:"required,oneof=network ssh rdp https" ui:"label=Type,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How the resource is reached: network (firewall rules only), ssh or rdp (a brokered session), https (a web application through the proxy, by its names)."`
	// Names are the DNS names users reach the resource by (ADR 0036, DA1).
	Names  []string `json:"names,omitempty" yaml:"names,omitempty" validate:"max=16,dive,fqdn_or_wildcard" ui:"label=DNS names,widget=list,list=domain,order=15,help=The names users reach the resource by such as db1.corp.example; the resolver on the VPN interfaces answers them" doc:"The DNS names users reach the resource by, such as db1.corp.example; the resolver that answers on the WireGuard interfaces answers them. A wildcard is not supported yet."  sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Target string   `json:"target,omitempty" yaml:"target,omitempty" validate:"omitempty,cidr_or_ip" ui:"label=Target,order=20,help=Address or network; or name a host instead" doc:"The address or network the resource is; or name a host (target host) instead." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip-or-cidr"`
	// TargetHost is a host object whose addresses are the target; they
	// follow its DNS names as the answers change.
	TargetHost Ref[Host] `json:"target_host,omitzero" yaml:"target_host,omitempty" validate:"-" ui:"label=Target host,widget=ref-picker,ref=host,role=gives_access,order=22,help=A host whose addresses (or DNS names) are the target; in place of a target address; reached by a virtual address" ref:"role=gives_access" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A host object whose addresses are the target, in place of a target address; a host named by DNS names follows what they resolve to. Users reach it by the resource's virtual address, which is translated to the host's first address (of each family)."`
	// Targets are more of a network resource's destinations: hosts, host
	// groups, aliases and typed addresses or networks, reached directly
	// (ADR 0041). The resource is still one network for the one-at-a-time
	// rule: a grant opens all of them together.
	Targets []Match `json:"targets,omitempty" yaml:"targets,omitempty" validate:"max=64" ui:"label=More targets,widget=match-picker,ref=alias|host|host_group,literals=address,role=gives_access,order=23,help=network only: hosts and host groups and aliases or typed addresses and networks such as 10.20.0.0/24; reached directly; a grant opens them all together" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For a network resource: more destinations (hosts, host groups, aliases, typed addresses and networks such as 10.20.0.0/24), reached directly; a grant opens them all together, and the resource still counts as one network."`
	// Reach says whether users reach the target itself or a virtual
	// address that is translated to it (ADR 0036, DA2).
	Reach string `json:"reach,omitempty" yaml:"reach,omitempty" validate:"omitempty,oneof=virtual direct" ui:"label=Reach by,widget=select,order=25,help=virtual: an address of the virtual pool translated to the target; direct: the target itself; empty is virtual with names and direct without" doc:"How users reach the resource: virtual (an address of the access settings' virtual pool, translated to the target on the tunnel's members) or direct (the target itself). Empty is virtual when the resource has names and direct when it has none. Not used by https resources, which are reached through the proxy." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// VirtualAddresses are assigned from the pool when the resource is
	// reached by a virtual address; they stay with it.
	VirtualAddresses []string `json:"virtual_addresses,omitempty" yaml:"virtual_addresses,omitempty" validate:"max=2,dive,ip" ui:"label=Virtual addresses,widget=readonly,order=26" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The resource's addresses from the virtual pools (one IPv4, one IPv6), assigned when it is reached by a virtual address and kept for its whole life; a new one only when the pool changes and no longer holds it."`
	// FollowLookups opens what the names resolve to, per person, from the
	// person's own lookups (ADR 0036, DA5).
	FollowLookups bool `json:"follow_lookups,omitempty" yaml:"follow_lookups,omitempty" validate:"-" ui:"label=Follow lookups,order=24,help=For names whose addresses cannot be listed (a wildcard or a service behind a CDN): what a person's own lookups answer is opened for that person for the answer's TTL; no target" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For names whose addresses cannot be listed in advance (a wildcard such as *.svc.corp.example, a service behind a CDN): when a person with access resolves one of the names through the tunnel's resolver, the answered addresses are opened for that person's peers for the answer's time to live (1 minute to 1 hour). The resource has no target and is reached directly; addresses shared with other services are opened at the network layer too. A person who asks another resolver gets nothing opened."`
	// HostKey is an ssh resource's host key, which the host CA signs for
	// its names and addresses (ADR 0036, DA6).
	HostKey string `json:"host_key,omitempty" yaml:"host_key,omitempty" validate:"max=4096" ui:"label=Host key,widget=textarea,order=55,help=ssh only: the target's public host key (such as the content of /etc/ssh/ssh_host_ed25519_key.pub); the host CA signs it for the resource's names and addresses" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For ssh: the target's public host key in authorized_keys form (such as /etc/ssh/ssh_host_ed25519_key.pub). The host CA signs it for the resource's names and addresses; installed as the target's HostCertificate, clients that trust the host CA connect by name without a prompt. A public key: nothing secret."`
	// The backend of an https resource over HTTPS (issue #12): what its
	// pool of one backend gets.
	BackendTLS        string                    `json:"backend_tls,omitempty" yaml:"backend_tls,omitempty" validate:"omitempty,oneof=verify skip_verify" ui:"label=HTTPS to the backend,widget=select,order=29,help=https only. Empty: plain HTTP. verify: HTTPS with the certificate checked. skip_verify: HTTPS without the check" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For https: how the proxy speaks to the backend: empty is plain HTTP, verify is HTTPS with its certificate checked against the backend authority (or the system's) and the backend name, skip_verify is HTTPS without the check (self-signed appliances)."`
	BackendCA         Ref[CertificateAuthority] `json:"backend_ca,omitzero" yaml:"backend_ca,omitempty" validate:"-" ui:"label=Backend authority,widget=ref-picker,ref=certificate_authority,role=trusts,order=29,help=https with verify: the authority that issued the backend's certificate; empty takes the system's" ref:"role=trusts" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For https with verify: the authority whose certificate the backend presents; empty takes the system's authorities."`
	BackendServerName string                    `json:"backend_server_name,omitempty" yaml:"backend_server_name,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Backend name,order=29,help=https over HTTPS: the name sent in SNI and checked on the certificate; empty is the target" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn" doc:"For https over HTTPS: the name sent to the backend (SNI) and checked on its certificate; empty is the target as written."`
	// Listeners are the proxy services an https resource is offered on;
	// their zones decide where it is exposed (ADR 0036, DA4).
	Listeners []Ref[LBService] `json:"listeners,omitempty" yaml:"listeners,omitempty" validate:"max=8" ui:"label=Offered on,widget=ref-picker,ref=lb_service,role=reached_on,order=27,help=https only: the proxy services (https and proxy mode) it is offered on; a service in the VPN zone and one on the WAN make it reachable from both" ref:"role=reached_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For https: the proxy services (protocol https, proxy mode) the resource is offered on. Their zones decide where it is exposed: a service in the VPN zone, one in the WAN zone, or both. The resource's names are routed there, behind a check of the person's grant."`
	// Certificate is what the proxy presents for an https resource's names.
	Certificate Ref[Certificate] `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"-" ui:"label=Certificate,widget=ref-picker,ref=certificate,role=signs_with,order=28,help=https only: a certificate for all the resource's names" ref:"role=signs_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For https: the certificate the proxy presents; it covers every name of the resource."`
	Protocol    string           `json:"protocol" yaml:"protocol" validate:"required,oneof=any tcp udp" ui:"label=Protocol,widget=select,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The transport protocol opened to the target: any, tcp or udp."`
	Ports       string           `json:"ports,omitempty" yaml:"ports,omitempty" validate:"omitempty,portrange" ui:"label=Ports,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"port-range" doc:"The ports opened to the target, such as 22 or 8000-8100; empty means all ports of the protocol."`
	Login       string           `json:"login,omitempty" yaml:"login,omitempty" validate:"max=64" ui:"label=Login name,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The account name a brokered session logs in with; empty asks the person at connection time."`
	BrokerRef   string           `json:"broker_ref,omitempty" yaml:"broker_ref,omitempty" validate:"max=128" ui:"label=Broker connection,order=60,help=The broker holds the credentials; none are stored here" doc:"The broker holds the credentials; none are stored here." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// PausesStanding (ADR 0045; before, a resource that was not
	// combinable, ADR 0043): while a person's grant to it is in force,
	// their standing access is paused. Their other grants stay.
	PausesStanding bool `json:"pauses_standing,omitempty" yaml:"pauses_standing,omitempty" validate:"-" ui:"label=Pauses standing access,order=70,help=While a grant to it is in force the person's standing access is paused; their other grants stay. DNS and DHCP and the portal stay" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"While a grant to this resource is in force, the person's standing access is paused; their other grants stay."`
}

func (AccessResource) Kind() Kind { return KindAccessResource }

// AccessPolicy says who may request access to a resource and under which
// conditions.
type AccessPolicy struct {
	_        KindDesc `kind:"name=access_policy,label=Access policy,group=access,perm=access.access_policy,ai=read,risk=high" doc:"AccessPolicy says who may request access to a resource and under which conditions."`
	Meta     `yaml:",inline"`
	Resource Ref[AccessResource] `json:"resource" yaml:"resource" validate:"required" ui:"label=Resource,widget=ref-picker,ref=access_resource,role=gives_access,order=10" ref:"role=gives_access" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The resource this policy lets people ask for."`
	// Steps are the workflow (ADR 0043): checks that must all pass, in
	// order, from who to the grant. A step may apply only when its guard
	// holds.
	Steps []AccessStep `json:"steps" yaml:"steps" validate:"required,min=2,max=16,dive" ui:"label=Workflow,widget=workflow,order=20,help=Checks from who to the grant; every one must pass. A step with a guard applies only when the guard holds" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The workflow: checks that must all pass, in order, from who may ask to the longest grant. A step with a guard (when) applies only when the guard holds and is skipped otherwise."`
}

func (AccessPolicy) Kind() Kind { return KindAccessPolicy }

// AccessGrant is access to a resource that one user has for a limited
// time: what an approved request, a policy without approval or a
// break-glass becomes. The packet filter lets the user's WireGuard peers
// reach the resource while the grant exists; the grant is removed when it
// ends, and the connections it allowed are cut.
type AccessGrant struct {
	_        KindDesc `kind:"name=access_grant,label=Access grant,group=access,perm=access.access_grant,actions=session.kill,ai=read,risk=high" doc:"AccessGrant is access to a resource that one user has for a limited time: what an approved request, a policy without approval or a break-glass becomes. The packet filter lets the user's WireGuard peers reach the resource while the grant exists; the grant is removed when it ends, and the connections…"`
	Meta     `yaml:",inline"`
	Resource Ref[AccessResource] `json:"resource" yaml:"resource" validate:"required" ui:"label=Resource,widget=ref-picker,ref=access_resource,role=gives_access,order=10" ref:"role=gives_access" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The resource the grant opens."`
	User     Ref[User]           `json:"user" yaml:"user" validate:"required" ui:"label=User,widget=ref-picker,ref=user,role=granted_to,order=20" ref:"role=granted_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The person the grant is for; their VPN peers get the access."`
	// Ends is set when the grant comes into force: at once, or for a
	// grant that waits for another one (ADR 0045), when that one ends.
	Ends *time.Time `json:"ends,omitempty" yaml:"ends,omitempty" validate:"required_without=Duration" ui:"label=Ends,widget=datetime,order=30,help=Set when the grant comes into force" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"datetime" doc:"When the grant ends: its firewall rules are removed and its open connections are cut. Empty while it waits to come into force."`
	// Duration is how long the grant lasts once in force (ADR 0045).
	Duration string `json:"duration,omitempty" yaml:"duration,omitempty" validate:"omitempty,duration" ui:"label=Lasts,order=31,help=How long it lasts once in force; its end is set then" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How long the grant lasts once in force, such as 1h; its end is set when it comes into force."`
	// Started is when the grant came into force.
	Started    *time.Time        `json:"started,omitempty" yaml:"started,omitempty" validate:"-" ui:"label=In force since,widget=readonly,order=32" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"datetime" readonly:"true" generated:"server" doc:"When the grant came into force; empty while it waits."`
	Policy     Ref[AccessPolicy] `json:"policy,omitzero" yaml:"policy,omitempty" validate:"-" ui:"label=Policy,widget=ref-picker,ref=access_policy,role=granted_under,order=40" ref:"role=granted_under" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The access policy the grant was given under; empty for a break-glass grant."`
	Reason     string            `json:"reason,omitempty" yaml:"reason,omitempty" validate:"max=512" ui:"label=Justification,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Why the access was asked for, as the requester wrote it."`
	ApprovedBy string            `json:"approved_by,omitempty" yaml:"approved_by,omitempty" validate:"max=128" ui:"label=Approved by,widget=readonly,order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The person who approved the request this grant came from; empty for a break-glass grant."`
	BreakGlass bool              `json:"break_glass,omitempty" yaml:"break_glass,omitempty" validate:"-" ui:"label=Break-glass,widget=readonly,order=70" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"Set when the grant was taken as break-glass access without an approval (admins only, at most 4 hours)."`
	Request    string            `json:"request,omitempty" yaml:"request,omitempty" validate:"max=64" ui:"label=Request,widget=readonly,order=80,help=The request in the access log" doc:"The request in the access log." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server"`
}

func (AccessGrant) Kind() Kind { return KindAccessGrant }

// PolicyRoute sends traffic that a filter rule marked through a chosen
// gateway or gateway group instead of the main routing table.
type PolicyRoute struct {
	_            KindDesc `kind:"name=policy_route,label=Policy route,group=routing,perm=routing.policy_route,ai=read+propose,risk=low" doc:"PolicyRoute sends traffic that a filter rule marked through a chosen gateway or gateway group instead of the main routing table."`
	Meta         `yaml:",inline"`
	Enabled      bool         `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled policy route is kept but not configured."`
	Mark         uint32       `json:"mark" yaml:"mark" validate:"required,min=1" ui:"label=Firewall mark,order=10,help=Set by a filter rule; traffic carrying it follows this route" doc:"Set by a filter rule; traffic carrying it follows this route." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Gateway      Ref[Gateway] `json:"gateway,omitzero" yaml:"gateway,omitempty" validate:"required_without=GatewayGroup" ui:"label=Gateway,widget=ref-picker,ref=gateway,role=routes_via,order=20" ref:"role=routes_via" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The gateway the matched traffic is sent to; set it or a gateway group."`
	GatewayGroup string       `json:"gateway_group,omitempty" yaml:"gateway_group,omitempty" validate:"omitempty,objname,excluded_with=Gateway" ui:"label=Gateway group,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The gateway group the matched traffic is spread over; set it or a gateway."`
	Table        uint32       `json:"table,omitempty" yaml:"table,omitempty" validate:"omitempty,min=1,max=4294967294" ui:"label=Routing table,order=40,help=Chosen automatically when empty" doc:"Chosen automatically when empty." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
}

func (PolicyRoute) Kind() Kind { return KindPolicyRoute }

// OIDCProvider is the identity provider people log in through. The client
// secret is not part of the model; ClientSecretRef names its entry in the
// node's secret store.
type OIDCProvider struct {
	_               KindDesc `kind:"name=oidc_provider,label=OIDC provider,group=iam,perm=iam.oidc_provider,ai=read,risk=high" doc:"OIDCProvider is the identity provider people log in through. The client secret is not part of the model; ClientSecretRef names its entry in the node's secret store."`
	Meta            `yaml:",inline"`
	Enabled         bool     `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled provider signs nobody in."`
	Issuer          string   `json:"issuer" yaml:"issuer" validate:"required,url" ui:"label=Issuer URL,order=10,help=The provider's issuer; its discovery document is read from there" doc:"The provider's issuer; its discovery document is read from there." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	ClientID        string   `json:"client_id" yaml:"client_id" validate:"required,max=255" ui:"label=Client ID,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The client ID registered for Testudo at the identity provider."`
	ClientSecretRef string   `json:"client_secret_ref,omitempty" yaml:"client_secret_ref,omitempty" validate:"omitempty,objname" ui:"label=Client secret entry,widget=readonly,order=30,help=Empty for a public client; PKCE is always used" secret:"true" doc:"Empty for a public client; PKCE is always used." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true"`
	RedirectURL     string   `json:"redirect_url" yaml:"redirect_url" validate:"required,url" ui:"label=Redirect URL,order=40,help=This console's public address followed by /auth/oidc/callback" doc:"This console's public address followed by /auth/oidc/callback." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	Scopes          []string `json:"scopes,omitempty" yaml:"scopes,omitempty" validate:"max=16,dive,min=1,max=64" ui:"label=Extra scopes,widget=list,list=text,order=50,help=openid profile and email are always requested" doc:"Openid profile and email are always requested." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	UsernameClaim   string   `json:"username_claim,omitempty" yaml:"username_claim,omitempty" validate:"max=64" ui:"label=Username claim,order=60,help=Default preferred_username" doc:"Default preferred_username." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	GroupsClaim     string   `json:"groups_claim,omitempty" yaml:"groups_claim,omitempty" validate:"max=64" ui:"label=Groups claim,order=70,help=Default groups; its values are matched against the claim value of groups" doc:"Default groups; its values are matched against the claim value of groups." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	SigningAlgs     []string `json:"signing_algs,omitempty" yaml:"signing_algs,omitempty" validate:"max=8,dive,oneof=RS256 RS384 RS512 ES256 ES384 ES512 PS256 PS384 PS512 EdDSA" ui:"label=Accepted signature algorithms,widget=multi-select,order=80,help=Default RS256 and ES256" doc:"Default RS256 and ES256." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (OIDCProvider) Kind() Kind { return KindOIDCProvider }

// APIToken lets a program call the API. Only a hash of the token is kept.
// A token carries its own permissions, fixed when it is created and never
// more than its creator had.
type APIToken struct {
	_           KindDesc `kind:"name=api_token,label=API token,group=iam,perm=iam.api_token,ai=none,risk=high" doc:"APIToken lets a program call the API. Only a hash of the token is kept."`
	Meta        `yaml:",inline"`
	Owner       string     `json:"owner" yaml:"owner" validate:"required,max=255" ui:"label=Owner,widget=readonly,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The person who made the token; its permissions stay within theirs."`
	Permissions []string   `json:"permissions" yaml:"permissions" validate:"required,min=1,max=64,dive,permission" ui:"label=Permissions,widget=multi-select,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What the token may do, as permissions (area:verb, optionally @site or @node)."`
	Hash        string     `json:"hash" yaml:"hash" validate:"required,min=64,max=64" ui:"label=Token hash,widget=readonly,order=30" secret:"true" sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" doc:"The SHA-256 of the token; the token itself is shown once when it is made and never stored."`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" yaml:"expires_at,omitempty" validate:"-" ui:"label=Expires,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"datetime" doc:"When the token stops working; empty never."`
	Disabled    bool       `json:"disabled,omitempty" yaml:"disabled,omitempty" validate:"-" ui:"label=Disabled,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled token is refused until it is enabled again."`
}

func (APIToken) Kind() Kind { return KindAPIToken }

// WallDisplay is a screen that shows overviews in wall mode (ADR O6,
// docs/decisions/0021-overview-dashboards.md): paired once with a code the
// screen shows, it may read the overviews it rotates through for its
// scope and nothing else. The secret it holds is stored as a hash;
// deleting or disabling the object signs the screen out.
type WallDisplay struct {
	_         KindDesc `kind:"name=wall_display,label=Wall display,group=settings,perm=settings.wall_display,ai=none,risk=low" doc:"WallDisplay is a screen that shows overviews in wall mode (ADR O6, docs/decisions/0021-overview-dashboards.md): paired once with a code the screen shows, it may read the overviews it rotates through for its scope and nothing else. The secret it holds is stored as a hash; deleting or disabling the…"`
	Meta      `yaml:",inline"`
	Site      Ref[Site] `json:"site,omitzero" yaml:"site,omitempty" validate:"-" ui:"label=Site,widget=ref-picker,ref=site,role=shows,order=10,help=Empty shows every site" doc:"Empty shows every site." ref:"role=shows" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Overviews []string  `json:"overviews" yaml:"overviews" validate:"required,min=1,max=24,dive,oneof=home sites firewall traffic threat interfaces vpn devices netdev logs routing dhcp dns nat hosts services lists sessions lb users health certs integrations access guest nac" ui:"label=Overviews,widget=multi-select,order=20,help=Shown in this order; one stays without rotating" doc:"Shown in this order; one stays without rotating." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Rotate    int       `json:"rotate_seconds,omitempty" yaml:"rotate_seconds,omitempty" validate:"omitempty,min=15,max=3600" ui:"label=Seconds per overview,order=30,help=Default 60" doc:"Default 60." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"s"`
	Hash      string    `json:"hash" yaml:"hash" validate:"required,min=64,max=64" ui:"label=Secret hash,widget=readonly,order=40" secret:"true" sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" doc:"The SHA-256 of the secret the paired screen holds; set when it is paired."`
	PairedBy  string    `json:"paired_by,omitempty" yaml:"paired_by,omitempty" validate:"max=255" ui:"label=Paired by,widget=readonly,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"Who paired the screen; set when it is paired."`
	Disabled  bool      `json:"disabled,omitempty" yaml:"disabled,omitempty" validate:"-" ui:"label=Disabled,order=60,help=Signs the screen out until enabled again" doc:"Signs the screen out until enabled again." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (WallDisplay) Kind() Kind { return KindWallDisplay }

// Fabric is the network between the sites: a WireGuard tunnel for every
// pair of nodes at different sites (or between every spoke and every hub)
// and every color they share, with BGP over the tunnels. There is one.
type Fabric struct {
	_        KindDesc `kind:"name=fabric,label=Fabric,group=cluster,perm=cluster.fabric,ai=read,risk=high" doc:"Fabric is the network between the sites: a WireGuard tunnel for every pair of nodes at different sites (or between every spoke and every hub) and every color they share, with BGP over the tunnels. There is one."`
	Meta     `yaml:",inline"`
	Enabled  bool      `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled fabric builds no tunnels between the sites."`
	Topology string    `json:"topology" yaml:"topology" validate:"required,oneof=full_mesh hub_spoke" ui:"label=Topology,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How the sites are joined: every site with every other (full_mesh) or through hubs (hub_spoke)."`
	Pool     string    `json:"pool" yaml:"pool" validate:"required,cidr" ui:"label=Address pool,order=20,help=An IPv4 /16 for tunnel and loopback addresses and nothing else" doc:"An IPv4 /16 for tunnel and loopback addresses and nothing else." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	PortBase int       `json:"port_base" yaml:"port_base" validate:"required,min=1024,max=65023" ui:"label=First port,order=30,help=Tunnels listen on this port and the 511 after it" doc:"Tunnels listen on this port and the 511 after it." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" format:"port"`
	ASN      uint32    `json:"asn" yaml:"asn" validate:"required,min=1" ui:"label=AS number,order=40,help=For sites without their own" doc:"For sites without their own." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Colors   []string  `json:"colors" yaml:"colors" validate:"required,min=1,max=4,dive,objname" ui:"label=Colors,widget=list,list=text,order=50,help=Kinds of uplink such as internet or mpls; at most 4" doc:"Kinds of uplink such as internet or mpls; at most 4." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Zone     Ref[Zone] `json:"zone" yaml:"zone" validate:"required" ui:"label=Zone of the tunnels,widget=ref-picker,ref=zone,role=in_zone,order=60" ref:"role=in_zone" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The zone the fabric's tunnels are in, which the filter rules name."`
	BFD      bool      `json:"bfd,omitempty" yaml:"bfd,omitempty" validate:"-" ui:"label=BFD,order=70,help=Notice a dead tunnel in about a second instead of a minute and a half" doc:"Notice a dead tunnel in about a second instead of a minute and a half." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// Path selection: a color is preferred over another when it is better
	// by SwitchMargin milliseconds (and by a fifth) for HoldSeconds.
	SwitchMarginMs int `json:"switch_margin_ms,omitempty" yaml:"switch_margin_ms,omitempty" validate:"omitempty,min=1,max=10000" ui:"label=Switch margin (ms),order=80,help=Default 10" doc:"Path selection: a color is preferred over another when it is better by SwitchMargin milliseconds (and by a fifth) for HoldSeconds." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"ms"`
	HoldSeconds    int `json:"hold_seconds,omitempty" yaml:"hold_seconds,omitempty" validate:"omitempty,min=1,max=3600" ui:"label=Hold time (s),order=90,help=How long a path has to be better before traffic moves; default 15" doc:"How long a path has to be better before traffic moves; default 15." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"s"`
}

func (Fabric) Kind() Kind { return KindFabric }

// PathPolicy steers marked traffic to the other sites over a chosen kind
// of path. A filter rule sets the mark.
type PathPolicy struct {
	_       KindDesc `kind:"name=path_policy,label=Path policy,group=routing,perm=routing.path_policy,ai=read+propose,risk=medium" doc:"PathPolicy steers marked traffic to the other sites over a chosen kind of path. A filter rule sets the mark."`
	Meta    `yaml:",inline"`
	Enabled bool   `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled path policy steers nothing."`
	Mark    uint32 `json:"mark" yaml:"mark" validate:"required,min=1" ui:"label=Firewall mark,order=10,help=Set by a filter rule" doc:"Set by a filter rule." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Prefer  string `json:"prefer" yaml:"prefer" validate:"required,max=32" ui:"label=Prefer,order=20,help=lowest_latency or lowest_loss or a color" doc:"Lowest_latency or lowest_loss or a color." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Table   uint32 `json:"table,omitempty" yaml:"table,omitempty" validate:"omitempty,min=1,max=4294967294" ui:"label=Routing table,order=30,help=Chosen automatically when empty" doc:"Chosen automatically when empty." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
}

func (PathPolicy) Kind() Kind { return KindPathPolicy }

// HAPair makes two nodes of a site one router: VRRP moves the virtual
// addresses to whichever node is up, and conntrackd keeps the standby's
// connection table in step over a dedicated link, so connections survive
// the move.
type HAPair struct {
	_             KindDesc `kind:"name=ha_pair,label=HA pair,group=cluster,perm=cluster.ha_pair,ai=read,risk=high" doc:"HAPair makes two nodes of a site one router: VRRP moves the virtual addresses to whichever node is up, and conntrackd keeps the standby's connection table in step over a dedicated link, so connections survive the move."`
	Meta          `yaml:",inline"`
	Enabled       bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled pair moves no addresses between its nodes."`
	Nodes         []Ref[ClusterNode] `json:"nodes" yaml:"nodes" validate:"required,min=2,max=2" ui:"label=Nodes,widget=ref-picker,ref=cluster_node,role=includes,order=10,help=The first one is preferred unless the nodes set their own VRRP priority" doc:"The first one is preferred unless the nodes set their own VRRP priority." ref:"role=includes" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Instances     []VRRPInstance     `json:"instances" yaml:"instances" validate:"required,min=1,max=16,dive" ui:"label=Virtual addresses,widget=table,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The virtual addresses the pair keeps on whichever node is active."`
	SyncInterface Ref[Interface]     `json:"sync_interface" yaml:"sync_interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=syncs_over,label=Sync link,order=30,help=A link between the two nodes that carries nothing else" doc:"A link between the two nodes that carries nothing else." ref:"role=syncs_over" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	AdvertMs      int                `json:"advert_ms,omitempty" yaml:"advert_ms,omitempty" validate:"omitempty,min=100,max=40000" ui:"label=Advertisement interval (ms),order=40,help=Default 1000; the standby takes over after about three intervals" doc:"Default 1000; the standby takes over after about three intervals." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"ms"`
	Preempt       bool               `json:"preempt,omitempty" yaml:"preempt,omitempty" validate:"-" ui:"label=Take back when the preferred node returns,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The preferred node takes the addresses back when it returns; off leaves them where they are."`
	// Fencing: a node that is cut off gives the virtual addresses up, so
	// two halves of a split network never both answer for them.
	Witnesses      []string `json:"witnesses,omitempty" yaml:"witnesses,omitempty" validate:"max=8,dive,ip" ui:"label=Witnesses,widget=list,list=address,group=Fencing,order=60,help=Addresses a node must reach to hold the virtual addresses (the upstream router and a core switch say); a node that reaches none of them gives them up" doc:"Fencing: a node that is cut off gives the virtual addresses up, so two halves of a split network never both answer for them." sensitive:"none" perm:"field=fencing" audit:"diff" ai:"read" format:"ip"`
	FenceOnCluster bool     `json:"fence_on_cluster,omitempty" yaml:"fence_on_cluster,omitempty" validate:"-" ui:"label=Need the cluster's majority,group=Fencing,order=70,help=A node that has lost contact with the cluster's majority gives the virtual addresses up" doc:"A node that has lost contact with the cluster's majority gives the virtual addresses up." sensitive:"none" perm:"field=fencing" audit:"diff" ai:"read"`
	Stonith        bool     `json:"stonith,omitempty" yaml:"stonith,omitempty" validate:"-" ui:"label=Power the partner off on takeover,group=Fencing,order=80,help=A node that takes the virtual addresses over from a partner it cannot reach powers that partner off through its fence device" doc:"A node that takes the virtual addresses over from a partner it cannot reach powers that partner off through its fence device." sensitive:"none" perm:"field=fencing" audit:"diff" ai:"read"`
}

func (HAPair) Kind() Kind { return KindHAPair }

// VRRPInstance is one set of virtual addresses on one interface. All
// instances of a pair move together.
type VRRPInstance struct {
	Interface  Ref[Interface] `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=runs_on,label=Interface,order=10" ref:"role=runs_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interface the virtual address lives on."`
	VRID       int            `json:"vrid" yaml:"vrid" validate:"required,min=1,max=255" ui:"label=Virtual router ID,order=20,help=Unique on the network segment" doc:"Unique on the network segment." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	VirtualIPs []string       `json:"virtual_ips" yaml:"virtual_ips" validate:"required,min=1,max=16,dive,cidr" ui:"label=Virtual addresses,widget=list,list=address,order=30,help=One address family per instance" doc:"One address family per instance." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
}

// DHCPScope hands out addresses on one interface, for one address family:
// the family of its subnet. On the nodes of an HA pair both servers run and
// share their leases; the first node of the pair answers while it is up.
type DHCPScope struct {
	_            KindDesc `kind:"name=dhcp_scope,label=DHCP scope,group=services,perm=services.dhcp_scope,ai=read+propose,risk=low" doc:"DHCPScope hands out addresses on one interface, for one address family: the family of its subnet. On the nodes of an HA pair both servers run and share their leases; the first node of the pair answers while it is up."`
	Meta         `yaml:",inline"`
	Enabled      bool              `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled scope is kept but serves no addresses."`
	Interface    Ref[Interface]    `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=serves,label=Interface,order=10" ref:"role=serves" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interface the scope hands out addresses on."`
	Subnet       string            `json:"subnet" yaml:"subnet" validate:"required,cidr" ui:"label=Subnet,order=20,help=The network on the interface such as 192.168.1.0/24 or 2001:db8:1::/64" doc:"The network on the interface such as 192.168.1.0/24 or 2001:db8:1::/64." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	Pools        []string          `json:"pools,omitempty" yaml:"pools,omitempty" validate:"max=16,dive,iprange" ui:"label=Pools,widget=list,list=address,order=30,help=Address ranges to lease such as 192.168.1.100-192.168.1.199; empty: reservations only" doc:"Address ranges to lease such as 192.168.1.100-192.168.1.199; empty: reservations only." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Router       string            `json:"router,omitempty" yaml:"router,omitempty" validate:"omitempty,ip" ui:"label=Default gateway,order=40,help=IPv4 only; default: the interface's virtual address or its own address in the subnet" doc:"IPv4 only; default: the interface's virtual address or its own address in the subnet." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	DNSServers   []string          `json:"dns_servers,omitempty" yaml:"dns_servers,omitempty" validate:"max=8,dive,ip" ui:"label=DNS servers,widget=list,list=address,ordered=yes,order=50,help=Default: this node when its resolver answers on the interface" doc:"Default: this node when its resolver answers on the interface." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	Domain       string            `json:"domain,omitempty" yaml:"domain,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Domain,order=60,help=Search domain; leased names are registered under it" doc:"Search domain; leased names are registered under it." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn"`
	NTPServers   []string          `json:"ntp_servers,omitempty" yaml:"ntp_servers,omitempty" validate:"max=8,dive,ip" ui:"label=NTP servers,widget=list,list=address,ordered=yes,order=70,help=Default: this node when its NTP service answers on the interface" doc:"Default: this node when its NTP service answers on the interface." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	LeaseSeconds int               `json:"lease_seconds,omitempty" yaml:"lease_seconds,omitempty" validate:"omitempty,min=300,max=2592000" ui:"label=Lease time (s),order=80,help=Default 3600" doc:"Default 3600." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"s"`
	Reservations []DHCPReservation `json:"reservations,omitempty" yaml:"reservations,omitempty" validate:"max=1024,dive" ui:"label=Reservations,widget=table,order=90" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Fixed addresses for known clients, by hardware address or DUID."`
	RegisterDNS  bool              `json:"register_dns,omitempty" yaml:"register_dns,omitempty" validate:"-" ui:"label=Register client names in DNS,order=100" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Adds each client's host name to the local DNS resolver while its lease lasts."`
}

func (DHCPScope) Kind() Kind { return KindDHCPScope }

// DHCPReservation gives one client a fixed address. An IPv4 client is known
// by its hardware address; an IPv6 client by its DUID or hardware address.
type DHCPReservation struct {
	// HostRef is the host the reservation is for (I3 of
	// docs/decisions/0033-journeys.md): set, its hardware address,
	// address in the scope's subnet and name are the host's, and follow it.
	HostRef  Ref[Host] `json:"host,omitzero" yaml:"host,omitempty" validate:"-" ui:"label=Host,widget=ref-picker,ref=host,role=reserves_for,order=5,help=Set: the hardware address and the address in this subnet and the name are the host's and follow it" ref:"role=reserves_for" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Set: the hardware address, the address in this subnet and the name are the host's and follow it."`
	MAC      string    `json:"mac,omitempty" yaml:"mac,omitempty" validate:"omitempty,mac" ui:"label=Hardware address,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"mac" doc:"The client's hardware address; set it or the DUID."`
	DUID     string    `json:"duid,omitempty" yaml:"duid,omitempty" validate:"omitempty,duid" ui:"label=DUID (IPv6),order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The client's DHCPv6 DUID; set it or the hardware address."`
	Address  string    `json:"address,omitempty" yaml:"address,omitempty" validate:"omitempty,ip" ui:"label=Address,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip" doc:"The address the client always gets; empty with a host, whose address in the subnet it is."`
	Hostname string    `json:"hostname,omitempty" yaml:"hostname,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Host name,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn" doc:"The host name given to the client and, with DNS registration, put into the resolver."`
}

// RouterAdvert announces this node as an IPv6 router on one interface, with
// the prefixes clients configure addresses from.
type RouterAdvert struct {
	_         KindDesc `kind:"name=router_advert,label=Router advertisement,group=services,perm=services.router_advert,ai=read+propose,risk=low" doc:"RouterAdvert announces this node as an IPv6 router on one interface, with the prefixes clients configure addresses from."`
	Meta      `yaml:",inline"`
	Enabled   bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled advert announces nothing."`
	Interface Ref[Interface] `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=serves,label=Interface,order=10" ref:"role=serves" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interface router advertisements are sent on."`
	Mode      string         `json:"mode" yaml:"mode" validate:"required,oneof=slaac stateless managed" ui:"label=Address assignment,widget=select,order=20,help=slaac: clients form addresses; stateless: and ask DHCPv6 for options; managed: DHCPv6 assigns addresses" doc:"Slaac: clients form addresses; stateless: and ask DHCPv6 for options; managed: DHCPv6 assigns addresses." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Prefixes  []string       `json:"prefixes,omitempty" yaml:"prefixes,omitempty" validate:"max=8,dive,cidr" ui:"label=Prefixes,widget=list,list=address,order=30,help=/64 prefixes; default: the interface's IPv6 networks" doc:"/64 prefixes; default: the interface's IPv6 networks." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	DNS       []string       `json:"dns,omitempty" yaml:"dns,omitempty" validate:"max=4,dive,ip" ui:"label=DNS servers (RDNSS),widget=list,list=address,ordered=yes,order=40,help=Default: this node when its resolver answers on the interface" doc:"Default: this node when its resolver answers on the interface." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	Domains   []string       `json:"domains,omitempty" yaml:"domains,omitempty" validate:"max=4,dive,hostname_rfc1123" ui:"label=Search domains (DNSSL),widget=list,list=fqdn,ordered=yes,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn" doc:"Search domains announced to IPv6 clients (DNSSL)."`
	MTU       int            `json:"mtu,omitempty" yaml:"mtu,omitempty" validate:"omitempty,min=1280,max=65535" ui:"label=Announced MTU,order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"bytes" doc:"The MTU announced to clients; empty announces none."`
}

func (RouterAdvert) Kind() Kind { return KindRouterAdvert }

// DNSResolver is the node's caching resolver. It answers only on the listed
// interfaces, and only to the networks behind them (plus AllowFrom).
type DNSResolver struct {
	_              KindDesc `kind:"name=dns_resolver,label=DNS resolver,group=services,perm=services.dns_resolver,ai=read+propose,risk=medium" doc:"DNSResolver is the node's caching resolver. It answers only on the listed interfaces, and only to the networks behind them (plus AllowFrom)."`
	Meta           `yaml:",inline"`
	Enabled        bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled resolver is kept but not run."`
	Interfaces     []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=32" ui:"widget=ref-picker,ref=interface,role=listens_on,label=Answer on interfaces,order=10" ref:"role=listens_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interfaces the resolver answers questions on."`
	Mode           string           `json:"mode" yaml:"mode" validate:"required,oneof=recursive forward" ui:"label=Resolution,widget=select,order=20,help=recursive: ask the root and authoritative servers; forward: ask the upstream servers" doc:"Recursive: ask the root and authoritative servers; forward: ask the upstream servers." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Upstreams      []string         `json:"upstreams,omitempty" yaml:"upstreams,omitempty" validate:"required_if=Mode forward,max=8,dive,dnsupstream" ui:"label=Upstream servers,widget=list,list=server,ordered=yes,order=30,help=Address or address#name for DNS over TLS such as 9.9.9.9#dns.quad9.net" doc:"Address or address#name for DNS over TLS such as 9.9.9.9#dns.quad9.net." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	TLS            bool             `json:"tls,omitempty" yaml:"tls,omitempty" validate:"-" ui:"label=Upstream over TLS,order=40,help=Port 853; every upstream needs its #name" doc:"Port 853; every upstream needs its #name." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	DNSSEC         bool             `json:"dnssec" yaml:"dnssec" validate:"-" ui:"label=Validate DNSSEC,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Validates DNSSEC signatures and refuses answers that fail."`
	LocalDomain    string           `json:"local_domain,omitempty" yaml:"local_domain,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Local domain,order=60,help=Names under it are answered from records and leases only; default home.arpa" doc:"Names under it are answered from records and leases only; default home.arpa." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn"`
	DomainForwards []DomainForward  `json:"domain_forwards,omitempty" yaml:"domain_forwards,omitempty" validate:"max=32,dive" ui:"label=Domain forwards,widget=table,order=70" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Domains whose questions go to other servers instead of the resolver's own upstreams."`
	AllowFrom      []string         `json:"allow_from,omitempty" yaml:"allow_from,omitempty" validate:"max=32,dive,cidr" ui:"label=Also answer,widget=list,list=address,order=80,help=Networks reaching the listed interfaces through a router or tunnel" doc:"Networks reaching the listed interfaces through a router or tunnel." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	// DNS filtering: names the intelligence sources list are not resolved.
	BlockCategories []string `json:"block_categories,omitempty" yaml:"block_categories,omitempty" validate:"max=16,dive,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other" ui:"label=Block categories,widget=multi-select,group=Filtering,order=100,help=Names the intelligence sources list in these categories are not resolved" doc:"DNS filtering: names the intelligence sources list are not resolved." sensitive:"none" perm:"field=filtering" audit:"diff" ai:"read"`
	BlockConfidence int      `json:"block_confidence,omitempty" yaml:"block_confidence,omitempty" validate:"min=0,max=100" ui:"label=Least confidence,group=Filtering,order=110,help=Only entries the lists are at least this sure of; 0 takes all" doc:"Only entries the lists are at least this sure of; 0 takes all." sensitive:"none" perm:"field=filtering" audit:"diff" ai:"read" unit:"count"`
	BlockAnswer     string   `json:"block_answer,omitempty" yaml:"block_answer,omitempty" validate:"omitempty,oneof=nxdomain nodata" ui:"label=Answer,widget=select,group=Filtering,order=120,help=nxdomain: the name does not exist (default); nodata: it has no records" doc:"Nxdomain: the name does not exist (default); nodata: it has no records." sensitive:"none" perm:"field=filtering" audit:"diff" ai:"read"`
	AllowDomains    []string `json:"allow_domains,omitempty" yaml:"allow_domains,omitempty" validate:"max=512,dive,hostname_rfc1123" ui:"label=Never block,widget=list,list=fqdn,group=Filtering,order=130,help=These domains and the names below them always resolve" doc:"These domains and the names below them always resolve." sensitive:"none" perm:"field=filtering" audit:"diff" ai:"read" format:"fqdn"`
}

func (DNSResolver) Kind() Kind { return KindDNSResolver }

// DomainForward sends the questions for one domain to its own servers, for
// example an internal directory's domain.
type DomainForward struct {
	Domain  string   `json:"domain" yaml:"domain" validate:"required,hostname_rfc1123" ui:"label=Domain,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn" doc:"The domain forwarded, with all names below it."`
	Servers []string `json:"servers" yaml:"servers" validate:"required,min=1,max=8,dive,dnsupstream" ui:"label=Servers,widget=list,list=server,ordered=yes,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The servers questions for the domain go to, in order."`
}

// DNSRecord is a name the resolver answers itself. A and AAAA records get
// their reverse entries.
type DNSRecord struct {
	_    KindDesc `kind:"name=dns_record,label=DNS record,group=services,perm=services.dns_record,ai=read+propose,risk=low" doc:"DNSRecord is a name the resolver answers itself. A and AAAA records get their reverse entries."`
	Meta `yaml:",inline"`
	Host string `json:"host" yaml:"host" validate:"required,hostname_rfc1123" ui:"label=Name,order=10,help=Fully qualified such as nas.home.arpa" doc:"Fully qualified such as nas.home.arpa." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn"`
	Type string `json:"type" yaml:"type" validate:"required,oneof=A AAAA CNAME TXT" ui:"label=Type,widget=select,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The record type: A, AAAA, CNAME or TXT."`
	// Target is the host an A or AAAA record publishes (I3 of
	// docs/decisions/0033-journeys.md): its addresses are the record's,
	// and follow it; the reverse entries come with them.
	Target Ref[Host] `json:"target_host,omitzero" yaml:"target_host,omitempty" validate:"-" ui:"label=Host,widget=ref-picker,ref=host,role=publishes,order=25,help=An A or AAAA record of a host: its addresses are the record's and follow it" ref:"role=publishes" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"An A or AAAA record of a host: its addresses are the record's and follow it."`
	Value  string    `json:"value,omitempty" yaml:"value,omitempty" validate:"max=255" ui:"label=Value,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The record's data: an address for A and AAAA, a name for CNAME, text for TXT; empty with a host."`
	TTL    int       `json:"ttl,omitempty" yaml:"ttl,omitempty" validate:"omitempty,min=0,max=86400" ui:"label=TTL (s),order=40,help=Default 3600" doc:"Default 3600." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	NoPTR  bool      `json:"no_ptr,omitempty" yaml:"no_ptr,omitempty" validate:"-" ui:"label=Without reverse entry,order=50,help=An A or AAAA record gets its PTR record unless this is set" doc:"An A or AAAA record gets its PTR record unless this is set." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (DNSRecord) Kind() Kind { return KindDNSRecord }

// NTPService keeps the node's clock in step with upstream servers and
// serves time on the listed interfaces.
type NTPService struct {
	_          KindDesc `kind:"name=ntp_service,label=NTP service,group=services,perm=services.ntp_service,ai=read+propose,risk=low" doc:"NTPService keeps the node's clock in step with upstream servers and serves time on the listed interfaces."`
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled time service is not run."`
	Interfaces []Ref[Interface] `json:"interfaces,omitempty" yaml:"interfaces,omitempty" validate:"max=32" ui:"widget=ref-picker,ref=interface,role=listens_on,label=Serve time on interfaces,order=10,help=Empty: keep this node's clock only" doc:"Empty: keep this node's clock only." ref:"role=listens_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Servers    []string         `json:"servers,omitempty" yaml:"servers,omitempty" validate:"max=8,dive,hostorip" ui:"label=Servers,widget=list,list=server,ordered=yes,order=20,help=Without servers and pools: the custom time servers of the node settings" doc:"Without servers and pools: the custom time servers of the node settings." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host"`
	Pools      []string         `json:"pools,omitempty" yaml:"pools,omitempty" validate:"max=4,dive,hostname_rfc1123" ui:"label=Pools,widget=list,list=fqdn,order=30,help=Such as 2.debian.pool.ntp.org" doc:"Such as 2.debian.pool.ntp.org." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn"`
	NTS        bool             `json:"nts,omitempty" yaml:"nts,omitempty" validate:"-" ui:"label=Authenticate servers with NTS,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Accepts time only from servers that authenticate with NTS."`
	AllowFrom  []string         `json:"allow_from,omitempty" yaml:"allow_from,omitempty" validate:"max=32,dive,cidr" ui:"label=Also serve,widget=list,list=address,order=50,help=Networks reaching the listed interfaces through a router or tunnel" doc:"Networks reaching the listed interfaces through a router or tunnel." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	ServeOnly  bool             `json:"serve_only,omitempty" yaml:"serve_only,omitempty" validate:"-" ui:"label=Leave the system clock alone,order=60,help=Track time and serve it without setting the clock: when something else sets it" doc:"Track time and serve it without setting the clock: when something else sets it." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (NTPService) Kind() Kind { return KindNTPService }

// NodeSettings are a node's monitoring thresholds and integrations. The
// object with the narrowest scope that applies to a node is the one it
// uses; a value left empty is the built-in default. Whether the node may
// write to the kernel at all stays a switch of the node itself.
type NodeSettings struct {
	_                  KindDesc `kind:"name=node_settings,label=Node settings,group=settings,perm=settings.node_settings,ai=read+propose,risk=medium" doc:"NodeSettings are a node's monitoring thresholds and integrations. The object with the narrowest scope that applies to a node is the one it uses; a value left empty is the built-in default."`
	Meta               `yaml:",inline"`
	PacketLossPct      float64 `json:"packet_loss_pct,omitempty" yaml:"packet_loss_pct,omitempty" validate:"min=0,max=100" ui:"label=Packet loss threshold (%),group=Thresholds,order=10" sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read" unit:"percent" doc:"Packet loss above this raises an alert."`
	DNSLatencyMs       float64 `json:"dns_latency_ms,omitempty" yaml:"dns_latency_ms,omitempty" validate:"min=0" ui:"label=DNS latency threshold (ms),group=Thresholds,order=20" sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read" unit:"ms" doc:"DNS answers slower than this raise an alert."`
	JitterMs           float64 `json:"jitter_ms,omitempty" yaml:"jitter_ms,omitempty" validate:"min=0" ui:"label=Jitter threshold (ms),group=Thresholds,order=30" sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read" unit:"ms" doc:"Jitter above this raises an alert."`
	RTTMs              float64 `json:"rtt_ms,omitempty" yaml:"rtt_ms,omitempty" validate:"min=0" ui:"label=Round-trip threshold (ms),group=Thresholds,order=40" sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read" unit:"ms" doc:"Round-trip times above this raise an alert."`
	RetransmissionsPct float64 `json:"retransmissions_pct,omitempty" yaml:"retransmissions_pct,omitempty" validate:"min=0,max=100" ui:"label=Retransmissions threshold (%),group=Thresholds,order=50" sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read" unit:"percent" doc:"TCP retransmissions above this raise an alert."`
	FlowRetransPct     float64 `json:"flow_retrans_pct,omitempty" yaml:"flow_retrans_pct,omitempty" validate:"min=0,max=100" ui:"label=Retransmissions per flow (%),group=Thresholds,order=60" sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read" unit:"percent" doc:"Flows with more retransmissions than this are flagged."`
	IncidentCooldown   string  `json:"incident_cooldown,omitempty" yaml:"incident_cooldown,omitempty" validate:"omitempty,duration" ui:"label=Incident cooldown,group=Thresholds,order=70,help=For example 5m" doc:"For example 5m." sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read"`
	ExpectedDownMbps   float64 `json:"expected_down_mbps,omitempty" yaml:"expected_down_mbps,omitempty" validate:"min=0" ui:"label=Expected download (Mbit/s),group=Thresholds,order=80" sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read" unit:"Mbit/s" doc:"The download the uplink should give; the quality grade compares with it."`
	ExpectedUpMbps     float64 `json:"expected_up_mbps,omitempty" yaml:"expected_up_mbps,omitempty" validate:"min=0" ui:"label=Expected upload (Mbit/s),group=Thresholds,order=90" sensitive:"none" perm:"field=thresholds" audit:"diff" ai:"read" unit:"Mbit/s" doc:"The upload the uplink should give; the quality grade compares with it."`

	IPFIXEnabled      bool   `json:"ipfix_enabled,omitempty" yaml:"ipfix_enabled,omitempty" validate:"-" ui:"label=IPFIX export,group=Flow export,order=110" sensitive:"none" perm:"field=flow_export" audit:"diff" ai:"read" doc:"Exports flow records to the collector."`
	IPFIXEndpoint     string `json:"ipfix_endpoint,omitempty" yaml:"ipfix_endpoint,omitempty" validate:"omitempty,hostport" ui:"label=IPFIX collector,group=Flow export,order=120" sensitive:"none" perm:"field=flow_export" audit:"diff" ai:"read" format:"host-port" doc:"The collector's address and port."`
	IPFIXIntervalSec  int    `json:"ipfix_interval_sec,omitempty" yaml:"ipfix_interval_sec,omitempty" validate:"min=0,max=3600" ui:"label=IPFIX interval (s),group=Flow export,order=130" sensitive:"none" perm:"field=flow_export" audit:"diff" ai:"read" unit:"s" doc:"How often flow records are exported; 0 takes 60 s."`
	IPFIXDomainID     uint32 `json:"ipfix_domain_id,omitempty" yaml:"ipfix_domain_id,omitempty" validate:"-" ui:"label=IPFIX observation domain,group=Flow export,order=140" sensitive:"none" perm:"field=flow_export" audit:"diff" ai:"read" unit:"none" doc:"The observation domain the IPFIX records carry."`
	IPFIXProtocol     string `json:"ipfix_protocol,omitempty" yaml:"ipfix_protocol,omitempty" validate:"omitempty,oneof=ipfix netflow9" ui:"label=Flow export protocol,widget=select,group=Flow export,order=145,help=Empty is IPFIX; netflow9 for collectors that only speak NetFlow v9" doc:"Empty is IPFIX; netflow9 for collectors that only speak NetFlow v9." sensitive:"none" perm:"field=flow_export" audit:"diff" ai:"read"`
	FlowCollectorPort int    `json:"flow_collector_port,omitempty" yaml:"flow_collector_port,omitempty" validate:"omitempty,min=1,max=65535" ui:"label=Flow collector port,group=Flow export,order=148,help=Receive IPFIX and NetFlow v9 from switches and routers on this UDP port (4739 is IPFIX's); a filter rule must let them in" sensitive:"none" perm:"field=flow_export" audit:"diff" ai:"read" doc:"Receive IPFIX and NetFlow v9 from switches and routers on this UDP port (4739 is IPFIX's); a filter rule must let them in." unit:"none"`
	EBPFEnabled       bool   `json:"ebpf_enabled,omitempty" yaml:"ebpf_enabled,omitempty" validate:"-" ui:"label=eBPF telemetry,group=Flow export,order=150" sensitive:"none" perm:"field=flow_export" audit:"diff" ai:"read" doc:"Reads TCP quality per flow with eBPF where the kernel allows it."`

	SentryCredential Ref[Credential] `json:"sentry_credential,omitzero" yaml:"sentry_credential,omitempty" validate:"-" ui:"label=Sentry DSN,widget=ref-picker,ref=credential,role=authenticates_with,group=Integrations,order=210" ref:"role=authenticates_with" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The credential with the Sentry DSN crash reports go to; empty sends none."`
	SentryDSN        string          `json:"sentry_dsn,omitempty" yaml:"sentry_dsn,omitempty" validate:"max=512" ui:"label=Sentry DSN (moved),widget=readonly,group=Integrations,order=2109,help=Kept in a credential now; see Sentry DSN" secret:"true" doc:"Kept in a credential now; see Sentry DSN." sensitive:"secret" perm:"field=integrations" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=sentry_credential"`

	GuacamoleURL            string          `json:"guacamole_url,omitempty" yaml:"guacamole_url,omitempty" validate:"omitempty,url,max=512" ui:"label=Guacamole URL,group=Integrations,order=220" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" format:"url" doc:"The Guacamole server's address; empty turns brokered sessions off."`
	GuacamoleConnID         string          `json:"guacamole_conn_id,omitempty" yaml:"guacamole_conn_id,omitempty" validate:"max=128" ui:"label=Guacamole connection,group=Integrations,order=230" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The Guacamole connection used when a resource names none."`
	GuacamoleTemplate       string          `json:"guacamole_template,omitempty" yaml:"guacamole_template,omitempty" validate:"max=512" ui:"label=Connect URL template,group=Integrations,order=240" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The URL a brokered session opens, with placeholders for the connection."`
	GuacamoleAPIUser        string          `json:"guacamole_api_user,omitempty" yaml:"guacamole_api_user,omitempty" validate:"max=128" ui:"label=Guacamole API user,group=Integrations,order=250" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The Guacamole account brokered sessions are made with."`
	GuacamoleCredential     Ref[Credential] `json:"guacamole_credential,omitzero" yaml:"guacamole_credential,omitempty" validate:"-" ui:"label=Guacamole API password,widget=ref-picker,ref=credential,role=authenticates_with,group=Integrations,order=260" ref:"role=authenticates_with" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The credential with the Guacamole account's password."`
	GuacamoleAPIPassword    string          `json:"guacamole_api_password,omitempty" yaml:"guacamole_api_password,omitempty" validate:"max=256" ui:"label=Guacamole API password (moved),widget=readonly,group=Integrations,order=2609,help=Kept in a credential now; see Guacamole API password" secret:"true" doc:"Kept in a credential now; see Guacamole API password." sensitive:"secret" perm:"field=integrations" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=guacamole_credential"`
	GuacamoleRecordingPath  string          `json:"guacamole_recording_path,omitempty" yaml:"guacamole_recording_path,omitempty" validate:"max=512" ui:"label=Guacamole recording path,group=Integrations,order=270" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"Where Guacamole keeps session recordings."`
	GuacamoleTypescriptPath string          `json:"guacamole_typescript_path,omitempty" yaml:"guacamole_typescript_path,omitempty" validate:"max=512" ui:"label=Guacamole typescript path,group=Integrations,order=280" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"Where Guacamole keeps the typescripts of SSH sessions."`

	MobilePushEnabled bool            `json:"mobile_push_enabled,omitempty" yaml:"mobile_push_enabled,omitempty" validate:"-" ui:"label=Push notices to phones,group=Integrations,order=290,help=Paired Testudo apps may register for push; a notice says only that something is new and goes through dateo's relay (ADR 0042)" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"Paired Testudo apps may register for push; a notice says only that something is new and goes through dateo's relay (ADR 0042)."`
	APNsKeyID         string          `json:"apns_key_id,omitempty" yaml:"apns_key_id,omitempty" validate:"omitempty,max=32" ui:"label=APNs key ID,group=Integrations,order=291,help=The ten characters Apple shows with the key (also in AuthKey_<KEY ID>.p8)" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The ten characters Apple shows with the key (also in AuthKey_<KEY ID>.p8)."`
	APNsTeamID        string          `json:"apns_team_id,omitempty" yaml:"apns_team_id,omitempty" validate:"omitempty,max=32" ui:"label=APNs team ID,group=Integrations,order=292,help=The team ID of the Apple Developer account that signs the app" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The team ID of the Apple Developer account that signs the app."`
	APNsTopic         string          `json:"apns_topic,omitempty" yaml:"apns_topic,omitempty" validate:"omitempty,max=128" ui:"label=App bundle ID,group=Integrations,order=293,help=Empty is com.dateo.testudo; set it when you sign the app with your own bundle ID" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"Empty is com.dateo.testudo; set it when you sign the app with your own bundle ID."`
	APNsCredential    Ref[Credential] `json:"apns_credential,omitzero" yaml:"apns_credential,omitempty" validate:"-" ui:"label=APNs key (.p8),widget=ref-picker,ref=credential,role=authenticates_with,group=Integrations,order=294" ref:"role=authenticates_with" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The credential holding the APNs key file (.p8) pushes are signed with; the node sends to Apple directly."`
	MobileVPNEnabled  bool            `json:"mobile_vpn_enabled,omitempty" yaml:"mobile_vpn_enabled,omitempty" validate:"-" ui:"label=VPN for phones,group=Integrations,order=295,help=Paired Testudo apps may register their own WireGuard peer; what it reaches is still up to access grants and the filter rules (ADR 0042)" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"Paired Testudo apps may register their own WireGuard peer; what it reaches is still up to access grants and the filter rules (ADR 0042)."`
	MobileVPNTunnel   Ref[WGTunnel]   `json:"mobile_vpn_tunnel,omitzero" yaml:"mobile_vpn_tunnel,omitempty" validate:"-" ui:"label=Tunnel for phones,widget=ref-picker,ref=wg_tunnel,role=uses,group=Integrations,order=296,help=Empty takes the only road-warrior tunnel" ref:"role=uses" sensitive:"none" perm:"field=integrations" audit:"diff" ai:"read" doc:"The tunnel phones get their peer on; empty takes the only road-warrior tunnel."`

	MaxMindEnabled      bool            `json:"maxmind_enabled,omitempty" yaml:"maxmind_enabled,omitempty" validate:"-" ui:"label=MaxMind databases (moved),group=GeoIP,order=310,widget=readonly,help=Moved to Intelligence sources: the first start of this build made mmdb sources of it (ADR 0032 Q4); kept for older snapshots" readonly:"true" sensitive:"none" perm:"field=geoip" audit:"diff" ai:"read" doc:"Enriches addresses with the MaxMind databases."`
	MaxMindDBDir        string          `json:"maxmind_db_dir,omitempty" yaml:"maxmind_db_dir,omitempty" validate:"max=512" ui:"label=Database directory (moved),group=GeoIP,order=320,widget=readonly,help=Moved to Intelligence sources: the first start of this build made mmdb sources of it (ADR 0032 Q4); kept for older snapshots" readonly:"true" sensitive:"none" perm:"field=geoip" audit:"diff" ai:"read" doc:"Where the MaxMind databases are kept; empty takes the storage directory."`
	MaxMindAccountID    string          `json:"maxmind_account_id,omitempty" yaml:"maxmind_account_id,omitempty" validate:"max=64" ui:"label=Account ID (moved),group=GeoIP,order=330,widget=readonly,help=Moved to Intelligence sources: the first start of this build made mmdb sources of it (ADR 0032 Q4); kept for older snapshots" readonly:"true" sensitive:"none" perm:"field=geoip" audit:"diff" ai:"read" doc:"The MaxMind account the databases are downloaded with."`
	MaxMindCredential   Ref[Credential] `json:"maxmind_credential,omitzero" yaml:"maxmind_credential,omitempty" validate:"-" ui:"label=License key (moved),ref=credential,role=authenticates_with,group=GeoIP,order=340,widget=ref-picker,help=Moved to Intelligence sources: the first start of this build made mmdb sources of it (ADR 0032 Q4); kept for older snapshots" ref:"role=authenticates_with" readonly:"true" sensitive:"none" perm:"field=geoip" audit:"diff" ai:"read" doc:"The credential with the MaxMind licence key."`
	MaxMindLicenseKey   string          `json:"maxmind_license_key,omitempty" yaml:"maxmind_license_key,omitempty" validate:"max=128" ui:"label=License key (moved),group=GeoIP,order=3409,widget=readonly,help=Moved to Intelligence sources: the first start of this build made mmdb sources of it (ADR 0032 Q4); kept for older snapshots" secret:"true" doc:"Kept in a credential now; see License key." sensitive:"secret" perm:"field=geoip" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=maxmind_credential"`
	MaxMindEditions     string          `json:"maxmind_editions,omitempty" yaml:"maxmind_editions,omitempty" validate:"max=256" ui:"label=Editions (moved),group=GeoIP,order=350,widget=readonly,help=Moved to Intelligence sources: the first start of this build made mmdb sources of it (ADR 0032 Q4); kept for older snapshots" doc:"Edition IDs separated by commas." readonly:"true" sensitive:"none" perm:"field=geoip" audit:"diff" ai:"read"`
	MaxMindAutoUpdate   bool            `json:"maxmind_auto_update,omitempty" yaml:"maxmind_auto_update,omitempty" validate:"-" ui:"label=Update automatically (moved),group=GeoIP,order=360,widget=readonly,help=Moved to Intelligence sources: the first start of this build made mmdb sources of it (ADR 0032 Q4); kept for older snapshots" readonly:"true" sensitive:"none" perm:"field=geoip" audit:"diff" ai:"read" doc:"Downloads new MaxMind databases on their schedule."`
	MaxMindRefreshHours int             `json:"maxmind_refresh_hours,omitempty" yaml:"maxmind_refresh_hours,omitempty" validate:"min=0,max=8760" ui:"label=Update every (hours) (moved),group=GeoIP,order=370,widget=readonly,help=Moved to Intelligence sources: the first start of this build made mmdb sources of it (ADR 0032 Q4); kept for older snapshots" readonly:"true" sensitive:"none" perm:"field=geoip" audit:"diff" ai:"read" unit:"h" doc:"How often the databases are checked for updates; 0 takes the default."`

	// How the node itself resolves names and keeps time, and what DHCP
	// hands out when a scope does not say (ADR 0015). Empty is "system".
	DNSMode               string   `json:"dns_mode,omitempty" yaml:"dns_mode,omitempty" validate:"omitempty,oneof=system custom" ui:"label=DNS servers this firewall uses,widget=select,group=Name resolution & time,order=410,help=system: the built-in resolver when it runs here and otherwise the operating system's servers (what DHCP on the uplink learned)" doc:"How the node itself resolves names and keeps time, and what DHCP hands out when a scope does not say (ADR 0015). Empty is \"system\"." sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read"`
	DNSServers            []string `json:"dns_servers,omitempty" yaml:"dns_servers,omitempty" validate:"required_if=DNSMode custom,max=8,dive,dnsupstream" ui:"label=Custom DNS servers,widget=list,list=server,ordered=yes,group=Name resolution & time,order=420,help=Address and optionally @port; #name for DNS over TLS such as 9.9.9.9#dns.quad9.net" doc:"Address and optionally @port; #name for DNS over TLS such as 9.9.9.9#dns.quad9.net." sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read"`
	SearchDomains         []string `json:"search_domains,omitempty" yaml:"search_domains,omitempty" validate:"max=6,dive,fqdn_or_wildcard" ui:"label=Search domains,widget=list,list=domain,ordered=yes,group=Name resolution & time,order=430" sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read" doc:"The domains the node appends to short names, in order."`
	NTPMode               string   `json:"ntp_mode,omitempty" yaml:"ntp_mode,omitempty" validate:"omitempty,oneof=system custom" ui:"label=Time sources,widget=select,group=Name resolution & time,order=440,help=system: the time service's servers when it runs here and otherwise the operating system's" doc:"System: the time service's servers when it runs here and otherwise the operating system's." sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read"`
	NTPServers            []string `json:"ntp_servers,omitempty" yaml:"ntp_servers,omitempty" validate:"required_if=NTPMode custom,max=8,dive,ntpserver" ui:"label=Custom time servers,widget=list,list=server,ordered=yes,group=Name resolution & time,order=450,help=Host or address; nts: in front for NTS such as nts:time.cloudflare.com" doc:"Host or address; nts: in front for NTS such as nts:time.cloudflare.com." sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read"`
	TimeZone              string   `json:"time_zone,omitempty" yaml:"time_zone,omitempty" validate:"omitempty,tzname" ui:"label=Time zone,group=Name resolution & time,order=460,help=For the console and logs such as Europe/Berlin; empty is the operating system's" doc:"For the console and logs such as Europe/Berlin; empty is the operating system's." sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read"`
	DHCPDefaultDNS        string   `json:"dhcp_default_dns,omitempty" yaml:"dhcp_default_dns,omitempty" validate:"omitempty,oneof=this_firewall global custom" ui:"label=DHCP hands out as DNS,widget=select,group=Name resolution & time,order=470,help=this_firewall: the interface's address; global: the servers this firewall uses; custom: the list below" doc:"This_firewall: the interface's address; global: the servers this firewall uses; custom: the list below." sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read"`
	DHCPDefaultDNSServers []string `json:"dhcp_default_dns_servers,omitempty" yaml:"dhcp_default_dns_servers,omitempty" validate:"required_if=DHCPDefaultDNS custom,max=8,dive,ip" ui:"label=DHCP custom DNS servers,widget=list,list=address,ordered=yes,group=Name resolution & time,order=475" sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read" format:"ip" doc:"The DNS servers DHCP hands out when the default is custom."`
	DHCPDefaultNTP        string   `json:"dhcp_default_ntp,omitempty" yaml:"dhcp_default_ntp,omitempty" validate:"omitempty,oneof=this_firewall global" ui:"label=DHCP hands out as NTP,widget=select,group=Name resolution & time,order=480" sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read" doc:"What DHCP hands out as time server: this firewall or the global servers; empty hands out none."`
	DHCPDefaultDomain     string   `json:"dhcp_default_domain,omitempty" yaml:"dhcp_default_domain,omitempty" validate:"omitempty,fqdn_or_wildcard" ui:"label=DHCP domain,group=Name resolution & time,order=490" sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read" doc:"The domain name DHCP hands out; empty hands out none."`
	DHCPDefaultLease      string   `json:"dhcp_default_lease,omitempty" yaml:"dhcp_default_lease,omitempty" validate:"omitempty,duration" ui:"label=DHCP lease,group=Name resolution & time,order=495,help=Such as 12h; empty is 1h" doc:"Such as 12h; empty is 1h." sensitive:"none" perm:"field=name_resolution_time" audit:"diff" ai:"read"`
	// The sign-in page (docs/development/design-system/components/LoginPage).
	LoginNotice       string `json:"login_notice,omitempty" yaml:"login_notice,omitempty" validate:"max=600" ui:"label=Sign-in notice,widget=textarea,group=Sign-in page,order=500,help=Shown beside the sign-in form; the first line is bold; at most four lines" doc:"The sign-in page (docs/development/design-system/components/LoginPage)." sensitive:"none" perm:"field=sign_in_page" audit:"diff" ai:"read"`
	LoginHideIdentity bool   `json:"login_hide_identity,omitempty" yaml:"login_hide_identity,omitempty" validate:"-" ui:"label=Hide this node's name and version before sign-in,group=Sign-in page,order=510" sensitive:"none" perm:"field=sign_in_page" audit:"diff" ai:"read" doc:"Hides the node's name and version on the sign-in page."`
	// The assistant (docs/decisions/0034-ai-assistant.md, AI1): off until an
	// endpoint is named; switched off here for a whole site at once.
	AssistantEnabled       bool            `json:"assistant_enabled,omitempty" yaml:"assistant_enabled,omitempty" validate:"-" ui:"label=Assistant,group=Assistant,order=700,help=Off stops every running turn of the members this applies to" sensitive:"none" perm:"field=assistant" audit:"diff" ai:"read" doc:"The assistant (docs/decisions/0034-ai-assistant.md, AI1): off until an endpoint is named; switched off here for a whole site at once."`
	AssistantEndpoint      Ref[AIEndpoint] `json:"assistant_endpoint,omitzero" yaml:"assistant_endpoint,omitempty" validate:"-" ui:"label=Model,widget=ref-picker,ref=ai_endpoint,role=uses,group=Assistant,order=710" ref:"role=uses" sensitive:"none" perm:"field=assistant" audit:"diff" ai:"read" doc:"The endpoint the assistant asks."`
	AssistantLocalOnly     bool            `json:"assistant_local_only,omitempty" yaml:"assistant_local_only,omitempty" validate:"-" ui:"label=Local models only,group=Assistant,order=720,help=Only local endpoints whose address is private; nothing leaves the network" sensitive:"none" perm:"field=assistant" audit:"diff" ai:"read" doc:"Only local endpoints whose address is loopback or private at every call; nothing leaves the network."`
	AssistantTurnsPerHour  int             `json:"assistant_turns_per_hour,omitempty" yaml:"assistant_turns_per_hour,omitempty" validate:"min=0,max=10000" ui:"label=Questions per hour and person,group=Assistant,order=730,help=Empty is 60" sensitive:"none" perm:"field=assistant" audit:"diff" ai:"read" unit:"count" doc:"How many questions a person may ask in an hour; empty is 60."`
	AssistantTokensPerDay  int             `json:"assistant_tokens_per_day,omitempty" yaml:"assistant_tokens_per_day,omitempty" validate:"min=0,max=100000000" ui:"label=Tokens per day and person,group=Assistant,order=740,help=Empty is 400000" sensitive:"none" perm:"field=assistant" audit:"diff" ai:"read" unit:"count" doc:"How many tokens a person's questions and answers may use in a day; empty is 400,000."`
	AssistantCloudBudget   float64         `json:"assistant_cloud_budget,omitempty" yaml:"assistant_cloud_budget,omitempty" validate:"min=0,max=1000000" ui:"label=Cloud budget per month,group=Assistant,order=750,help=In the endpoints' price currency; empty or 0: no cloud model is asked" sensitive:"none" perm:"field=assistant" audit:"diff" ai:"read" unit:"none" doc:"What cloud models may cost in a month, in the endpoints' price currency; empty or 0: no cloud model is asked."`
	AssistantRetentionDays int             `json:"assistant_retention_days,omitempty" yaml:"assistant_retention_days,omitempty" validate:"min=0,max=3650" ui:"label=Keep conversations,group=Assistant,order=760,help=Days; empty is 30" sensitive:"none" perm:"field=assistant" audit:"diff" ai:"read" unit:"count" doc:"How many days conversations are kept; empty is 30."`
	AssistantAuditText     bool            `json:"assistant_audit_text,omitempty" yaml:"assistant_audit_text,omitempty" validate:"-" ui:"label=Questions and answers in the audit log,group=Assistant,order=770,help=Off: the audit log keeps what was checked and proposed and not the words" sensitive:"none" perm:"field=assistant" audit:"diff" ai:"read" doc:"Whether the audit log keeps the words of questions and answers (redacted); off keeps what was checked and proposed."`
	// The active scan's SNMPv2c probe (network devices ADR N2): off unless a
	// community is named here.
	ScanSNMPCommunity Ref[Credential] `json:"scan_snmp_community,omitzero" yaml:"scan_snmp_community,omitempty" validate:"-" ui:"label=SNMPv2c community for scans,widget=ref-picker,ref=credential,role=authenticates_with,group=Network scan,order=590,help=Active scans ask every host they find for its name with this community in clear text; empty: no SNMP. Switches are read with SNMPv3 profiles under Network devices" doc:"The active scan's SNMPv2c probe (network devices ADR N2): off unless a community is named here." ref:"role=authenticates_with" sensitive:"none" perm:"field=network_scan" audit:"diff" ai:"read"`
	// The morning summary (docs/decisions/0021-overview-dashboards.md): once a
	// day what the Overview says, by mail, webhook or both. The cluster's
	// leader sends it.
	SummaryAt                string          `json:"summary_at,omitempty" yaml:"summary_at,omitempty" validate:"omitempty,datetime=15:04" ui:"label=Send at,group=Morning summary,order=600,help=Local time such as 07:30; empty sends none" doc:"The morning summary (docs/decisions/0021-overview-dashboards.md): once a day what the Overview says, by mail, webhook or both. The cluster's leader sends it." sensitive:"none" perm:"field=morning_summary" audit:"diff" ai:"read"`
	SummaryMailTo            []string        `json:"summary_mail_to,omitempty" yaml:"summary_mail_to,omitempty" validate:"max=16,dive,email" ui:"label=Mail to,widget=list,list=email,group=Morning summary,order=610" sensitive:"none" perm:"field=morning_summary" audit:"diff" ai:"read" format:"email" doc:"Who gets the morning summary by mail; empty sends none."`
	SummaryMailServer        string          `json:"summary_mail_server,omitempty" yaml:"summary_mail_server,omitempty" validate:"required_with=SummaryMailTo,omitempty,hostport" ui:"label=Mail server,group=Morning summary,order=620,help=host:port (STARTTLS when offered)" doc:"Host:port (STARTTLS when offered)." sensitive:"none" perm:"field=morning_summary" audit:"diff" ai:"read" format:"host-port"`
	SummaryMailUser          string          `json:"summary_mail_user,omitempty" yaml:"summary_mail_user,omitempty" validate:"max=256" ui:"label=Mail user,group=Morning summary,order=630" sensitive:"none" perm:"field=morning_summary" audit:"diff" ai:"read" doc:"The account name for the mail server; empty sends without logging in."`
	SummaryMailCredential    Ref[Credential] `json:"summary_mail_credential,omitzero" yaml:"summary_mail_credential,omitempty" validate:"-" ui:"label=Mail password,widget=ref-picker,ref=credential,role=authenticates_with,group=Morning summary,order=640" ref:"role=authenticates_with" sensitive:"none" perm:"field=morning_summary" audit:"diff" ai:"read" doc:"The credential with the password of the mail account the summary is sent from."`
	SummaryMailFrom          string          `json:"summary_mail_from,omitempty" yaml:"summary_mail_from,omitempty" validate:"required_with=SummaryMailTo,omitempty,email" ui:"label=Sender,group=Morning summary,order=650" sensitive:"none" perm:"field=morning_summary" audit:"diff" ai:"read" format:"email" doc:"The sender address of the morning summary."`
	SummaryWebhook           string          `json:"summary_webhook,omitempty" yaml:"summary_webhook,omitempty" validate:"omitempty,url,max=512" ui:"label=Webhook,group=Morning summary,order=660,help=Receives a JSON POST whose text field Slack and Mattermost show; a secret in the address belongs in a credential of type query" doc:"Receives a JSON POST whose text field Slack and Mattermost show; a secret in the address belongs in a credential of type query." sensitive:"none" perm:"field=morning_summary" audit:"diff" ai:"read" format:"url"`
	SummaryWebhookCredential Ref[Credential] `json:"summary_webhook_credential,omitzero" yaml:"summary_webhook_credential,omitempty" validate:"-" ui:"label=Webhook credential,widget=ref-picker,ref=credential,role=authenticates_with,group=Morning summary,order=670" ref:"role=authenticates_with" sensitive:"none" perm:"field=morning_summary" audit:"diff" ai:"read" doc:"The credential with the webhook's URL or token the summary is posted to."`
}

func (NodeSettings) Kind() Kind { return KindNodeSettings }

// Bond joins network devices of a node into one link: LACP (802.3ad) with
// a switch, or active-backup without one. Testudo creates the device and
// enslaves the members; an interface of the model gives it addresses.
type Bond struct {
	_          KindDesc `kind:"name=bond,label=Bond,group=interfaces,perm=interfaces.bond,ai=read+propose,risk=low" doc:"Bond joins network devices of a node into one link: LACP (802.3ad) with a switch, or active-backup without one. Testudo creates the device and enslaves the members; an interface of the model gives it addresses."`
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled bond is kept but not configured."`
	Device     string           `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Name of the bond such as bond0" doc:"Name of the bond such as bond0." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Members    []Ref[Interface] `json:"members" yaml:"members" validate:"required,min=1,max=16" ui:"widget=ref-picker,ref=interface,role=built_on,label=Members,order=20,help=Devices joined into the bond" doc:"Devices joined into the bond." ref:"role=built_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Mode       string           `json:"mode" yaml:"mode" validate:"required,oneof=802.3ad active-backup balance-rr balance-xor broadcast balance-tlb balance-alb" ui:"label=Mode,widget=select,order=30,help=802.3ad is LACP with a switch" doc:"802.3ad is LACP with a switch." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	LACPRate   string           `json:"lacp_rate,omitempty" yaml:"lacp_rate,omitempty" validate:"omitempty,oneof=slow fast" ui:"label=LACP rate,widget=select,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How often LACP partners exchange messages in 802.3ad mode; empty is slow (every 30 s)."`
	HashPolicy string           `json:"hash_policy,omitempty" yaml:"hash_policy,omitempty" validate:"omitempty,oneof=layer2 layer2+3 layer3+4 encap2+3 encap3+4" ui:"label=Transmit hash,widget=select,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How traffic is spread over the members; empty takes the kernel's default (layer2)."`
	MIIMon     int              `json:"miimon,omitempty" yaml:"miimon,omitempty" validate:"min=0,max=10000" ui:"label=Link check interval (ms),order=60,help=Empty is 100" doc:"Empty is 100." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	Primary    Ref[Interface]   `json:"primary,omitzero" yaml:"primary,omitempty" validate:"-" ui:"widget=ref-picker,ref=interface,role=uses,label=Primary member,order=70,help=For active-backup and the balance-tlb and balance-alb modes" doc:"For active-backup and the balance-tlb and balance-alb modes." ref:"role=uses" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (Bond) Kind() Kind { return KindBond }

// Bridge switches between network devices of a node.
type Bridge struct {
	_             KindDesc `kind:"name=bridge,label=Bridge,group=interfaces,perm=interfaces.bridge,ai=read+propose,risk=low" doc:"Bridge switches between network devices of a node."`
	Meta          `yaml:",inline"`
	Enabled       bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled bridge is kept but not configured."`
	Device        string           `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Name of the bridge such as br0" doc:"Name of the bridge such as br0." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Ports         []Ref[Interface] `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=64" ui:"widget=ref-picker,ref=interface,role=built_on,label=Ports,order=20" ref:"role=built_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interfaces joined to the bridge."`
	STP           bool             `json:"stp,omitempty" yaml:"stp,omitempty" validate:"-" ui:"label=Spanning tree,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Runs the spanning tree protocol on the bridge to break loops."`
	VLANFiltering bool             `json:"vlan_filtering,omitempty" yaml:"vlan_filtering,omitempty" validate:"-" ui:"label=VLAN-aware,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Makes the bridge forward by VLAN, so its ports can carry tagged VLANs."`
	FilterPorts   bool             `json:"filter_ports,omitempty" yaml:"filter_ports,omitempty" validate:"-" ui:"label=Filter between ports,order=50,help=The firewall's rules also apply to hosts on this bridge talking to each other (br_netfilter for this bridge only): traffic inside its zone passes only as the zone and the rules say; hosts behind another switch on a port still reach each other there" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Hands the IP traffic between the bridge's ports to the packet filter (br_netfilter, for this bridge alone): the firewall's rules then also apply to hosts on the same segment, and traffic inside the bridge's zone passes only as the zone (Allow traffic inside the zone) and the rules say. Hosts behind another switch on one port still reach each other there."`
}

func (Bridge) Kind() Kind { return KindBridge }

// VLAN is a tagged sub-interface of a node's device.
type VLAN struct {
	_        KindDesc `kind:"name=vlan,label=VLAN,group=interfaces,perm=interfaces.vlan,ai=read+propose,risk=low" doc:"VLAN is a tagged sub-interface of a node's device."`
	Meta     `yaml:",inline"`
	Enabled  bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled VLAN is kept but not configured."`
	Device   string         `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Name such as eth0.100" doc:"Name such as eth0.100." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Parent   Ref[Interface] `json:"parent" yaml:"parent" validate:"required" ui:"widget=ref-picker,ref=interface,role=built_on,label=Parent device,order=20" ref:"role=built_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The device the VLAN is tagged on."`
	VID      int            `json:"vid" yaml:"vid" validate:"required,min=1,max=4094" ui:"label=VLAN ID,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"The VLAN's 802.1Q tag."`
	Protocol string         `json:"protocol,omitempty" yaml:"protocol,omitempty" validate:"omitempty,oneof=802.1q 802.1ad" ui:"label=Protocol,widget=select,order=40,help=802.1ad for an outer tag (QinQ)" doc:"802.1ad for an outer tag (QinQ)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (VLAN) Kind() Kind { return KindVLAN }

// PPPoE is a dial-up link over Ethernet to a provider: a PPP device (such
// as ppp0) that an interface of the model can put in a zone.
type PPPoE struct {
	_            KindDesc `kind:"name=pppoe,label=PPPoE link,group=interfaces,perm=interfaces.pppoe,ai=read+propose,risk=low" doc:"PPPoE is a dial-up link over Ethernet to a provider: a PPP device (such as ppp0) that an interface of the model can put in a zone."`
	Meta         `yaml:",inline"`
	Enabled      bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled PPPoE link is not dialled."`
	Device       string          `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=Name of the PPP device such as ppp0" doc:"Name of the PPP device such as ppp0." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Parent       Ref[Interface]  `json:"parent" yaml:"parent" validate:"required" ui:"widget=ref-picker,ref=interface,role=built_on,label=Ethernet device,order=20" ref:"role=built_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The Ethernet device PPPoE runs over."`
	Username     string          `json:"username" yaml:"username" validate:"required,max=128" ui:"label=User name,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The account name given to the provider."`
	Credential   Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Password,widget=ref-picker,ref=credential,role=authenticates_with,order=40" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the PPPoE password."`
	Password     string          `json:"password,omitempty" yaml:"password,omitempty" validate:"max=128" ui:"label=Password (moved),widget=readonly,order=409,help=Kept in a credential now; see Password" secret:"true" doc:"Kept in a credential now; see Password." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	ServiceName  string          `json:"service_name,omitempty" yaml:"service_name,omitempty" validate:"max=64" ui:"label=Service name,order=50,help=Only when the provider asks for one" doc:"Only when the provider asks for one." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	MTU          int             `json:"mtu,omitempty" yaml:"mtu,omitempty" validate:"omitempty,min=576,max=1500" ui:"label=MTU,order=60,help=Empty is 1492" doc:"Empty is 1492." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"bytes"`
	DefaultRoute bool            `json:"default_route,omitempty" yaml:"default_route,omitempty" validate:"-" ui:"label=Default route,order=70" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Makes the PPPoE link the default route."`
	PeerDNS      bool            `json:"peer_dns,omitempty" yaml:"peer_dns,omitempty" validate:"-" ui:"label=Use the provider's name servers,order=80" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Uses the provider's name servers for the node's own lookups."`
	IPv6         bool            `json:"ipv6,omitempty" yaml:"ipv6,omitempty" validate:"-" ui:"label=IPv6,order=90,help=Negotiates a link-local address; the prefix comes by DHCPv6" doc:"Negotiates a link-local address; the prefix comes by DHCPv6." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (PPPoE) Kind() Kind { return KindPPPoE }

// DHCPRelay passes DHCP requests of clients on the listed interfaces to
// DHCP servers elsewhere, for IPv4 and IPv6 alike: the family of each
// server decides. An interface is either relayed or served by a DHCP scope
// of the same family.
type DHCPRelay struct {
	_          KindDesc `kind:"name=dhcp_relay,label=DHCP relay,group=services,perm=services.dhcp_relay,ai=read+propose,risk=low" doc:"DHCPRelay passes DHCP requests of clients on the listed interfaces to DHCP servers elsewhere, for IPv4 and IPv6 alike: the family of each server decides. An interface is either relayed or served by a DHCP scope of the same family."`
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled relay is kept but not run."`
	Interfaces []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=64" ui:"widget=ref-picker,ref=interface,role=listens_on,label=Client interfaces,order=10" ref:"role=listens_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interfaces whose clients' DHCP requests are relayed to the servers."`
	Servers    []string         `json:"servers" yaml:"servers" validate:"required,min=1,max=8,dive,ip" ui:"label=DHCP servers,widget=list,list=address,order=20,help=IPv4 or IPv6 addresses" doc:"IPv4 or IPv6 addresses." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
}

func (DHCPRelay) Kind() Kind { return KindDHCPRelay }

// DHCPv6Client asks a provider's DHCPv6 server on an upstream interface
// for an address, a delegated prefix, or both. Each delegation gives one
// /64 of the prefix to a LAN interface, by subnet number; a router
// advertisement for that interface announces whatever prefix it has.
type DHCPv6Client struct {
	_            KindDesc `kind:"name=dhcpv6_client,label=DHCPv6 client,group=interfaces,perm=interfaces.dhcpv6_client,ai=read+propose,risk=low" doc:"DHCPv6Client asks a provider's DHCPv6 server on an upstream interface for an address, a delegated prefix, or both. Each delegation gives one /64 of the prefix to a LAN interface, by subnet number; a router advertisement for that interface announces whatever prefix it has."`
	Meta         `yaml:",inline"`
	Enabled      bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled client asks for nothing."`
	Interface    Ref[Interface]     `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=client_on,label=Upstream interface,order=10" ref:"role=client_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The upstream interface prefixes are asked for on."`
	Address      bool               `json:"address,omitempty" yaml:"address,omitempty" validate:"-" ui:"label=Ask for an address,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Asks the upstream for an address for the interface itself, besides the prefix."`
	PrefixLength int                `json:"prefix_length,omitempty" yaml:"prefix_length,omitempty" validate:"omitempty,min=40,max=64" ui:"label=Delegated prefix length,order=30,help=Empty asks for no prefix; 56 is common" doc:"Empty asks for no prefix; 56 is common." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	Delegate     []PrefixAssignment `json:"delegate,omitempty" yaml:"delegate,omitempty" validate:"max=64,dive" ui:"label=LAN interfaces,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The LAN interfaces that get a part of the delegated prefix each."`
}

// PrefixAssignment gives one /64 of a delegated prefix to an interface.
type PrefixAssignment struct {
	Interface Ref[Interface] `json:"interface" yaml:"interface" validate:"required" ui:"widget=ref-picker,ref=interface,role=delegates_to,label=Interface,order=10" ref:"role=delegates_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The LAN interface that gets a /64 of the delegated prefix."`
	SubnetID  int            `json:"subnet_id" yaml:"subnet_id" validate:"min=0,max=65535" ui:"label=Subnet number,order=20,help=Which /64 of the prefix" doc:"Which /64 of the prefix." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
}

func (DHCPv6Client) Kind() Kind { return KindDHCPv6Client }

// LogExport sends records of the chosen categories to a log collector or
// SIEM: syslog or CEF over UDP, TCP or TLS, or JSON lines.
type LogExport struct {
	_          KindDesc `kind:"name=log_export,label=Log export,group=logging,perm=logging.log_export,ai=read+propose,risk=low" doc:"LogExport sends records of the chosen categories to a log collector or SIEM: syslog or CEF over UDP, TCP or TLS, or JSON lines."`
	Meta       `yaml:",inline"`
	Enabled    bool     `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled export sends nothing."`
	Address    string   `json:"address" yaml:"address" validate:"required,hostport" ui:"label=Collector,order=10,help=host:port" doc:"Host:port." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port"`
	Transport  string   `json:"transport" yaml:"transport" validate:"required,oneof=udp tcp tls" ui:"label=Transport,widget=select,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How the logs are sent: udp, tcp or tls."`
	Format     string   `json:"format" yaml:"format" validate:"required,oneof=rfc5424 cef json" ui:"label=Format,widget=select,order=30,help=Syslog with structured data or CEF in syslog or one JSON object per line" doc:"Syslog with structured data or CEF in syslog or one JSON object per line." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Categories []string `json:"categories" yaml:"categories" validate:"required,min=1,max=5,dive,oneof=firewall alerts audit access config" ui:"label=What to send,widget=checkboxes,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Which logs are sent: firewall, alerts, audit, access or config."`
	Facility   string   `json:"facility,omitempty" yaml:"facility,omitempty" validate:"omitempty,oneof=local0 local1 local2 local3 local4 local5 local6 local7" ui:"label=Syslog facility,widget=select,order=50,help=Empty is local4" doc:"Empty is local4." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	CA         string   `json:"ca,omitempty" yaml:"ca,omitempty" validate:"max=16384" ui:"label=CA certificates (PEM),widget=textarea,order=60,help=For TLS; empty uses the system's" doc:"For TLS; empty uses the system's." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	ServerName string   `json:"server_name,omitempty" yaml:"server_name,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Server name,order=70,help=For TLS when it differs from the collector's host" doc:"For TLS when it differs from the collector's host." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn"`
}

func (LogExport) Kind() Kind { return KindLogExport }

// SNMPUser is an SNMPv3 user of the node's SNMP agent: authenticated with
// SHA-256 and encrypted with AES, read-only. Community strings (SNMPv1 and
// v2c) are not offered.
type SNMPUser struct {
	_              KindDesc `kind:"name=snmp_user,label=SNMP user,group=services,perm=services.snmp_user,ai=read+propose,risk=low" doc:"SNMPUser is an SNMPv3 user of the node's SNMP agent: authenticated with SHA-256 and encrypted with AES, read-only. Community strings (SNMPv1 and v2c) are not offered."`
	Meta           `yaml:",inline"`
	Username       string          `json:"username" yaml:"username" validate:"required,objname,max=32" ui:"label=User name,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The SNMPv3 user name."`
	AuthCredential Ref[Credential] `json:"auth_credential,omitzero" yaml:"auth_credential,omitempty" validate:"-" ui:"label=Authentication password,widget=ref-picker,ref=credential,role=authenticates_with,order=20" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the user's authentication password."`
	AuthPassword   string          `json:"auth_password" yaml:"auth_password" validate:"max=128" ui:"label=Authentication password (moved),widget=readonly,order=209,help=Kept in a credential now; see Authentication password" secret:"true" doc:"Kept in a credential now; see Authentication password." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=auth_credential"`
	PrivCredential Ref[Credential] `json:"priv_credential,omitzero" yaml:"priv_credential,omitempty" validate:"-" ui:"label=Privacy password,widget=ref-picker,ref=credential,role=authenticates_with,order=30" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the user's privacy password."`
	PrivPassword   string          `json:"priv_password" yaml:"priv_password" validate:"max=128" ui:"label=Privacy password (moved),widget=readonly,order=309,help=Kept in a credential now; see Privacy password" secret:"true" doc:"Kept in a credential now; see Privacy password." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=priv_credential"`
}

func (SNMPUser) Kind() Kind { return KindSNMPUser }

// SNMPAgent answers SNMPv3 requests on the listed interfaces, from the
// listed networks only: the interface counters, addresses and routes of
// the node (IF-MIB, IP-MIB and the like), read-only.
type SNMPAgent struct {
	_          KindDesc `kind:"name=snmp_agent,label=SNMP agent,group=services,perm=services.snmp_agent,ai=read+propose,risk=low" doc:"SNMPAgent answers SNMPv3 requests on the listed interfaces, from the listed networks only: the interface counters, addresses and routes of the node (IF-MIB, IP-MIB and the like), read-only."`
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled agent answers nobody."`
	Interfaces []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=16" ui:"widget=ref-picker,ref=interface,role=listens_on,label=Interfaces,order=10" ref:"role=listens_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The interfaces the agent answers on."`
	AllowFrom  []string         `json:"allow_from" yaml:"allow_from" validate:"required,min=1,max=32,dive,cidr" ui:"label=Allowed networks,widget=list,list=address,order=20,help=The monitoring systems" doc:"The monitoring systems." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	Users      []Ref[SNMPUser]  `json:"users" yaml:"users" validate:"required,min=1,max=16" ui:"label=Users,widget=ref-picker,ref=snmp_user,role=answers,order=30" ref:"role=answers" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The SNMPv3 users the agent answers."`
	Location   string           `json:"location,omitempty" yaml:"location,omitempty" validate:"max=255" ui:"label=Location,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The location the agent reports (sysLocation)."`
	Contact    string           `json:"contact,omitempty" yaml:"contact,omitempty" validate:"max=255" ui:"label=Contact,order=50" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The contact the agent reports (sysContact)."`
}

func (SNMPAgent) Kind() Kind { return KindSNMPAgent }

// IPsecTunnel is a route-based IKEv2 site-to-site tunnel to another
// firewall, a cloud VPN gateway or a partner. Its traffic goes through an
// XFRM device of its own, which an interface of the model puts in a zone;
// the networks behind the peer are routed through that device.
type IPsecTunnel struct {
	_              KindDesc `kind:"name=ipsec_tunnel,label=IPsec tunnel,group=vpn,perm=vpn.ipsec_tunnel,ai=read,risk=high" doc:"IPsecTunnel is a route-based IKEv2 site-to-site tunnel to another firewall, a cloud VPN gateway or a partner. Its traffic goes through an XFRM device of its own, which an interface of the model puts in a zone; the networks behind the peer are routed through that device."`
	Meta           `yaml:",inline"`
	Enabled        bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled tunnel is kept but not configured."`
	Device         string          `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=The tunnel's device such as ipsec0" doc:"The tunnel's device such as ipsec0." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	InterfaceID    int             `json:"interface_id" yaml:"interface_id" validate:"required,min=1,max=65535" ui:"label=Interface ID,order=15,help=Unique per node; ties the tunnel to its device" doc:"Unique per node; ties the tunnel to its device." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	LocalAddress   string          `json:"local_address,omitempty" yaml:"local_address,omitempty" validate:"omitempty,ip" ui:"label=Local address,order=20,help=Empty uses the address the route to the peer leaves from" doc:"Empty uses the address the route to the peer leaves from." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip"`
	RemoteAddress  string          `json:"remote_address,omitempty" yaml:"remote_address,omitempty" validate:"omitempty,max=253" ui:"label=Peer address,order=30,help=Address or host name; empty only answers a peer that connects" doc:"Address or host name; empty only answers a peer that connects." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	LocalID        string          `json:"local_id,omitempty" yaml:"local_id,omitempty" validate:"max=255" ui:"label=Local identity,order=40,help=Empty is the local address" doc:"Empty is the local address." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	RemoteID       string          `json:"remote_id,omitempty" yaml:"remote_id,omitempty" validate:"max=255" ui:"label=Peer identity,order=50,help=Empty is the peer address" doc:"Empty is the peer address." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Credential     Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Pre-shared key,widget=ref-picker,ref=credential,role=authenticates_with,order=60" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the tunnel's pre-shared key; empty when certificates authenticate it."`
	PSK            string          `json:"psk" yaml:"psk" validate:"max=256" ui:"label=Pre-shared key (moved),widget=readonly,order=609,help=Kept in a credential now; see Pre-shared key" secret:"true" doc:"Kept in a credential now; see Pre-shared key." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	LocalNetworks  []string        `json:"local_networks,omitempty" yaml:"local_networks,omitempty" validate:"max=32,dive,cidr" ui:"label=Local networks,widget=list,list=address,order=70,help=Empty is everything (0.0.0.0/0 and ::/0)" doc:"Empty is everything (0.0.0.0/0 and ::/0)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	RemoteNetworks []string        `json:"remote_networks" yaml:"remote_networks" validate:"required,min=1,max=32,dive,cidr" ui:"label=Remote networks,widget=list,list=address,order=80,help=Routed through the tunnel" doc:"Routed through the tunnel." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	IKEProposals   []string        `json:"ike_proposals,omitempty" yaml:"ike_proposals,omitempty" validate:"max=8,dive,max=128" ui:"label=IKE proposals,widget=list,list=text,ordered=yes,order=90,help=Empty is aes256gcm16-prfsha384-ecp384 and aes256-sha256-modp2048" doc:"Empty is aes256gcm16-prfsha384-ecp384 and aes256-sha256-modp2048." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	ESPProposals   []string        `json:"esp_proposals,omitempty" yaml:"esp_proposals,omitempty" validate:"max=8,dive,max=128" ui:"label=ESP proposals,widget=list,list=text,ordered=yes,order=100,help=Empty is aes256gcm16-ecp384 and aes256-sha256-modp2048" doc:"Empty is aes256gcm16-ecp384 and aes256-sha256-modp2048." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	StartAction    string          `json:"start_action,omitempty" yaml:"start_action,omitempty" validate:"omitempty,oneof=start trap none" ui:"label=Start,widget=select,order=110,help=start brings it up at once; trap on the first packet; none waits for the peer" doc:"Start brings it up at once; trap on the first packet; none waits for the peer." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	DPDDelay       string          `json:"dpd_delay,omitempty" yaml:"dpd_delay,omitempty" validate:"omitempty,duration" ui:"label=Dead peer detection,order=120,help=Empty is 30s" doc:"Empty is 30s." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (IPsecTunnel) Kind() Kind { return KindIPsecTunnel }

// LDAPDirectory proves console logins against an LDAP directory or Active
// Directory; the groups it reports map to the model's groups by their
// claim value (the group's common name or its DN). Directories are tried
// in the order of their Order, after the local users.
type LDAPDirectory struct {
	_              KindDesc `kind:"name=ldap_directory,label=LDAP directory,group=iam,perm=iam.ldap_directory,ai=read,risk=high" doc:"LDAPDirectory proves console logins against an LDAP directory or Active Directory; the groups it reports map to the model's groups by their claim value (the group's common name or its DN). Directories are tried in the order of their Order, after the local users."`
	Meta           `yaml:",inline"`
	Enabled        bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled directory signs nobody in."`
	Order          int             `json:"order,omitempty" yaml:"order,omitempty" validate:"min=0,max=1000" ui:"label=Order,order=8,help=Lower is asked first" doc:"Lower is asked first." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	URL            string          `json:"url" yaml:"url" validate:"required,url,max=512" ui:"label=Server,order=10,help=ldaps://dc1.example.com or ldap://... with StartTLS" doc:"Ldaps://dc1.example.com or ldap://... with StartTLS." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	StartTLS       bool            `json:"start_tls,omitempty" yaml:"start_tls,omitempty" validate:"-" ui:"label=StartTLS,order=20,help=For an ldap:// URL" doc:"For an ldap:// URL." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	CA             string          `json:"ca,omitempty" yaml:"ca,omitempty" validate:"max=16384" ui:"label=CA certificates (PEM),widget=textarea,order=30,help=Empty uses the system's" doc:"Empty uses the system's." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	BindDN         string          `json:"bind_dn" yaml:"bind_dn" validate:"required,max=512" ui:"label=Service account DN,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The distinguished name of the service account that searches the directory."`
	Credential     Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Service account password,widget=ref-picker,ref=credential,role=authenticates_with,order=50" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the service account's password."`
	BindPassword   string          `json:"bind_password" yaml:"bind_password" validate:"max=256" ui:"label=Service account password (moved),widget=readonly,order=509,help=Kept in a credential now; see Service account password" secret:"true" doc:"Kept in a credential now; see Service account password." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	UserBase       string          `json:"user_base" yaml:"user_base" validate:"required,max=512" ui:"label=User base DN,order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Where in the directory users are looked up."`
	UserFilter     string          `json:"user_filter,omitempty" yaml:"user_filter,omitempty" validate:"max=512" ui:"label=User filter,order=70,help=With {user} for the name; empty is the Active Directory filter on sAMAccountName" doc:"With {user} for the name; empty is the Active Directory filter on sAMAccountName." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	GroupAttribute string          `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"omitempty,max=64" ui:"label=Group attribute,order=80,help=Empty is memberOf" doc:"Empty is memberOf." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	NestedGroups   bool            `json:"nested_groups,omitempty" yaml:"nested_groups,omitempty" validate:"-" ui:"label=Nested groups (Active Directory),order=90" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Resolves group membership through nested groups, as Active Directory needs."`
	GroupBase      string          `json:"group_base,omitempty" yaml:"group_base,omitempty" validate:"max=512" ui:"label=Group base DN,order=100,help=For nested groups; empty is the user base" doc:"For nested groups; empty is the user base." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (LDAPDirectory) Kind() Kind { return KindLDAPDirectory }

// RADIUSServer proves console logins against RADIUS servers (with PAP and
// a Message-Authenticator); the groups come from the answer's Filter-Id or
// Class attribute.
type RADIUSServer struct {
	_              KindDesc `kind:"name=radius_server,label=RADIUS server,group=iam,perm=iam.radius_server,ai=read+propose,risk=low" doc:"RADIUSServer proves console logins against RADIUS servers (with PAP and a Message-Authenticator); the groups come from the answer's Filter-Id or Class attribute."`
	Meta           `yaml:",inline"`
	Enabled        bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled server signs nobody in."`
	Order          int             `json:"order,omitempty" yaml:"order,omitempty" validate:"min=0,max=1000" ui:"label=Order,order=8,help=Lower is asked first" doc:"Lower is asked first." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Servers        []string        `json:"servers" yaml:"servers" validate:"required,min=1,max=4,dive,hostport" ui:"label=Servers,widget=list,list=server,ordered=yes,order=10,help=host:port tried in order" doc:"Host:port tried in order." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port"`
	Credential     Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Shared secret,widget=ref-picker,ref=credential,role=authenticates_with,order=20" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the shared secret of the server."`
	Secret         string          `json:"secret" yaml:"secret" validate:"max=128" ui:"label=Shared secret (moved),widget=readonly,order=209,help=Kept in a credential now; see Shared secret" secret:"true" doc:"Kept in a credential now; see Shared secret." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	NASIdentifier  string          `json:"nas_identifier,omitempty" yaml:"nas_identifier,omitempty" validate:"max=64" ui:"label=NAS identifier,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The NAS-Identifier sent with requests; empty sends the node's name."`
	GroupAttribute string          `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"omitempty,oneof=Filter-Id Class" ui:"label=Group attribute,widget=select,order=40,help=Empty is Filter-Id" doc:"Empty is Filter-Id." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (RADIUSServer) Kind() Kind { return KindRADIUSServer }

// TACACSServer proves console logins against TACACS+ servers (PAP); the
// groups come from an authorization request for the console's service.
type TACACSServer struct {
	_              KindDesc `kind:"name=tacacs_server,label=TACACS+ server,group=iam,perm=iam.tacacs_server,ai=read+propose,risk=low" doc:"TACACSServer proves console logins against TACACS+ servers (PAP); the groups come from an authorization request for the console's service."`
	Meta           `yaml:",inline"`
	Enabled        bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled server signs nobody in."`
	Order          int             `json:"order,omitempty" yaml:"order,omitempty" validate:"min=0,max=1000" ui:"label=Order,order=8,help=Lower is asked first" doc:"Lower is asked first." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Servers        []string        `json:"servers" yaml:"servers" validate:"required,min=1,max=4,dive,hostport" ui:"label=Servers,widget=list,list=server,ordered=yes,order=10,help=host:port tried in order; without TLS TACACS+ is not encrypted so keep it on a management network" doc:"Host:port tried in order; without TLS TACACS+ is not encrypted so keep it on a management network." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port"`
	Credential     Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Shared secret,widget=ref-picker,ref=credential,role=authenticates_with,order=20" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the shared secret of the server."`
	Secret         string          `json:"secret,omitempty" yaml:"secret,omitempty" validate:"max=128" ui:"label=Shared secret (moved),widget=readonly,order=209,help=Kept in a credential now; see Shared secret" secret:"true" doc:"Kept in a credential now; see Shared secret." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	Service        string          `json:"service,omitempty" yaml:"service,omitempty" validate:"max=64" ui:"label=Authorization service,order=30,help=Empty is testudo" doc:"Empty is testudo." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	GroupAttribute string          `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"max=64" ui:"label=Group attribute,order=40,help=The attribute value pair that names a group; empty is group" doc:"The attribute value pair that names a group; empty is group." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// TLS: TACACS+ over TLS 1.3 (RFC 9887), usually on port 300.
	TLS         bool             `json:"tls,omitempty" yaml:"tls,omitempty" validate:"-" ui:"label=Over TLS,group=TLS,order=50,help=TACACS+ over TLS 1.3 (RFC 9887); servers usually listen on port 300" doc:"TLS: TACACS+ over TLS 1.3 (RFC 9887), usually on port 300." sensitive:"none" perm:"field=tls" audit:"diff" ai:"read"`
	ServerCA    string           `json:"server_ca,omitempty" yaml:"server_ca,omitempty" validate:"max=65536" ui:"label=Server authority (PEM),widget=textarea,group=TLS,order=60,help=The certificates the servers' certificates are checked against; empty is the system's" doc:"The certificates the servers' certificates are checked against; empty is the system's." sensitive:"none" perm:"field=tls" audit:"diff" ai:"read"`
	Certificate Ref[Certificate] `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"-" ui:"label=Client certificate,widget=ref-picker,ref=certificate,role=signs_with,group=TLS,order=70,help=Offered to servers that ask for one" doc:"Offered to servers that ask for one." ref:"role=signs_with" sensitive:"none" perm:"field=tls" audit:"diff" ai:"read"`
}

func (TACACSServer) Kind() Kind { return KindTACACSServer }

// IntelSource is a source of network intelligence: a country or AS
// database, a provider's list of its service ranges, or a threat list. Its
// importer turns the download into the one record format every consumer
// reads; the records are kept on the node and fetched again at the
// source's pace, never per lookup.
type IntelSource struct {
	_          KindDesc `kind:"name=intel_source,label=Intelligence source,group=firewall,perm=firewall.intel_source,actions=export,ai=read+propose,risk=low" doc:"IntelSource is a source of network intelligence: a country or AS database, a provider's list of its service ranges, or a threat list. Its importer turns the download into the one record format every consumer reads; the records are kept on the node and fetched again at the source's pace, never per…"`
	Meta       `yaml:",inline"`
	Enabled    bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled source is not fetched and matches nothing."`
	Importer   string          `json:"importer" yaml:"importer" validate:"required,oneof=lines csv json stix21 addresses domains urls urlhaus-csv urlhaus-csv-hosts feodo-json peeringdb-net spamhaus-drop dbip-country-csv dbip-asn-csv iptoasn mmdb aws gcp azure m365 github fastly" ui:"label=Format,widget=select,order=10,help=lines csv json and stix21 read any feed as the fields under Format say; the others are one provider's format" doc:"Lines csv json and stix21 read any feed as the fields under Format say; the others are one provider's format." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Transport  string          `json:"transport,omitempty" yaml:"transport,omitempty" validate:"omitempty,oneof=https upload local" ui:"label=From,widget=select,order=15,help=https (empty): fetched from the URL; upload: a file sent to the source; local: the entries below" doc:"Https (empty): fetched from the URL; upload: a file sent to the source; local: the entries below." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	URL        string          `json:"url,omitempty" yaml:"url,omitempty" validate:"omitempty,url,max=1024" ui:"label=URL,order=20,help={token} stands for the token and {yyyy} and {mm} for the month; needed when it is fetched" doc:"{token} stands for the token and {yyyy} and {mm} for the month; needed when it is fetched." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	Entries    []string        `json:"entries,omitempty" yaml:"entries,omitempty" validate:"max=4096,dive,min=1,max=2048" ui:"label=Entries,widget=list,list=indicator,order=25,help=For local: one address or network or domain or URL each" doc:"For local: one address or network or domain or URL each." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Token      string          `json:"token,omitempty" yaml:"token,omitempty" validate:"max=512" ui:"label=Token (moved),widget=readonly,order=31,help=Kept in a credential now; see Credential" secret:"true" doc:"Kept in a credential now; see Credential." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	Credential Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Credential,widget=ref-picker,ref=credential,role=authenticates_with,order=30,help=The key or token the source asks for; it goes into {token} in the URL or as the credential's type says" doc:"The key or token the source asks for; it goes into {token} in the URL or as the credential's type says." ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Refresh    string          `json:"refresh,omitempty" yaml:"refresh,omitempty" validate:"omitempty,duration" ui:"label=Refresh,order=40,help=Empty is the format's own pace; sources are never asked more often than the format allows" doc:"Empty is the format's own pace; sources are never asked more often than the format allows." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Category   string          `json:"category,omitempty" yaml:"category,omitempty" validate:"omitempty,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other" ui:"label=Threat category,widget=select,order=50,help=For a threat list: what its entries are" doc:"For a threat list: what its entries are." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Service    string          `json:"service,omitempty" yaml:"service,omitempty" validate:"max=128" ui:"label=Service,order=60,help=For a list of a service's ranges: its name such as cloudflare" doc:"For a list of a service's ranges: its name such as cloudflare." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Confidence int             `json:"confidence,omitempty" yaml:"confidence,omitempty" validate:"min=0,max=100" ui:"label=Confidence,order=70,help=1 to 100: how sure the list is of its entries" doc:"1 to 100: how sure the list is of its entries." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	Priority   int             `json:"priority,omitempty" yaml:"priority,omitempty" validate:"min=0,max=1000" ui:"label=Priority,order=80,help=Where sources disagree on a country or an AS the lower wins" doc:"Where sources disagree on a country or an AS the lower wins." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	License    string          `json:"license,omitempty" yaml:"license,omitempty" validate:"max=256" ui:"label=License,order=90,help=The terms the data comes under" doc:"The terms the data comes under." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`

	// How a generic format (lines, csv, json, stix21) reads the feed.
	ValueType      string `json:"value_type,omitempty" yaml:"value_type,omitempty" validate:"omitempty,oneof=net domain url" ui:"label=Entries are,widget=select,group=Format,order=110,help=net domain or url; empty: each told by its form" doc:"How a generic format (lines, csv, json, stix21) reads the feed." sensitive:"none" perm:"field=format" audit:"diff" ai:"read"`
	ValueColumn    int    `json:"value_column,omitempty" yaml:"value_column,omitempty" validate:"min=0,max=64" ui:"label=Value column,group=Format,order=120,help=csv: the column of the value counting from 1; empty is the first" doc:"Csv: the column of the value counting from 1; empty is the first." sensitive:"none" perm:"field=format" audit:"diff" ai:"read" unit:"count"`
	CategoryColumn int    `json:"category_column,omitempty" yaml:"category_column,omitempty" validate:"min=0,max=64" ui:"label=Category column,group=Format,order=130" sensitive:"none" perm:"field=format" audit:"diff" ai:"read" unit:"count" doc:"The column of a CSV source holding each entry's category; 0 means none."`
	TagsColumn     int    `json:"tags_column,omitempty" yaml:"tags_column,omitempty" validate:"min=0,max=64" ui:"label=Tags column,group=Format,order=140" sensitive:"none" perm:"field=format" audit:"diff" ai:"read" unit:"count" doc:"The column of a CSV source holding each entry's tags; 0 means none."`
	Delimiter      string `json:"delimiter,omitempty" yaml:"delimiter,omitempty" validate:"omitempty,oneof=comma semicolon tab pipe" ui:"label=Separator,widget=select,group=Format,order=150,help=csv: empty is a comma" doc:"Csv: empty is a comma." sensitive:"none" perm:"field=format" audit:"diff" ai:"read"`
	SkipHeader     bool   `json:"skip_header,omitempty" yaml:"skip_header,omitempty" validate:"-" ui:"label=First row is a header,group=Format,order=160" sensitive:"none" perm:"field=format" audit:"diff" ai:"read" doc:"The first row of a CSV source names the columns and is not an entry."`
	JSONPath       string `json:"json_path,omitempty" yaml:"json_path,omitempty" validate:"max=256" ui:"label=JSON path,group=Format,order=170,help=json: dotted names to the values such as data.ip; empty: the document is a list of values" doc:"Json: dotted names to the values such as data.ip; empty: the document is a list of values." sensitive:"none" perm:"field=format" audit:"diff" ai:"read"`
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
	_                KindDesc `kind:"name=ips_policy,label=Intrusion prevention,group=firewall,perm=firewall.ips_policy,ai=read,risk=high" doc:"IPSPolicy runs Suricata on the node's forwarded traffic: inline, where what its rules drop is dropped, or on a copy, where it only reports. Only traffic the packet filter lets through is inspected."`
	Meta             `yaml:",inline"`
	Enabled          bool                 `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled policy inspects nothing."`
	Mode             string               `json:"mode" yaml:"mode" validate:"required,oneof=ips ids" ui:"label=Mode,widget=select,order=10,help=ips: inline and what the rules drop is dropped; ids: a copy is inspected and nothing is dropped" doc:"Ips: inline and what the rules drop is dropped; ids: a copy is inspected and nothing is dropped." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Zones            []Ref[Zone]          `json:"zones" yaml:"zones" validate:"required,min=1,max=32" ui:"label=Zones,widget=ref-picker,ref=zone,role=protects,order=20,help=Forwarded traffic from or to these zones is inspected" doc:"Forwarded traffic from or to these zones is inspected." ref:"role=protects" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	FailClosed       bool                 `json:"fail_closed,omitempty" yaml:"fail_closed,omitempty" validate:"-" ui:"label=Fail closed,order=30,help=Without it traffic passes uninspected while Suricata is down or cannot keep up" doc:"Without it traffic passes uninspected while Suricata is down or cannot keep up." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Threads          int                  `json:"threads,omitempty" yaml:"threads,omitempty" validate:"min=0,max=16" ui:"label=Workers,order=40,help=Queues and workers for ips; empty is 1" doc:"Queues and workers for ips; empty is 1." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	Queue            int                  `json:"queue,omitempty" yaml:"queue,omitempty" validate:"min=0,max=65000" ui:"label=First queue,order=50,help=The first NFQUEUE number; empty is 0" doc:"The first NFQUEUE number; empty is 0." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	RuleSources      []Ref[IPSRuleSource] `json:"rule_sources,omitempty" yaml:"rule_sources,omitempty" validate:"max=16" ui:"label=Rule sources,widget=ref-picker,ref=ips_rule_source,role=uses,order=60" ref:"role=uses" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The rule sources whose rules the policy inspects with; empty uses every enabled source."`
	Drop             []string             `json:"drop,omitempty" yaml:"drop,omitempty" validate:"max=256,dive,min=3,max=256" ui:"label=Drop,widget=list,list=text,order=70,help=Rules that drop in ips mode: all or sid:<n> or classtype:<name> or msg:<prefix>; the others alert" doc:"Rules that drop in ips mode: all or sid:<n> or classtype:<name> or msg:<prefix>; the others alert." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Disable          []string             `json:"disable,omitempty" yaml:"disable,omitempty" validate:"max=1024,dive,min=3,max=256" ui:"label=Disable,widget=list,list=text,order=80,help=Rules that do not run: sid:<n> or classtype:<name> or msg:<prefix>" doc:"Rules that do not run: sid:<n> or classtype:<name> or msg:<prefix>." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Enable           []string             `json:"enable,omitempty" yaml:"enable,omitempty" validate:"max=1024,dive,min=3,max=256" ui:"label=Enable,widget=list,list=text,order=90,help=Rules the source ships turned off that run here" doc:"Rules the source ships turned off that run here." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	ThreatCategories []string             `json:"threat_categories,omitempty" yaml:"threat_categories,omitempty" validate:"max=16,dive,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other" ui:"label=Threat domains,widget=multi-select,order=100,help=Domains the intelligence sources list in these categories are looked for in DNS questions and TLS server names and HTTP hosts" doc:"Domains the intelligence sources list in these categories are looked for in DNS questions and TLS server names and HTTP hosts." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	HomeNets         []string             `json:"home_nets,omitempty" yaml:"home_nets,omitempty" validate:"max=64,dive,cidr" ui:"label=Home networks,widget=list,list=address,order=110,help=Empty is the private ranges" doc:"Empty is the private ranges." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
}

func (IPSPolicy) Kind() Kind { return KindIPSPolicy }

// IPSRuleSource is a published rule set for Suricata, kept on the node and
// fetched again at its pace (Emerging Threats Open, for example).
type IPSRuleSource struct {
	_          KindDesc `kind:"name=ips_rule_source,label=IPS rule source,group=firewall,perm=firewall.ips_rule_source,ai=read+propose,risk=low" doc:"IPSRuleSource is a published rule set for Suricata, kept on the node and fetched again at its pace (Emerging Threats Open, for example)."`
	Meta       `yaml:",inline"`
	Enabled    bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled source is not fetched and its rules are not loaded."`
	URL        string          `json:"url" yaml:"url" validate:"required,url,max=1024" ui:"label=URL,order=10,help=A .rules file or an archive of them; {token} stands for the token" doc:"A .rules file or an archive of them; {token} stands for the token." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	Token      string          `json:"token,omitempty" yaml:"token,omitempty" validate:"max=512" ui:"label=Token (moved),widget=readonly,order=21,help=Kept in a credential now; see Credential" secret:"true" doc:"Kept in a credential now; see Credential." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	Credential Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Credential,widget=ref-picker,ref=credential,role=authenticates_with,order=20,help=An oinkcode or access token if the source needs one" doc:"An oinkcode or access token if the source needs one." ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Refresh    string          `json:"refresh,omitempty" yaml:"refresh,omitempty" validate:"omitempty,duration" ui:"label=Refresh,order=30,help=Empty is daily; never more often than hourly" doc:"Empty is daily; never more often than hourly." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	License    string          `json:"license,omitempty" yaml:"license,omitempty" validate:"max=256" ui:"label=License,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The licence the rules come under, as the provider names it."`
}

func (IPSRuleSource) Kind() Kind { return KindIPSRuleSource }

// AppRule accepts or drops connections by what the IPS recognises on them:
// the application and the server name the client asks for (TLS and QUIC
// server names, HTTP hosts). It runs on the nodes whose IPS inspects the
// traffic inline. An accept wins over a drop, and the connection it
// accepts skips the IPS's other rules.
type AppRule struct {
	_               KindDesc `kind:"name=app_rule,label=Application rule,group=firewall,perm=firewall.app_rule,ai=read+propose,risk=low" doc:"AppRule accepts or drops connections by what the IPS recognises on them: the application and the server name the client asks for (TLS and QUIC server names, HTTP hosts). It runs on the nodes whose IPS inspects the traffic inline."`
	Meta            `yaml:",inline"`
	Enabled         bool     `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled rule is kept but not applied."`
	Action          string   `json:"action" yaml:"action" validate:"required,oneof=accept drop" ui:"label=Action,widget=select,order=10,help=accept wins over drop and the connection skips the other IPS rules" doc:"Accept wins over drop and the connection skips the other IPS rules." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Applications    []string `json:"applications,omitempty" yaml:"applications,omitempty" validate:"max=32,dive,oneof=http http2 tls quic ssh dns ftp tftp smtp imap smb dcerpc nfs ntp ike krb5 dhcp snmp sip rfb rdp telnet mqtt bittorrent-dht" ui:"label=Applications,widget=multi-select,order=20,help=Empty is any application the server names are seen in" doc:"Empty is any application the server names are seen in." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	ServerNames     []string `json:"server_names,omitempty" yaml:"server_names,omitempty" validate:"max=256,dive,fqdn_or_wildcard" ui:"label=Server names,widget=list,list=domain,order=30,help=example.com matches it and its subdomains; *.example.com only the subdomains; looked for in TLS and QUIC server names and HTTP hosts" doc:"Example.com matches it and its subdomains; *.example.com only the subdomains; looked for in TLS and QUIC server names and HTTP hosts." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Source          []ObjRef `json:"source,omitempty" yaml:"source,omitempty" validate:"max=64" ui:"label=Source,widget=ref-picker,ref=alias|host|host_group,role=matches_from,group=Match,order=40,help=Aliases of addresses: hosts and networks and URL tables and intel and users; empty is any" doc:"Aliases of addresses: hosts and networks and URL tables and intel and users; empty is any." ref:"role=matches_from" sensitive:"none" perm:"field=match" audit:"diff" ai:"read"`
	SourceNets      []string `json:"source_nets,omitempty" yaml:"source_nets,omitempty" validate:"max=64,dive,cidr_or_ip" ui:"label=Source networks,widget=list,list=address,group=Match,order=41" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" format:"ip-or-cidr" doc:"Source addresses and networks the rule is limited to; empty matches any."`
	Destination     []ObjRef `json:"destination,omitempty" yaml:"destination,omitempty" validate:"max=64" ui:"label=Destination,widget=ref-picker,ref=alias|host|host_group,role=matches_to,group=Match,order=50,help=Aliases of addresses: hosts and networks and URL tables and intel and users; empty is any" doc:"Aliases of addresses: hosts and networks and URL tables and intel and users; empty is any." ref:"role=matches_to" sensitive:"none" perm:"field=match" audit:"diff" ai:"read"`
	DestinationNets []string `json:"destination_nets,omitempty" yaml:"destination_nets,omitempty" validate:"max=64,dive,cidr_or_ip" ui:"label=Destination networks,widget=list,list=address,group=Match,order=51" sensitive:"none" perm:"field=match" audit:"diff" ai:"read" format:"ip-or-cidr" doc:"Destination addresses and networks the rule is limited to; empty matches any."`
}

func (AppRule) Kind() Kind { return KindAppRule }

// XDPFilter drops packets from the networks of its aliases in the driver,
// before the packet filter and connection tracking see them: the first
// line against floods from hostile networks. It lets everything through
// again when Testudo stops.
type XDPFilter struct {
	_          KindDesc `kind:"name=xdp_filter,label=Early drop,group=firewall,perm=firewall.xdp_filter,ai=read,risk=high" doc:"XDPFilter drops packets from the networks of its aliases in the driver, before the packet filter and connection tracking see them: the first line against floods from hostile networks. It lets everything through again when Testudo stops."`
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled filter drops nothing."`
	Interfaces []Ref[Interface] `json:"interfaces" yaml:"interfaces" validate:"required,min=1,max=16" ui:"widget=ref-picker,ref=interface,role=runs_on,label=Interfaces,order=10,help=Usually the uplinks" doc:"Usually the uplinks." ref:"role=runs_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Mode       string           `json:"mode,omitempty" yaml:"mode,omitempty" validate:"omitempty,oneof=native generic" ui:"label=Mode,widget=select,order=20,help=native: in the driver; generic: after it on any device; empty tries native first" doc:"Native: in the driver; generic: after it on any device; empty tries native first." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Aliases    []ObjRef         `json:"aliases" yaml:"aliases" validate:"max=32" ui:"label=Drop from,widget=ref-picker,ref=alias|host|host_group,role=drops,order=30,help=Aliases of addresses and networks: lists and intel selections and URL tables" doc:"Aliases of addresses and networks: lists and intel selections and URL tables." ref:"role=drops" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	TCPPorts   []string         `json:"tcp_ports,omitempty" yaml:"tcp_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=TCP ports,widget=list,list=port-range,order=40,help=Packets to these destination ports are dropped; only ports nothing behind the interfaces uses" doc:"Packets to these destination ports are dropped; only ports nothing behind the interfaces uses." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"port-range"`
	UDPPorts   []string         `json:"udp_ports,omitempty" yaml:"udp_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=UDP ports,widget=list,list=port-range,order=50,help=Packets to these destination ports are dropped" doc:"Packets to these destination ports are dropped." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"port-range"`
	// UDPSourcePorts are the services reflection floods come from.
	UDPSourcePorts []string `json:"udp_source_ports,omitempty" yaml:"udp_source_ports,omitempty" validate:"max=64,dive,portrange" ui:"label=UDP source ports,widget=list,list=port-range,order=60,help=Packets from these ports are dropped: reflection floods such as 11211 (memcached) or 19 (chargen); never 53 or 123 if the node or its clients ask DNS or NTP servers outside" doc:"UDPSourcePorts are the services reflection floods come from." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"port-range"`
	SYNRate        int      `json:"syn_rate,omitempty" yaml:"syn_rate,omitempty" validate:"min=0,max=1000000" ui:"label=Connection attempts per second,order=70,help=TCP connection attempts one source (an IPv4 address or an IPv6 /64) may make a second; more are dropped until the next second; empty is no limit" doc:"TCP connection attempts one source (an IPv4 address or an IPv6 /64) may make a second; more are dropped until the next second; empty is no limit." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
}

func (XDPFilter) Kind() Kind { return KindXDPFilter }

// FenceDevice powers one node off: its server's management controller
// (Redfish) or a fence agent (IPMI, a switched power strip, a hypervisor).
// An HA pair with STONITH uses the partner's device when it takes over.
type FenceDevice struct {
	_          KindDesc `kind:"name=fence_device,label=Fence device,group=cluster,perm=cluster.fence_device,actions=fence,ai=read+propose,risk=low" doc:"FenceDevice powers one node off: its server's management controller (Redfish) or a fence agent (IPMI, a switched power strip, a hypervisor). An HA pair with STONITH uses the partner's device when it takes over."`
	Meta       `yaml:",inline"`
	Enabled    bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled fence device is never used to switch a node off."`
	Node       Ref[ClusterNode] `json:"node" yaml:"node" validate:"required" ui:"label=Node,widget=ref-picker,ref=cluster_node,role=fences,order=10,help=The node this device powers off" doc:"The node this device powers off." ref:"role=fences" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Type       string           `json:"type" yaml:"type" validate:"required,oneof=redfish agent" ui:"label=Type,widget=select,order=20,help=redfish: the server's controller (iDRAC or iLO or XCC and most others); agent: a fence agent of the fence-agents package" doc:"Redfish: the server's controller (iDRAC or iLO or XCC and most others); agent: a fence agent of the fence-agents package." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Address    string           `json:"address,omitempty" yaml:"address,omitempty" validate:"required_if=Type redfish,max=512" ui:"label=Address,order=30,help=The controller's address such as https://bmc1.example; for an agent its ip option" doc:"The controller's address such as https://bmc1.example; for an agent its ip option." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Username   string           `json:"username,omitempty" yaml:"username,omitempty" validate:"max=128" ui:"label=User,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The account the fence device is logged in to."`
	Credential Ref[Credential]  `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Password,widget=ref-picker,ref=credential,role=authenticates_with,order=50" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the fence device's password."`
	Password   string           `json:"password,omitempty" yaml:"password,omitempty" validate:"max=256" ui:"label=Password (moved),widget=readonly,order=509,help=Kept in a credential now; see Password" secret:"true" doc:"Kept in a credential now; see Password." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	System     string           `json:"system,omitempty" yaml:"system,omitempty" validate:"max=256" ui:"label=Redfish system,order=60,help=Its path such as /redfish/v1/Systems/1; empty takes the controller's first" doc:"Its path such as /redfish/v1/Systems/1; empty takes the controller's first." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	CA         string           `json:"ca,omitempty" yaml:"ca,omitempty" validate:"max=65536" ui:"label=Controller authority (PEM),widget=textarea,order=70,help=What the controller's certificate is checked against; empty is the system's" doc:"What the controller's certificate is checked against; empty is the system's." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Insecure   bool             `json:"insecure,omitempty" yaml:"insecure,omitempty" validate:"-" ui:"label=Do not check the certificate,order=75,help=Only for a controller with a self-signed certificate on an isolated network" doc:"Only for a controller with a self-signed certificate on an isolated network." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Agent      string           `json:"agent,omitempty" yaml:"agent,omitempty" validate:"required_if=Type agent,max=64" ui:"label=Fence agent,order=80,help=Such as fence_ipmilan or fence_apc_snmp" doc:"Such as fence_ipmilan or fence_apc_snmp." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Options    []string         `json:"options,omitempty" yaml:"options,omitempty" validate:"max=32,dive,max=256" ui:"label=Agent options,widget=list,list=kv,order=90,help=The fence agent's options such as lanplus 1 or plug 4; stored as key=value" doc:"The fence agent's options such as lanplus 1 or plug 4; stored as key=value." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Action     string           `json:"action,omitempty" yaml:"action,omitempty" validate:"omitempty,oneof=off reboot" ui:"label=Action,widget=select,order=100,help=off (the default) is confirmed before the takeover is called done; reboot is not" doc:"Off (the default) is confirmed before the takeover is called done; reboot is not." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (FenceDevice) Kind() Kind { return KindFenceDevice }

// CaptivePortal holds the devices on the networks of its zones until their
// user signs in on its page: with a voucher, an account of a directory,
// by accepting the terms, or by registering an email address. Until then
// they reach DHCP, DNS, the portal and the walled garden; their web
// requests are sent to the portal. A signed-in device is a user on the
// network for its session (identity aliases name it).
type CaptivePortal struct {
	_               KindDesc `kind:"name=captive_portal,label=Captive portal,group=access,perm=access.captive_portal,ai=read+propose,risk=medium" doc:"CaptivePortal holds the devices on the networks of its zones until their user signs in on its page: with a voucher, an account of a directory, by accepting the terms, or by registering an email address. Until then they reach DHCP, DNS, the portal and the walled garden; their web requests are sent…"`
	Meta            `yaml:",inline"`
	Enabled         bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled portal lets nobody in through it and is not served."`
	Zones           []Ref[Zone]      `json:"zones" yaml:"zones" validate:"required,min=1,max=16" ui:"label=Zones,widget=ref-picker,ref=zone,role=protects,order=10,help=The guest networks held at the portal" doc:"The guest networks held at the portal." ref:"role=protects" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Methods         []string         `json:"methods" yaml:"methods" validate:"required,min=1,max=4,dive,oneof=vouchers directory sso terms register" ui:"label=Sign-in,widget=multi-select,order=20,help=vouchers: codes staff hand out; directory: accounts of the console with their second factor; sso: the console's single sign-on's users and directories; terms: accepting the terms; register: a code sent to an email address" doc:"Vouchers: codes staff hand out; directory: accounts of the console's users and directories; terms: accepting the terms; register: a code sent to an email address." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Port            int              `json:"port,omitempty" yaml:"port,omitempty" validate:"omitempty,min=1,max=65535" ui:"label=Port,order=30,help=Where plain HTTP is caught and sent on to HTTPS; empty is 8008" doc:"Where plain HTTP is caught and sent on to the portal on HTTPS; empty is 8008." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" format:"port"`
	TLSPort         int              `json:"tls_port,omitempty" yaml:"tls_port,omitempty" validate:"omitempty,min=1,max=65535" ui:"label=HTTPS port,order=31,help=Where the node serves the portal page; empty is the port above plus one" doc:"Where the node serves the portal page on HTTPS; empty is the plain-HTTP port plus one (8009)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Hostname        string           `json:"hostname,omitempty" yaml:"hostname,omitempty" validate:"omitempty,hostname_rfc1123" ui:"label=Host name,order=32,help=The portal's name such as portal.example.com: in its certificate and the address single sign-on returns to. A DNS record must point it at the node; empty uses the node's address in the zone" doc:"The portal's name such as portal.example.com: in its certificate and the address single sign-on returns to (needed for sso). A DNS record must point it at the node; empty uses the node's address in the guest zone." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Certificate     Ref[Certificate] `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"-" ui:"label=Certificate,widget=ref-picker,ref=certificate,role=authenticates_with,order=33,help=For the host name above; devices are then sent to that name. Empty: the local authority issues one for the node's addresses (devices warn until they trust the authority)" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The portal's certificate for HTTPS; empty lets the local authority issue one for the host name and the node's addresses in the portal's zones (devices warn until they trust the authority)."`
	Title           string           `json:"title,omitempty" yaml:"title,omitempty" validate:"max=128" ui:"label=Title,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The heading of the portal's page; empty shows the portal's name."`
	Terms           string           `json:"terms,omitempty" yaml:"terms,omitempty" validate:"max=16384" ui:"label=Terms of use,widget=textarea,order=50,help=Shown on the page; every guest accepts them when set" doc:"Shown on the page; every guest accepts them when set." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Remediation     string           `json:"remediation,omitempty" yaml:"remediation,omitempty" validate:"max=4096" ui:"label=What to do in quarantine,widget=textarea,order=55,help=Shown to a device in network access quarantine with the reason. Such a device cannot sign in here" doc:"Shown to a device in network access quarantine with the reason. Such a device cannot sign in here." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Duration        string           `json:"duration,omitempty" yaml:"duration,omitempty" validate:"omitempty,duration" ui:"label=Session length,order=60,help=How long a sign-in lasts; empty is 8h; a voucher has its own" doc:"How long a sign-in lasts; empty is 8h; a voucher has its own." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Garden          []ObjRef         `json:"garden,omitempty" yaml:"garden,omitempty" validate:"max=16" ui:"label=Walled garden,widget=ref-picker,ref=alias|host|host_group,role=lets_through,order=70,help=Destinations guests reach before signing in" doc:"Destinations guests reach before signing in." ref:"role=lets_through" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	DirectoryGroups []Ref[Group]     `json:"directory_groups,omitempty" yaml:"directory_groups,omitempty" validate:"max=16" ui:"label=Directory groups,widget=ref-picker,ref=group,role=admits,group=Directory,order=80,help=Only members of these groups sign in with an account; empty is every account" doc:"Only members of these groups sign in with an account; empty is every account." ref:"role=admits" sensitive:"none" perm:"field=directory" audit:"diff" ai:"read"`
	RegisterDomains []string         `json:"register_domains,omitempty" yaml:"register_domains,omitempty" validate:"max=32,dive,fqdn_or_wildcard" ui:"label=Email domains,widget=list,list=domain,group=Registration,order=90,help=Only addresses of these domains register; empty is any" doc:"Only addresses of these domains register; empty is any." sensitive:"none" perm:"field=registration" audit:"diff" ai:"read"`
	SMTPServer      string           `json:"smtp_server,omitempty" yaml:"smtp_server,omitempty" validate:"omitempty,hostport" ui:"label=Mail server,group=Registration,order=100,help=host:port that sends the codes (STARTTLS when offered)" doc:"Host:port that sends the codes (STARTTLS when offered)." sensitive:"none" perm:"field=registration" audit:"diff" ai:"read" format:"host-port"`
	SMTPUser        string           `json:"smtp_user,omitempty" yaml:"smtp_user,omitempty" validate:"max=256" ui:"label=Mail user,group=Registration,order=110" sensitive:"none" perm:"field=registration" audit:"diff" ai:"read" doc:"The account name for the mail server; empty sends without logging in."`
	SMTPCredential  Ref[Credential]  `json:"smtp_credential,omitzero" yaml:"smtp_credential,omitempty" validate:"-" ui:"label=Mail password,widget=ref-picker,ref=credential,role=authenticates_with,group=Registration,order=120" ref:"role=authenticates_with" sensitive:"none" perm:"field=registration" audit:"diff" ai:"read" doc:"The credential with the mail account's password, for sending registration codes."`
	SMTPPassword    string           `json:"smtp_password,omitempty" yaml:"smtp_password,omitempty" validate:"max=256" ui:"label=Mail password (moved),widget=readonly,group=Registration,order=1209,help=Kept in a credential now; see Mail password" secret:"true" doc:"Kept in a credential now; see Mail password." sensitive:"secret" perm:"field=registration" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=smtp_credential"`
	SMTPFrom        string           `json:"smtp_from,omitempty" yaml:"smtp_from,omitempty" validate:"omitempty,email" ui:"label=Sender,group=Registration,order=130" sensitive:"none" perm:"field=registration" audit:"diff" ai:"read" format:"email" doc:"The sender address of registration mails."`
	// Onboard is the Enterprise network the portal sets devices up for
	// after an account signs in (ADR 0037 W14).
	Onboard Ref[WiFiNetwork] `json:"onboard,omitzero" yaml:"onboard,omitempty" validate:"-" ui:"label=Set up devices for,widget=ref-picker,ref=wifi_network,role=onboards,group=Onboarding,order=140,help=An Enterprise Wi-Fi network: after signing in with an account a person gets a certificate for the device they use" ref:"role=onboards" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The Enterprise Wi-Fi network the portal sets devices up for: after signing in with an account (not a voucher) a person gets a device certificate for it and the settings."`
}

func (CaptivePortal) Kind() Kind { return KindCaptivePortal }

// Rules: single sign-on returns to a fixed address, which the identity
// provider must know: the portal needs its host name for it. The two
// ports differ.
// PortalHTTPPort is where a portal catches plain web requests;
// PortalHTTPSPort serves its page (docs/decisions/0038-portal-sign-in.md).
const PortalHTTPPort = 8008

// HTTPPort is the portal's plain-HTTP port.
func (p *CaptivePortal) HTTPPort() int {
	if p.Port != 0 {
		return p.Port
	}
	return PortalHTTPPort
}

// HTTPSPort is the portal's HTTPS port: the plain one plus one unless set.
func (p *CaptivePortal) HTTPSPort() int {
	if p.TLSPort != 0 {
		return p.TLSPort
	}
	return p.HTTPPort() + 1
}

// APIURL is the portal's captive-portal API (RFC 8908) by its name, which
// DHCP announces (RFC 8910); "" unless it has a certificate of its own for
// a host name: devices check the API's certificate.
func (p *CaptivePortal) APIURL() string {
	if p.Hostname == "" || p.Certificate.IsZero() {
		return ""
	}
	host := p.Hostname
	if port := p.HTTPSPort(); port != 443 {
		host += ":" + strconv.Itoa(port)
	}
	return "https://" + host + "/portal/api"
}

func (p *CaptivePortal) Rules() []FieldError {
	var out []FieldError
	for _, m := range p.Methods {
		if m == "sso" && p.Hostname == "" {
			out = append(out, FieldError{Field: "hostname", Rule: "required", Message: "single sign-on returns to the portal by its host name: set one, and register https://<host name>:<HTTPS port>/portal/sso/callback at the identity provider"})
		}
	}
	if !p.Certificate.IsZero() && p.Hostname == "" {
		out = append(out, FieldError{Field: "hostname", Rule: "required", Message: "a certificate of its own is for a name: set the host name it is for, which devices are then sent to"})
	}
	if !p.Onboard.IsZero() && !slices.Contains(p.Methods, "directory") && !slices.Contains(p.Methods, "sso") {
		out = append(out, FieldError{Field: "onboard", Rule: "portal_onboard", Message: "devices are set up for the account that signs in: offer account sign-in (directory) or single sign-on"})
	}
	if p.HTTPPort() == p.HTTPSPort() {
		out = append(out, FieldError{Field: "tls_port", Rule: "portal_ports", Message: "the HTTPS port must differ from the plain-HTTP port"})
	}
	return out
}

// VoucherBatch is a set of voucher codes for a captive portal, made from a
// key the cluster keeps: the console shows them for printing. A code is
// good for its duration from its first use, on up to Devices devices at a
// time.
type VoucherBatch struct {
	_          KindDesc `kind:"name=voucher_batch,label=Guest vouchers,group=access,perm=access.voucher_batch,actions=export,ai=read+propose,risk=low" doc:"VoucherBatch is a set of voucher codes for a captive portal, made from a key the cluster keeps: the console shows them for printing. A code is good for its duration from its first use, on up to Devices devices at a time."`
	Meta       `yaml:",inline"`
	Enabled    bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled batch's codes let nobody in."`
	Portal     Ref[CaptivePortal] `json:"portal" yaml:"portal" validate:"required" ui:"label=Portal,widget=ref-picker,ref=captive_portal,role=belongs_to,order=10" ref:"role=belongs_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The captive portal the codes are for."`
	Count      int                `json:"count" yaml:"count" validate:"required,min=1,max=1000" ui:"label=Codes,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"How many codes the batch makes."`
	Duration   string             `json:"duration" yaml:"duration" validate:"required,duration" ui:"label=Duration,order=30,help=How long a code lasts from its first use such as 24h" doc:"How long a code lasts from its first use such as 24h." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Devices    int                `json:"devices,omitempty" yaml:"devices,omitempty" validate:"omitempty,min=1,max=16" ui:"label=Devices per code,order=40,help=Empty is 1" doc:"Empty is 1." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	ValidUntil string             `json:"valid_until,omitempty" yaml:"valid_until,omitempty" validate:"omitempty,datetime=2006-01-02" ui:"label=Usable until,order=50,help=The last day a code can be first used such as 2027-06-30; empty is no end" doc:"The last day a code can be first used such as 2027-06-30; empty is no end." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (VoucherBatch) Kind() Kind { return KindVoucherBatch }

// RolloutPolicy says how a change spreads over the cluster: which member
// tries it first (the canary) and how many members may fail to apply it
// before it is taken back everywhere.
type RolloutPolicy struct {
	_          KindDesc `kind:"name=rollout_policy,label=Rollout policy,group=cluster,perm=cluster.rollout_policy,ai=read+propose,risk=low" doc:"RolloutPolicy says how a change spreads over the cluster: which member tries it first (the canary) and how many members may fail to apply it before it is taken back everywhere."`
	Meta       `yaml:",inline"`
	CanaryNode Ref[ClusterNode] `json:"canary_node,omitzero" yaml:"canary_node,omitempty" validate:"-" ui:"label=Canary node,widget=ref-picker,ref=cluster_node,role=tries_first,order=10,help=The member that applies a change first; empty is the leader" doc:"The member that applies a change first; empty is the leader." ref:"role=tries_first" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	CanarySite Ref[Site]        `json:"canary_site,omitzero" yaml:"canary_site,omitempty" validate:"-" ui:"label=Canary site,widget=ref-picker,ref=site,role=tries_first,order=20,help=Or a member of this site; the first that answers" doc:"Or a member of this site; the first that answers." ref:"role=tries_first" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	MaxFailed  int              `json:"max_failed,omitempty" yaml:"max_failed,omitempty" validate:"min=0,max=64" ui:"label=Members that may fail,order=30,help=How many members may fail to apply a change before it is taken back everywhere; 0 needs all" doc:"How many members may fail to apply a change before it is taken back everywhere; 0 needs all." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
}

func (RolloutPolicy) Kind() Kind { return KindRolloutPolicy }

// SAMLProvider is a SAML 2.0 identity provider the console's login page
// offers (Entra ID, AD FS, Keycloak, Okta...). Its metadata is kept in
// the model, so a login fetches nothing; the groups its answer lists map
// to the model's groups by their claim value.
type SAMLProvider struct {
	_                 KindDesc `kind:"name=saml_provider,label=SAML identity provider,group=iam,perm=iam.saml_provider,ai=read,risk=high" doc:"SAMLProvider is a SAML 2.0 identity provider the console's login page offers (Entra ID, AD FS, Keycloak, Okta...). Its metadata is kept in the model, so a login fetches nothing; the groups its answer lists map to the model's groups by their claim value."`
	Meta              `yaml:",inline"`
	Enabled           bool             `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled provider signs nobody in."`
	ConsoleURL        string           `json:"console_url" yaml:"console_url" validate:"required,url,max=512" ui:"label=Console address,order=10,help=This console's public address; the provider posts to it under /auth/saml/acs and reads its metadata at /auth/saml/metadata" doc:"This console's public address; the provider posts to it under /auth/saml/acs and reads its metadata at /auth/saml/metadata." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	EntityID          string           `json:"entity_id,omitempty" yaml:"entity_id,omitempty" validate:"max=512" ui:"label=Entity ID,order=20,help=How the provider knows the console; empty is the metadata address" doc:"How the provider knows the console; empty is the metadata address." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	IdPMetadata       string           `json:"idp_metadata" yaml:"idp_metadata" validate:"required_without=IdPMetadataURL,max=262144" ui:"label=Provider metadata (XML),widget=textarea,order=30,help=Or fetch it from an address below" doc:"Or fetch it from an address below." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	IdPMetadataURL    string           `json:"idp_metadata_url,omitempty" yaml:"idp_metadata_url,omitempty" validate:"omitempty,url,max=1024" ui:"label=Provider metadata address,order=31,help=Fetched daily and kept on the node; taken only signed by the certificate below" doc:"Fetched daily and kept on the node; taken only signed by the certificate below." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	IdPMetadataSigner string           `json:"idp_metadata_signer,omitempty" yaml:"idp_metadata_signer,omitempty" validate:"required_with=IdPMetadataURL,max=16384" ui:"label=Metadata signing certificate (PEM),widget=textarea,order=32,help=The certificate the provider or the federation signs its metadata with" doc:"The certificate the provider or the federation signs its metadata with." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	UsernameAttribute string           `json:"username_attribute,omitempty" yaml:"username_attribute,omitempty" validate:"max=256" ui:"label=User name attribute,order=40,help=Empty uses the subject's NameID" doc:"Empty uses the subject's NameID." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	GroupsAttribute   string           `json:"groups_attribute,omitempty" yaml:"groups_attribute,omitempty" validate:"max=256" ui:"label=Groups attribute,order=50,help=Empty looks for groups and memberOf and the Entra ID groups claim" doc:"Empty looks for groups and memberOf and the Entra ID groups claim." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Certificate       Ref[Certificate] `json:"certificate,omitzero" yaml:"certificate,omitempty" validate:"-" ui:"label=Signing certificate,widget=ref-picker,ref=certificate,role=signs_with,order=60,help=Its key signs requests and decrypts assertions; empty sends requests unsigned" doc:"Its key signs requests and decrypts assertions; empty sends requests unsigned." ref:"role=signs_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (SAMLProvider) Kind() Kind { return KindSAMLProvider }

// RADIUSAccounting takes RADIUS accounting from switches and access points
// that authenticate users (802.1X) and from VPN concentrators: who is
// behind which address. Identity aliases turn that into addresses for the
// packet filter.
type RADIUSAccounting struct {
	_              KindDesc `kind:"name=radius_accounting,label=RADIUS accounting,group=iam,perm=iam.radius_accounting,ai=read+propose,risk=low,replaced_by=radius_client (accounting_only)" doc:"RADIUSAccounting takes RADIUS accounting from switches and access points that authenticate users (802.1X) and from VPN concentrators: who is behind which address. Identity aliases turn that into addresses for the packet filter."`
	Meta           `yaml:",inline"`
	Enabled        bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled accounting target is sent nothing."`
	Listen         string             `json:"listen,omitempty" yaml:"listen,omitempty" validate:"omitempty,hostport" ui:"label=Listen on,order=10,help=Empty is :1813" doc:"Empty is :1813." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port"`
	Clients        []string           `json:"clients" yaml:"clients" validate:"required,min=1,max=64,dive,cidr" ui:"label=Clients,widget=list,list=address,order=20,help=Networks of the switches and access points that report" doc:"Networks of the switches and access points that report." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	Credential     Ref[Credential]    `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Shared secret,widget=ref-picker,ref=credential,role=authenticates_with,order=30" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the shared secret of the accounting server."`
	Secret         string             `json:"secret" yaml:"secret" validate:"max=128" ui:"label=Shared secret (moved),widget=readonly,order=309,help=Kept in a credential now; see Shared secret" secret:"true" doc:"Kept in a credential now; see Shared secret." sensitive:"secret" perm:"field=general" audit:"redact" ai:"none" readonly:"true" deprecated:"replaced_by=credential"`
	GroupAttribute string             `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"omitempty,oneof=Class Filter-Id" ui:"label=Group attribute,widget=select,order=40,help=Where a report carries the user's groups" doc:"Where a report carries the user's groups." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Directory      Ref[LDAPDirectory] `json:"directory,omitzero" yaml:"directory,omitempty" validate:"-" ui:"label=Group lookup,widget=ref-picker,ref=ldap_directory,role=looks_up,order=50,help=A directory that finds the groups of users whose report carries none" doc:"A directory that finds the groups of users whose report carries none." ref:"role=looks_up" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	SessionTimeout string             `json:"session_timeout,omitempty" yaml:"session_timeout,omitempty" validate:"omitempty,duration" ui:"label=Session timeout,order=60,help=How long a session lives without an update; empty is 12h" doc:"How long a session lives without an update; empty is 12h." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (RADIUSAccounting) Kind() Kind { return KindRADIUSAcct }

// Rules refuses new and changed accounting listeners: FreeRADIUS takes all
// RADIUS traffic now (network access R9); the store moves the old ones to
// RADIUS clients that only report accounting.
func (a *RADIUSAccounting) Rules() []FieldError {
	return []FieldError{{Field: "clients", Rule: "moved",
		Message: "RADIUS accounting is received by FreeRADIUS now: add a RADIUS client with Accounting only instead"}}
}
