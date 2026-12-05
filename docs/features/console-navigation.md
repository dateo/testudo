---
type: Feature
title: "Where each object lives in the console"
description: "The console's navigation by task: which page holds each kind of object, and where the wizards and live views are."
status: stable
tags: [features, feature]
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Where each object lives in the console

Part of [the web console](console.md).

## Where each object lives

Every change is applied live, so each thing has one place, and that
place shows what the thing is set to do and what it does now. There are
no Running state tabs: an object's row and detail carry its live state;
the kernel's raw view is under **System › Diagnostics › Engine rule set**.

The sidebar has the entries **Overview** and **Compare sites** (shown
with two sites or more) at the top, then the groups below. Each entry has
a row of tabs: its live views and the kinds of the model it holds. A tab
shows only when the user's role may read it. The user guides in
[docs/user](../user/index.md) describe each page.

| Group | Page | Tabs: kinds and views |
| --- | --- | --- |
| — | Overview | Needs you, the health grade, throughput, what was blocked, the sites |
| — | Compare sites | every site side by side |
| Policy | Firewall rules | Overview (allowed and blocked, rules applied, rule hygiene, top rules and blocked sources), Rules (`filter_rule`: the one rule base; the default rules of `firewall_policy` are its rows), Zones (`zone`), Policy sets (`policy_set`), Set placements (`policy_set_instance`) |
| | NAT & port forwarding | Overview, NAT rules (`nat_rule`) |
| | Threat prevention | Overview, IPS policy (`ips_policy`), Signature sources (`ips_rule_source`), Applications (`app_rule`), Early drop (`xdp_filter`) |
| | Network access | Overview, Policies (`nac_policy`), Roles (`nac_role`), Endpoints (`nac_endpoint`), RADIUS clients (`radius_client`), Device certificates (`device_certificate`), Sessions, Settings (`nac_scope`, `nac_settings`) |
| | Zero-trust access | Overview, Grants (requested, approved, used here; `access_grant`), Resources (`access_resource`), Access policies (`access_policy`), Access settings (`access_settings`) |
| | Guest access | Overview, Captive portals (`captive_portal`), Vouchers (`voucher_batch`) |
| Objects | Hosts & groups | Overview, Hosts (`host`), Host groups (`host_group`), Consistency |
| | Services & groups | Overview, Services (`service`), Service groups (`service_group`), Built-in services |
| | Dynamic lists | Overview, Lists (`alias`: hosts, networks, ports, URL tables, DNS names), Regions (`geo_region`: countries a rule's location may name), Intelligence sources (`intel_source`: on a source, Try it on a pasted sample or on the feed before saving; Send the file of an upload source; Export as list, CSV, JSON or STIX 2.1), External data (the catalogue and lookup, `#/data`) |
| Logs & monitoring | Logs | Overview, Logs (a category per kind: traffic, access, audit; Search history over a range), Alerts, Anomalies |
| | Traffic | Overview (received and sent per interface, protocol mix, top talkers, top services), Flows (the Sankey first), Top talkers |
| | Sessions | Overview (the table against its limit, sessions by state and protocol), Sessions (the connection table, with flush) |
| | Replay | the past sessions with their anomaly timeline and snapshots |
| Network | Interfaces | Overview (a port panel, in and out per interface, errors and drops), Interfaces (`interface`: link, addresses now, traffic, errors; this node's devices with Adopt; DHCP, router advertisements, DNS and NTP on it), Bonds (`bond`), Bridges (`bridge`), VLANs (`vlan`), PPPoE (`pppoe`), DHCPv6 (`dhcpv6_client`), Wi-Fi radios (`wifi_radio`), Wi-Fi networks (`wifi_network`), Wireless |
| | Routing | Overview (gateways and BGP sessions as a status grid), Static routes (`route`), Gateways (`gateway`), Policy routes (`policy_route`), BGP (`bgp_neighbor`), OSPF (`ospf_area`), VRFs (`vrf`), Path policies (`path_policy`), Routing table, Neighbours |
| | DHCP | Overview, DHCP service (the daemons, and per interface its scope, router advertisements and relay), Scopes (`dhcp_scope`), Router advertisements (`router_advert`), Relays (`dhcp_relay`), Leases |
| | DNS | Overview, DNS service (the resolver and the interfaces it answers on), Resolver (`dns_resolver`), Records (`dns_record`), Dynamic DNS (`dynamic_dns`) |
| | NTP | Overview (chrony and the interfaces it serves), Service (`ntp_service`) |
| | VPN | Overview (tunnels and peers as a status grid, traffic per tunnel, the last handshake of each peer), Tunnels (`wg_tunnel`), Peers (`wg_peer`: handshake, endpoint, traffic), IPsec (`ipsec_tunnel`: IKE and tunnel state), Fabric (`fabric`) |
| | Load balancing | Overview, Load balancer services (`lb_service`), Routers (`lb_router`), Pools (`lb_backend_pool`), Middlewares (`middleware`) |
| Inventory | Devices | Overview (how many devices are hosts of the model, devices by vendor, interface and kind), Devices (Managed as: the host of each, Make a host… on a row or a selection; users on the network), Scans (a scan by profile of an address, a network, an interface or a zone; a result against the scan before or any other), Schedules (`scan_schedule`), Merges (`device_merge`) |
| | Network devices | Overview (unreachable devices and findings), All devices, Physical topology (opens Inventory › Topology in its Physical view; the old address `#/live/infrastructure` leads there with its `?q=`), SNMP profiles (`snmp_profile`), Discovery (`infra_discovery`), Device classes (`device_class`), Adopted (`network_device`), Intended findings (`check_exception`), Firmware (`firmware_baseline`), Controllers (`wireless_controller`). A device page has its own tabs (switches: Overview, Ports, Neighbours, VLANs, Addresses, Configuration, History; access points: Overview, Radios, Clients, Neighbours, Configuration, History). Testudo reads devices and never writes to them; a finding offers a command to copy. ADRs: docs/design/network-devices/adr-network-devices.md |
| | Topology | one map with the views Logical, Physical and Sites; Show Traffic, Problems, Port names; search by name, address or MAC with the path highlighted; As table; everything in the address. ADRs: docs/design/topology/adr-topology.md |
| System | Users & authentication | Overview, Users (`user`), User groups (`group`), Roles (`role`), Sign-in settings (`sign_in_settings`), API tokens (`api_token`), Wall displays (`wall_display`: Pair a display with the code the screen shows), Identity provider (`oidc_provider`), LDAP / AD (`ldap_directory`), RADIUS (`radius_server`), TACACS+ (`tacacs_server`), SAML (`saml_provider`), RADIUS accounting (`radius_accounting`), Signed-in addresses |
| | Health | Overview (resources, the subsystems that are not fine, HA and cluster), Subsystems, Assistant |
| | Diagnostics | Diagnose connectivity (one connection followed through the node: route, zones, NAT, the deciding rule, inspection, threat lists, logged packets, tracked connections; `POST /api/v1/diagnose`, and "Diagnose this connection" on flow, session and log rows), Engine rule set (every kernel rule with its counter, NAT as loaded, other programs' tables), Probes, Captures |
| | Changes | Change sets, Change history, Audit log |
| | Cluster & HA | Cluster status, Flows across sites, Sites (`site`), Nodes (`cluster_node`), HA pairs (`ha_pair`), Rollout (`rollout_policy`), Fence devices (`fence_device`) |
| | Certificates & credentials | Overview, Certificates (`certificate`), Credentials (`credential`), Authorities (`certificate_authority`) |
| | Settings | Node settings (`node_settings`: thresholds, flow export, integrations, by scope), Log export (`log_export`), SNMP (`snmp_agent`), SNMP users (`snmp_user`), Assistant models (`ai_endpoint`), Integrations (a card per integration), Name resolution & time (the DNS servers, search domains, time sources and zone in effect on this node with where each comes from, the DHCP defaults, and a test), Data & first run (the default data sources, with a switch each), Integrations status, This node (the switch for kernel writes, learned baselines, My account) |

A tab of an entry has its own address (`#/<plural>` for a kind,
`#/live/<view>` for a live view). An entry opens on its first tab, so the
sidebar links there: Firewall rules is `#/live/firewall-overview`,
Routing `#/live/routing-overview`, Changes `#/changesets`. An old address
leads to the view that took its place, with its query (`#/live/nat` and
`#/live/connections` → `#/live/sessions`, `#/live/firewall` →
`#/live/logs`, `#/live/routes` → `#/live/kroutes`, `#/live/wireguard` →
`#/wg-tunnels`, `#/live/identity` → `#/users`, `#/live/objects` →
`#/hosts`, `#/live/intel` → `#/intel-sources`, `#/services-overview` →
`#/dhcp-overview`, `#/live/infrastructure` →
`#/live/topology?view=physical`). The search (Ctrl K) finds every entry
and every tab.

The sidebar remembers, per user and on the server (`nav.js`): groups
folded by their name (the open entry stays visible), up to five pinned
pages (the pin beside the page title) and the last five visited under
Overview, and the tab each entry was left on, where it reopens. Badges
only where they say something: Logs counts open CRITICAL alerts, Health
has a dot while a subsystem has failed.
