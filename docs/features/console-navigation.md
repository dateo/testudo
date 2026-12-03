---
type: Feature
title: "Where each object lives in the console"
description: "The console's navigation by task: which page holds each kind of object, and where the wizards and live views are."
status: stable
tags: [features, feature]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Where each object lives in the console

Part of [the web console](console.md).

## Where each object lives

Every change is applied live, so each thing has one place, and that
place shows what the thing is set to do and what it does now. There are
no Running state tabs: an object's row and detail carry its live state;
the kernel's raw view is under System → Diagnostics.

| Group | Page | Tabs: kinds and views |
| --- | --- | --- |
| — | Dashboard | attention, status tiles, charts |
| Policy | Firewall rules | Overview (logged packets by verdict and drops over time, top blocked sources and ports from the log store, rules by hits, rules that never matched), `filter_rule` (the one rule base, with how the firewall runs in its header), `zone`, `geo_region` (Regions: countries a rule's location may name), `policy_set`, `policy_set_instance`, `firewall_policy` (Defaults) |
| | NAT | `nat_rule` |
| | Threat prevention | `ips_policy`, `ips_rule_source` (signature sources), `app_rule`, `xdp_filter` |
| | Zero-trust access | Grants (requested, approved, used here), `access_resource`, `access_policy` |
| | Guest access | `captive_portal`, `voucher_batch` |
| Objects | Hosts & groups | `host`, `host_group` |
| | Services & groups | `service`, `service_group`, built-in services |
| | Dynamic lists | `intel_source` (catalogue and lookup; on a source: Try it on a pasted sample or on the feed before saving, with records by type, samples, rejects with the reason and overlap; Send the file of an upload source; Export as list, CSV, JSON or STIX 2.1), `alias` (URL tables, geo, identity) |
| Logs & monitoring | Logs | Logs (a category per kind: traffic, access, audit; Search history: the log store by category over a range, its records over time, the table's terms asked of the server), Alerts |
| | Sessions | Overview (the table now against its limit, concurrent sessions and table use over time, sessions by state and protocol), the connection table, with flush |
| | Traffic | Overview (received and sent per interface over time, protocol mix, top talkers, top services, a way to the Sankey), Flows (the Sankey first), Top talkers |
| | Replay | recorded sessions |
| Network | Interfaces | Overview (a port panel, in and out per interface over time, errors and drops), `interface` (link, addresses now, traffic, errors; this node's devices with Adopt; a Services section: DHCP, router advertisements, DNS and NTP on it, with Enable DHCP here, which opens a scope prefilled from its network, and Serve here for the resolver or time service), `bond`, `bridge`, `vlan`, `pppoe`, `dhcpv6_client`, Wireless |
| | Routing | Overview (gateways and BGP sessions as a status grid, kernel routes by source and by family), `route` (in the kernel or not), `gateway`, `policy_route`, `bgp_neighbor`, `ospf_area`, `vrf`, `path_policy`, Kernel table, Neighbours |
| | VPN | Overview (tunnels and peers as a status grid, peers online, traffic per tunnel over time, the last handshake of each peer), `wg_tunnel`, `wg_peer` (handshake, endpoint, traffic), `ipsec_tunnel` (IKE and tunnel state), `fabric` |
| | DHCP | Overview (the daemons, and per interface its scope with subnet, pool and leases, router advertisements, relay), `dhcp_scope` (Scopes), `router_advert`, `dhcp_relay` (Relays), Leases |
| | DNS | Overview (the resolver and the interfaces it answers on), `dns_resolver` (Resolver), `dns_record` (Records) |
| | NTP | Overview (chrony and the interfaces it serves), `ntp_service` (Service) |
| | Load balancing | `lb_service`, `lb_router`, `lb_backend_pool`, `middleware` |
| Inventory | Devices | Overview (how many devices are hosts of the model, devices by vendor, interface and kind), devices found (Managed as: the host of each, Make a host… on a row or a selection), users on the network; Scans (a scan by profile of an address, a network, an interface or a zone, the scans of 30 days, a result with new, changed and gone hosts against the scan before or any other, and the model's host of each address); Schedules (`scan_schedule`: a scan that runs on its own every few hours, and warns when a host changed) (the switches, access points and the map moved to Network devices) |
| | Network devices | Overview (definition `netdev`: unreachable devices and findings, how many are read, reachable, on their baseline firmware, ports up; the devices, kinds, changes and firmware); All devices (each with its kind, model and firmware, how it is read and when, its findings); the device page (switches: Overview, Ports with the front panel coloured by state, VLAN, PoE or speed, Neighbours, VLANs as a matrix, Addresses, Configuration with its diff between snapshots, History; access points: Overview, Radios, Clients, Neighbours, Configuration, History, from the controller); the port page and sheet (state, speed, VLANs, PoE, STP, the neighbour or the hosts behind it, traffic, errors, its changes, the path to Testudo); Physical topology (a link to Inventory › Topology, view Physical; the old address `#/live/infrastructure` leads there with its `?q=`); `snmp_profile` (SNMP profiles), `infra_discovery` (Discovery), `network_device` (Adopted), `firmware_baseline` (Firmware), `check_exception` (Intended findings), `device_class` (Device classes), `wireless_controller` (Controllers). Testudo reads devices and never writes to them; a finding offers a command to copy. ADRs: docs/design/network-devices/adr-network-devices.md |
| | Topology | one map with the views Logical (WAN uplinks, firewalls and their HA pair, zones with their segments and hosts, sites and tunnels), Physical (firewalls, core, distribution, access and what hangs from each switch, grouped by building and floor) and Sites; Show Traffic, Problems, Port names; search by name, address or MAC with the path highlighted; As table; focus, the inspector, the minimap; everything in the address. ADRs: docs/design/topology/adr-topology.md |
| Users & authentication | Users & groups | `user`, `group` |
| | Authentication sources | `oidc_provider`, `saml_provider`, `ldap_directory`, `radius_server`, `tacacs_server` |
| | Accounting | `radius_accounting` |
| | Administrators | `role`, `api_token`, `wall_display` (Wall displays: Pair a display with the code the screen shows; delete or disable one to sign its screen out) |
| System | Health | Overview (the subsystems as a status grid, the log store's size per category), subsystems |
| | Changes | change sets, change history, audit log |
| | Cluster & HA | `site`, `cluster_node`, `ha_pair`, `fence_device`, `rollout_policy` |
| | Certificates & credentials | `certificate`, `credential` |
| | Integrations | all integrations, `log_export` (connected, sent), `snmp_agent`, `snmp_user` |
| | Diagnostics | Diagnose connectivity (one connection followed through the node: route, zones, NAT, the deciding rule, inspection, threat lists, logged packets, tracked connections; `POST /api/v1/diagnose`, and "Diagnose this connection" on flow, session and log rows), Kernel firewall & NAT (every kernel rule with its counter, NAT as loaded, other programs' tables), Probes, Captures |
| | Settings | `node_settings`, Data & first run (the default data sources: what each is, about how big, how often, its licence, on, off, offered or deleted, with a switch each and the mode; the Dashboard says once what is fetched), Name resolution & time (the DNS servers, search domains, time sources and zone in effect on this node with where each comes from, the DHCP defaults, and a test that resolves a name and reads the clock), This node (the switch for kernel writes), my account |

A tab of an entry has its own address (`#/<plural>` for a kind,
`#/live/<view>` for a live view); an old address leads to the view that
took its place, with its query (`#/live/nat` and `#/live/connections` →
`#/live/sessions`, `#/live/firewall` → `#/live/logs`, `#/live/routes` →
`#/live/kroutes`, `#/live/wireguard` → `#/wg-tunnels`, `#/services-overview` →
`#/dhcp-overview`). The search
(Ctrl K) finds every entry and every tab.

The sidebar remembers, per user and on the server (`nav.js`): groups
folded by their name (the open entry stays visible), up to five pinned
pages (the pin beside the page title) and the last five visited under the
Dashboard, and the tab each entry was left on, where it reopens. Badges
only where they say something: Logs counts open CRITICAL alerts, Health
has a dot while a subsystem has failed.
