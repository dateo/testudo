package assistant

// viewDocs say what each live view and extra tab of the console shows, in
// one or two sentences (docs/features/console-navigation.md). Kinds' pages
// take their kind's doc instead. A test fails on a view without one.
var viewDocs = map[string]string{
	// Entries without tabs.
	"section:dashboard": "The Overview: what needs attention now, status tiles for every area and charts of traffic, drops and health.",
	"section:sites":     "Compare sites: the sites side by side with their health, traffic and alerts.",
	"section:history":   "Replay: recorded sessions of flows, firewall, routes and alerts to step through after an incident.",
	"section:topology":  "The topology map: logical (WAN uplinks, firewalls, zones, segments, hosts, tunnels), physical (switches, access points, what hangs from each port) and sites; search a name, address or MAC to see its path.",

	// Policy.
	"firewall-overview": "Firewall overview: logged packets by verdict, drops over time, top blocked sources and ports, rules by hits and rules that never matched.",
	"ov-nat":            "NAT overview: port forwards, source NAT and masquerading with their hit counters.",
	"ov-threat":         "Threat prevention overview: intrusion prevention, signature sources, application rules and early drop with what they blocked.",
	"nac-overview":      "Network access (NAC, 802.1X, MAC authentication) overview: authentications, rejections, endpoints by role and VLAN.",
	"nac-policies":      "Network access policies in their order: which device or user gets which role, VLAN or quarantine, by MAC, certificate, group or device class.",
	"nac-sessions":      "Network access sessions now: each endpoint with its MAC, user, switch port, VLAN, role and the policy that decided; reauthenticate or quarantine one.",
	"nac-settings":      "Network access settings: authentication methods (EAP-TLS, PEAP, MAB), certificates and RADIUS defaults.",
	"ov-access":         "Zero-trust access overview: requested, approved and used grants and the resources they open.",
	"access":            "Zero-trust access grants: requests, approvals, active grants and their expiry; revoke one.",
	"ov-guest":          "Guest access overview: captive portals, vouchers and guests signed in.",

	// Objects.
	"ov-hosts":    "Hosts and groups overview: hosts by group and zone, hosts without a group, and where each is used.",
	"consistency": "Consistency of hosts: addresses, DNS records, DHCP reservations and NAT targets that disagree with their host.",
	"ov-services": "Services overview: services and service groups and the rules that use them.",
	"ov-lists":    "Dynamic lists overview: threat feeds, URL tables, geo and identity aliases with their size and last update.",

	// Logs & monitoring.
	"ov-logs":           "Logs overview: log volume by category, top sources and the newest critical records.",
	"logs":              "Logs: traffic, access and audit records, searchable by text and field (rule, source, destination, port), over a time range.",
	"alerts":            "Alerts: open and past alerts with severity, the anomaly or rule that raised them, and acknowledge.",
	"anomalies":         "Anomalies: latency, jitter, packet loss, DNS timing, retransmissions, drops and route instability the engine detected.",
	"traffic":           "Traffic overview: received and sent per interface over time, protocol mix, top talkers and top services.",
	"flows":             "Flows: live flows as a Sankey and a table, by interface, process, source, destination, port and service.",
	"talkers":           "Top talkers: the hosts and services using the most bandwidth.",
	"sessions-overview": "Sessions overview: the connection table now against its limit, concurrent sessions and table use over time, sessions by state and protocol.",
	"sessions":          "Sessions: the kernel's connection tracking table (conntrack) with NAT state; flush one.",

	// Network.
	"ifaces-overview":  "Interfaces overview: a port panel, in and out per interface over time, errors and drops.",
	"wifi":             "Wireless: wireless interfaces, their SSIDs and clients.",
	"routing-overview": "Routing overview: gateways and BGP sessions as a status grid, kernel routes by source and family.",
	"kroutes":          "The kernel routing table: every route in effect with its source (static, connected, BGP, OSPF, DHCP).",
	"neighbours":       "Neighbours: the ARP and NDP table, addresses with their MAC and interface.",
	"vpn-overview":     "VPN overview: WireGuard and IPsec tunnels and peers as a status grid, peers online, traffic per tunnel and the last handshake of each peer.",
	"ov-dhcp":          "DHCP overview: the daemons and per interface its scope with subnet, pool and leases, router advertisements and relays.",
	"ov-dns":           "DNS overview: the resolver and the interfaces it answers on.",
	"ov-lb":            "Load balancing overview: services, routers and backend pools with their health.",

	// Inventory.
	"devices-overview":       "Devices overview: how many devices are hosts of the model, devices by vendor, interface and kind.",
	"devices":                "Devices found on the network by discovery (ARP, DHCP, scans, NAC, switch ports), with the evidence for each field; make a host from one.",
	"scans":                  "Scans: network scans by profile of an address, network, interface or zone, and what changed against the scan before.",
	"netdev-overview":        "Network devices overview: switches and access points, unreachable devices, findings, firmware against baseline, ports up.",
	"netdev-devices":         "All network devices (switches, access points) with their kind, model, firmware, how they are read and their findings.",
	"topology?view=physical": "The physical topology: switches, access points and what hangs from each port, by building and floor.",

	// System.
	"ov-users":         "Users and authentication overview: users, groups, sign-ins and authentication sources.",
	"signed-in":        "Signed-in addresses: which user is behind which address now (identity for rules).",
	"health-overview":  "Health overview: the subsystems as a status grid and the log store's size per category.",
	"health":           "Subsystems: the health of every daemon and collector, with their last error.",
	"assistant-health": "The assistant's health: the node settings that apply here, the model, its address, whether it answers and calls tools, the use of the last day and the last failure.",
	"diagnose":         "Diagnose connectivity: why can or can't A reach B; follows one connection through the node: route, zones, NAT, the deciding rule, inspection, threat lists, logged packets.",
	"diagnostics":      "The kernel's firewall and NAT rule set as loaded (nftables), every rule with its counter, and other programs' tables.",
	"probes":           "Probes: ping, TCP, UDP and DNS tests to a target, with latency and loss.",
	"tcpdump":          "Packet captures: start a capture on an interface with a filter and download it.",
	"ov-certs":         "Certificates and credentials overview: certificates by expiry, authorities, and credentials by use.",
	"ov-integrations":  "Integrations status: what each integration sent and when, and its errors.",
	"settings":         "This node: the switch for kernel writes and the node's own settings.",

	// Extra tabs.
	"changesets":            "Change sets: drafts and pending changes, their diff and impact; commit and confirm.",
	"history":               "Change history: every committed change with who, when and its diff; undo one.",
	"audit":                 "The audit log: every action by every person and process.",
	"service-catalog":       "Built-in services: the well-known ports and protocols Testudo knows by name.",
	"integrations-overview": "Integrations: Sentry, Guacamole, log export, SNMP and other connected systems.",
	"dhcp-overview":         "The DHCP service: whether Kea runs, on which interfaces, with which scopes.",
	"dhcp-leases":           "DHCP leases: addresses handed out now, with MAC, hostname and expiry.",
	"dns-overview":          "The DNS service: whether the resolver runs and on which interfaces.",
	"ntp-overview":          "The time service: chrony, its sources and the interfaces it serves.",
	"naming":                "Name resolution and time on this node: DNS servers, search domains, time sources and zone, with where each comes from; test a name and the clock.",
	"default-data":          "Data and first run: the default data sources (GeoIP, threat lists, signatures), each with its size, licence and a switch.",
	"updates":               "Updates of this node: the running version and its root slots, the newest signed release its update policy offers with its notes, the last update and backup, and Install now, Install in the window, Reboot into and Roll back.",
	"data":                  "External data: the catalogue of threat lists, countries, regions, AS and cloud ranges, with a lookup of an address or name.",
	"cluster-overview":      "Cluster status: members, the leader, HA pairs and replication.",
	"site-flows":            "Flows across sites: traffic between the sites of a cluster.",
}

