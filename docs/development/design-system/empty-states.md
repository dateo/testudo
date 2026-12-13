---
type: Design Rule
title: "Empty states"
description: "One component for every empty page or table: an icon, a title, one sentence and at most one action, by variant; the catalogue of every empty state the console shows."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Empty states

Part of [the web console](../../features/console.md). The table below is checked against `empty.js` by `internal/web/jstest/empty.test.cjs`.

## Empty states

An empty page or table is one component (`empty.js`): an icon, a title,
one sentence and at most one action. The variant says why it is empty,
so the operator knows what to do next:

| Variant | Means | The action |
| --- | --- | --- |
| first | nothing made yet | makes the first one |
| running | nothing yet; it fills by itself | none |
| off | a feature or dependency is missing | turns it on, or names the package |
| filtered | the filter leaves nothing | Clear filters |
| denied | the role may not read it | none; says which permission and who grants it |
| error | it could not be read | Retry |

Code names a key, never a sentence; the table draws `filtered`, `denied`
and `error` by itself. The catalogue (`internal/web/jstest/empty.test.cjs`
fails when it and this table differ, or when a script writes an empty
state of its own):

| Key | Variant | Title | Sentence | Action |
| --- | --- | --- | --- | --- |
| `status.subsystems` | running | No subsystems yet | Subsystems are listed here as they start. |  |
| `status.privileged` | running | No privileged changes | Every change the helper makes to the host is listed here. |  |
| `status.alerts` | running | No open alerts | An alert opens here when a threshold is crossed. |  |
| `traffic.hosts` | off | No traffic counted | Hosts are counted while the flow capture runs. | Open Flows |
| `traffic.processes` | running | No process seen yet | Traffic whose process is known is counted here. |  |
| `traffic.services` | running | No service matched yet | Traffic to a known port or name is counted here. |  |
| `traffic.flows` | off | No flows yet | Start the capture to see who talks to whom. | Start capture |
| `traffic.connections` | running | No connections in the table | Connections appear as traffic passes. |  |
| `traffic.captures` | first | No captures yet | Start one with the form above. |  |
| `traffic.sankey` | running | No traffic counted yet | Connections show here as they carry data; the capture adds zones, interfaces and services. |  |
| `traffic.sankeyConns` | running | No connections yet | They show here as traffic passes. |  |
| `traffic.history` | running | Nothing recorded in the last {range} | Lines appear as samples come in; pick a longer range to look further back. |  |
| `objects.usedBy` | running | Nothing uses this {kind} | Rules, groups and settings that refer to it are listed here. |  |
| `objects.uses` | running | This {kind} uses nothing else | Objects it refers to are listed here. |  |
| `traffic.cluster` | off | No connection seen at more than one member | Flow capture has to run on the members; start it under Flows on each. |  |
| `updates.nopolicy` | off | No update policy for this node | Without one it looks for no release. Add one under Update policies: where releases are and when to take them. | Update policies |
| `cluster.alone` | off | This node runs alone | To make it part of a cluster, start it with --cluster-raft and --cluster-api, on addresses of the site mesh, never on a WAN interface. |  |
| `netdev.none` | first | No network device yet | A discovery finds switches, access points and routers over SNMP and LLDP: add one under Network devices, Discovery. |  |
| `anomalies.none` | running | No open anomalies | Every watched figure is compared with its usual range for the weekday and hour; what leaves it for long enough shows here. |  |
| `anomalies.state` | running | No {state} anomalies | Anomalies move here when someone marks them so. |  |
| `changes.sets` | first | No change sets | Name one above, then add changes to it from any form; they are applied together when you apply the set. |  |
| `inventory.devices` | first | No devices yet | Scan a network with the form above to find the devices on it. |  |
| `inventory.nmap` | off | nmap is not installed on this node | Install it (apt install nmap), then scan; devices seen in traffic are listed without it. |  |
| `inventory.scans` | first | No scans yet | Scan a network with the form above; each scan is kept 30 days and compared with the one before. |  |
| `inventory.scanempty` | running | No host answered | Nothing was up at the target, or a firewall on the way kept the probes out. |  |
| `inventory.unscanned` | running | No scan found it | Scans of the last 30 days that find this address are listed here. |  |
| `inventory.neighbours` | running | No neighbours learned | Reading the neighbour table needs CAP_NET_ADMIN. |  |
| `inventory.leases` | running | No leases yet | Leases are listed as clients ask for an address. |  |
| `extdata.none` | first | No external data yet | Add a threat list or a reference source under Intelligence sources; it shows here with its publisher and freshness. |  |
| `extdata.unused` | running | Not used | No rule, list, region, DNS filtering or IPS policy names it. |  |
| `extdata.nomatches` | running | No matches in 30 days | Traffic to or from it is counted here as it is blocked, allowed, refused by DNS or dropped early. |  |
| `extdata.missing` | running | No such data object | It may have been removed, or the reference data does not know it yet. |  |
| `assistant.none` | first | No conversations yet | Your questions to the assistant are kept here for 30 days, or as long as your administrator set. |  |
| `objects.consistent` | running | The model agrees with itself and the network | No record answers a missing address, no host is copied, no lease or endpoint disagrees with its host. |  |
| `objects.hostRelated` | first | Nothing comes with this host | No local zone, DHCP scope, service or group fits its name and addresses yet. |  |
| `users.sessions` | first | Nobody reported | Add a RADIUS client that reports accounting, or give WireGuard peers a user. |  |
| `nac.policies` | first | No policy yet | Policies decide which role an endpoint gets; the first that matches wins. Start with quarantine, your certificates and an Everything else. |  |
| `nac.sessions` | first | No session on this node | Sessions appear when a switch or access point asks for an endpoint, in Monitor or Enforce. |  |
| `nac.scopes` | first | Network access is off everywhere | Add a scope for a zone, a Wi-Fi network, a switch or some of its ports, and start it in Monitor. |  |
| `identity.reach` | running | No rule names them | No rule names this user, their groups, their devices or any signed-in user. |  |
| `identity.devices` | first | No device bound | Add a WireGuard peer for this user; until then rules for them cannot match. |  |
| `identity.members` | first | No members | Add users to the group, map an identity provider's group to it, or put it in another group. |  |
| `identity.rules` | running | No rule names users or groups | Rules match addresses until one names users, groups or devices on its From side. |  |
| `identity.bindings` | first | Nobody is signed in | Addresses get a user from WireGuard peers bound to users, network access sessions, RADIUS accounting and the captive portal. |  |
| `logs.stored` | running | No stored records in this range | Records are kept as they come: traffic from rules that log, alerts, system lines and changes. |  |
| `firewall.log` | off | Nothing logged yet | Switch logging on for a rule, or for the policy's drops. |  |
| `firewall.rules` | first | No rules on this node | Filter rules are made under Policy. | Open filter rules |
| `firewall.tables` | running | No engine rule set | The engine rule set appears once the firewall is applied. |  |
| `firewall.kernel` | running | No engine rules visible | The engine shows no rules, or this process may not read them. |  |
| `firewall.nat` | first | No NAT rules on this node | Publish a server to the internet with a port forward. | Open NAT rules |
| `firewall.first` | first | No rules yet | Create rule makes the first one; it lands at the top. |  |
| `firewall.similar` | running | No similar rule | No rule for the same traffic differs from it in only one part. |  |
| `firewall.impact` | running | Nothing to measure yet | No connections were seen to measure the rule against; the line fills in as traffic passes. |  |
| `firewall.routes` | running | No routes in the routing table | Routes appear once an interface has an address. |  |
| `access.grants` | first | No grants yet | Request access above; an access policy says who may ask and who approves. |  |
| `access.events` | running | No access events yet | Requests, approvals and sessions are logged here. |  |
| `replay.sessions` | running | No sessions recorded yet | A session is recorded while Testudo runs. |  |
| `replay.anomalies` | running | No anomalies in this session | Nothing crossed a threshold while it was recorded. |  |
| `replay.snapshots` | running | No snapshots in this session | Snapshots are taken when an incident starts. |  |
| `services.dhcp` | first | No DHCP yet | A scope hands out addresses on one interface; the firewall opens DHCP there only. | Create scope |
| `services.dns` | first | No DNS resolver yet | A resolver answers names for the clients of the interfaces it listens on, and can filter them. | Create resolver |
| `services.ntp` | first | No time service yet | A time service keeps this node's clock and can serve time on interfaces. | Create time service |
| `topology.none` | first | No interfaces yet | The map shows zones, interfaces and tunnels once an interface is set up. | Add an interface |
| `infra.none` | first | No infrastructure discovery yet | Name the switches and firewalls to ask, and an SNMP profile to ask them with: Devices, Infrastructure discovery. |  |
| `infra.notyet` | running | Not polled yet | The first poll runs within a minute of the discovery being enabled, or now with Poll now. |  |
| `infra.ports` | running | No ports reported | The device reported no interface table. |  |
| `infra.unpolled` | off | Not polled | Only its neighbours name this device: it is outside the networks a poll may go to, or it did not answer any profile. |  |
| `charts.none` | running | Nothing to show yet | Values appear as they are counted. |  |
| `activity.none` | running | Nothing running | Scans, imports and other long tasks show here while they run, and for a day after. |  |
| `objects.list` | first | No {kind} yet | {help} | Create {one} |
| `objects.history` | running | No recorded changes | Every change to this object is listed here. |  |
| `objects.unused` | first | Nothing uses it yet | Pick it in a source or server first; then it can be tried. |  |
| `objects.denied` | denied | Nothing you may read here | Your role has no read permission for this page; an administrator grants it under Users & authentication. |  |
| `network.tunnels` | first | No tunnels | No other site shares an uplink color with this member. |  |