// synonyms are words people use for a page that its title and doc lack.
var synonyms = map[string]string{
	"page:filter-rules":        "firewall policy allow block deny permit accept drop traffic access rulebase acl",
	"page:nat-rules":           "port forward forwarding dnat snat masquerade translation",
	"page:dhcp-scopes":         "dhcp pool range lease reservation vlan subnet address assignment",
	"page:hosts":               "server machine address ip object",
	"page:host-groups":         "group of hosts",
	"page:vlans":               "vlan tag 802.1q segment",
	"page:interfaces":          "nic port ethernet link address ip static",
	"page:routes":              "static route gateway next hop",
	"page:wg-peers":            "wireguard vpn client peer phone laptop",
	"page:wg-tunnels":          "wireguard vpn tunnel",
	"page:users":               "account login person",
	"page:roles":               "permission rights admin",
	"page:nac-policies":        "nac 802.1x mab printer vlan assignment by mac device class quarantine",
	"page:certificates":        "tls ssl cert expiry acme",
	"page:dns-records":         "dns name record a aaaa cname",
	"page:live/diagnose":       "reach connect connection blocked why cannot ping troubleshoot",
	"page:live/logs":           "log syslog record packet logged dropped",
	"page:live/sessions":       "conntrack connection state",
	"page:live/anomalies":      "slow latency loss jitter",
	"page:live/kroutes":        "routing table route",
	"page:changesets":          "commit confirm pending draft rollback",
	"page:audit":               "who changed",
	"page:node-settings":       "threshold sentry retention setting assistant model",
	"page:live/nac-sessions":   "nac endpoint mac switch port authenticated authentication 802.1x device who",
	"page:live/netdev-devices": "switch access point ap",
}
