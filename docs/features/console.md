---
type: Feature
title: "The web console"
description: "The console is a client of /api/v1 (the model, changes, status) and /api/live (pushed live views)."
generated: { by: docs-agent/1, at: 2026-11-26T18:27:49Z }
---

# The web console

The console is a client of `/api/v1` (the model, changes, status) and
`/api/live` (pushed live views). Everything it changes goes through the
model's change path: a draft, its difference, a commit, a confirmation
within 60 seconds or the rollback. It runs offline, without a build step,
under a strict Content-Security-Policy. Libraries and structure:
[ADR 0005](../decisions/0005-console-libraries.md).

**The design is specified in [docs/design/](../development/design-system/README.md)**, the
Testudo Console Design System: tokens, components, vocabulary, the laws
of UX, the Taste rules and the Review gate every change passes. Where this
page and the guide disagree, the guide wins. How the console follows it,
and what is still open: [docs/design/adr-rollout.md](../decisions/0020-design-system-rollout.md)
and [docs/design/audit.md](../references/audits/design-audit.md). The component gallery is at
`/console/_gallery` for administrators.

## Principles

* **Visibility first.** The network quality grade, live flows, the Sankey
  and the topology stay at the front; every object shows what it does now
  (hits, state, last use) next to how it is configured.
* **One pattern for every object.** A list and a detail with the same
  tabs (Overview, Configuration, References, Live, History), the same
  actions, the same pills.
* **The system carries the complexity** (Tesler): defaults, suggestions of
  existing objects, wizards that make several objects as one change.
* **Visible state** (Nielsen): the pending change and its countdown, drift,
  health, who is signed in and what they may do, are always in sight.
* **Nothing hidden by permission**: what a user may not do is shown
  disabled with the reason.
* **Accessible**: keyboard everywhere, visible focus, colour never alone
  (severity has an icon and a word), WCAG 2.2 AA contrast in light and dark.

## Look

The console is the TUI's sibling and looks like it. The rules, all in
`internal/web/assets/app.css` (tokens for both themes at the top):

* **Sections are framed like the TUI's panels**: a rule with a corner
  tick, the title set on the rule, the section's tools at its right end.
  No boxed cards, no shadows on the page; only what floats (menus,
  dialogs, toasts) is raised.
* **Colour means state.** Controls, selection, focus and the brand are
  ink. Green, amber and red are ok, warning and failure; blue draws data.
  A healthy screen is nearly monochrome: what is coloured needs a look.
* **States are square LEDs** before a word (port lights), not tinted
  pills. Critical is the one state that fills.
* **Figures are readouts**: label, figure in the condensed face, one line
  of context, a vertical rule between them. A zero or "none" is drawn
  quiet.
* **Type**: IBM Plex Sans Condensed for titles, navigation, column heads
  and figures; IBM Plex Sans for prose and forms; IBM Plex Mono only for
  what a machine reads (addresses, ports, keys, IDs). Sentence case,
  no tracked capitals, no middle-dot strings.
* **One control height** (30 px, 26 px compact); radii by what a thing
  is: 3 px controls, 6 px floating surfaces, none for sections.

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

## The context bar

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ ☰  Firewall › Rules      [scope: all sites ▾]  [ Search  Ctrl K ]            │
│                     ● 2 changes pending · confirm in 0:47 [Diff] [Confirm] [Roll back] │
│                                               ● healthy   alice · admin  ◐ ⇅ │
└──────────────────────────────────────────────────────────────────────────────┘
```

Search finds objects by name, address or port across every kind, pages,
and the addresses of live flows. ◐ switches light and dark, ⇅ comfortable
and compact; both are kept per browser.

## The object pattern

```text
List                                              Detail (drawer or page)
┌ Aliases ───────────── [filter… ] [Columns ▾] [+ New] ┐  ┌ alias  office-nets ─────────────┐
│ ☐ Name         Type     Entries      Used by  State   │  │ Overview Configuration References│
│ ☐ office-nets  network  10.1.0.0/16  4 rules  active  │  │ Live History                     │
│ ☐ dmz-hosts    host     3            1 rule   pending │  │  Used by: ▸ rule allow-web       │
│ …  (virtualised, 10,000+ rows)                        │  │           ▸ nat publish-web      │
│ [Disable] [Delete] [Export CSV/JSON]  (with selection)│  │  Uses:    –                      │
└───────────────────────────────────────────────────────┘  │  [Edit] [Clone] [Delete…]        │
                                                           └──────────────────────────────────┘
```

* Delete shows what refers to the object first; a referenced object
  cannot go until the references do.
* Objects appear everywhere as pills: type, name, a card with key facts
  on hover, the detail on click.

## The rule table

```text
┌ Rules ─ [lan → wan ▾] [Policy lookup: src __ dst __ port __ (Find)] ────────────┐
│ ▾ lan → wan                                                                     │
│ ≡ 10  allow-web   office-nets → any   tcp 80,443   accept  log  12,401  2s ago ▁▃▅│
│ ≡ 20  block-smb   any → any           tcp 445      drop         0      never   ⚠ │
│ ▾ wan → dmz                                                                     │
│ ≡ 30  publish     any → web-1         tcp 443      accept       880   now  NAT ↗  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

One rule base (ADR P4, docs/design/policy/adr-policy.md): one table in
sections by a rule's exact From and To zones, where "This firewall" is a
zone on either side, each section marked To this firewall, Through or From
this firewall and closed by what its traffic falls to. A segmented filter
(All traffic, Through, To this firewall, From this firewall) narrows the
one table and is kept in the address. From and To show zones, interfaces,
addresses, countries (ISO code and name), regions and AS numbers as pills,
excluded ones dashed with "not". The search matches all of them;
`country:germany`, `zone:dmz`, `interface:eth0`, `as:AS14061`, `tag:` and
`ticket:` become filter chips. Order is one sequence per kernel chain:
moving a rule into another section asks first and gives it that section's
zones. A rule that never matched is flagged, a disabled one is greyed
out, a rule a NAT rule leads to shows it. The policy lookup answers which
rule a connection meets first and what of its interfaces and locations
decided.

The rule editor (ADR P6) opens in the SideSheet: the rule in words at the
top, the action as a segmented control (Allow, Allow + inspect, Block,
Reject), From and To as two equal blocks (zones, interfaces, addresses,
locations with Only from / Not from), the service, a line on what the rule
as edited does to the connections of the last 24 hours (POST
/api/v1/rule-impact), then the rule's name and notes, and "Schedule,
logging, rate limit, connection states, tunnel, expiry" folded away.

Users and groups (docs/design/identity/adr-identity-rules.md): a rule's
From block names users, groups, WireGuard devices or Any signed-in user;
it matches only traffic Testudo can tie to one of them, and the editor
says who matches right now and who cannot (a member without a device). A
user's Access tab shows what they can reach and through which rule and
group, Check a connection as them, their devices and sign-ins; a group's
Members tab its members and who cannot match; Users & authentication,
Signed-in addresses, who is at which address, from which source and how
sure, the peers bound to nobody, and the rules for users with how many
they match. A single sign-on registers the person as a remote user, with
the groups its claims map to.

Every list field is a ListInput (docs/design/components/ListInput): chips
checked by the server's own rule, an ordered list where the order counts,
a key-value editor for maps, a summary with Edit list above 20 values.

## Wizards

```text
① What  ──  ② Where  ──  ③ Who may  ──  ④ Summary
```

Each step validates on its own and proposes existing objects; the summary
lists every object to be made with its references and the difference; the
result is one change, committed and confirmed as one.

The wizards: port forward; publish a web service (certificate, pool,
HTTPS service, router by host name, the rule for clients); load
balancing; internet access for a zone; site-to-site VPN (IPsec, its zone,
rules both ways, a key made in the browser); remote access VPN
(WireGuard, key made on the node); threat protection (IPS, threat lists,
early drop on the uplinks); a new network segment. The server's plan
checks every object before the summary.

A wizard starts where its task starts: a button in the header of the
pages of the kinds it makes (Port forward… on NAT and Firewall rules, New
network segment… on Interfaces and VLANs, Publish a web service… and Load
balancing… on Load balancing, the VPN wizards on their tunnels, Threat
protection… on Dynamic lists and Threat prevention), and from the search
(Ctrl K) as a "Guided" result. A role that cannot write the kind does
not see it.

## Rules, drafted where they land

A rule's form asks From and To first ("This firewall" as either end);
the direction follows. In the rule table every zone pair offers Add rule
here and every rule Add after: a row marks the place, the form opens
beside the table and says while it is filled in where the rule lands,
whether an earlier rule already matches all of it and which later rules
it would take all traffic from. Applying inserts it and numbers the
direction's rules ten apart, in one change. Block on a live row drafts a
drop rule at the top the same way.

Before a change that could cut traffic, the console asks the server
(`POST /api/v1/impact`) which of the connections open now it would stop:
the Changes page for change sets, and the delete of a rule, zone, alias,
NAT rule or the policy at the step where its name is typed.

## Tables

Every list is one table (`table.js`, [ADR 0006](../decisions/0006-console-tables-and-rendering.md)):
object lists, live views, history, logs, leases, peers.

* **Toolbar**: filter with chips, quick filters with counts, the count,
  the live state and Pause, Columns, Export, the primary action at the
  end. With rows selected, a bulk bar takes its place (several deletions
  are one change, through a change set).
* **Filter terms**: free text, `field:value`, `-field:value` to exclude,
  `a,b` for any of, `"two words"`; addresses match by containment
  (`src:10.1.0.0/16`), ports by range (`port:1000-2000`), numbers and
  durations by comparison (`hits:>1000`, `age:<5m`), `used:0` finds
  unused objects. A click on a value offers filter to this, exclude
  this, copy.
* **The address** holds the terms, the sort (`sort=-hits,name`, shift-
  click for a second key) and the open row; the user's preferences hold
  columns and their order (`/api/v1/preferences`, server-side).
* **Rows are links**; ↑↓ move, Enter opens, Space selects, `/` filters.
  An object opens beside its list, which keeps its scroll; back closes
  it.
* **Live tables** update rows in place by key; while the pointer is in
  them, a row is selected or text is selected, rows hold still (values
  still change) and new rows wait behind a button; Pause stops all.
  Long lists keep only the rows in view in the page.
* **Cells**: units and tabular figures, addresses in mono with Copy,
  long values cut in the middle with the whole on hover, times as "4 min
  ago" with the absolute time and zone on hover.

## Activity centre

The header's activity button holds the node's long tasks (`activity.js`,
[ADR 0012](../decisions/0012-discovery-jobs.md)): a ring while one runs, a dot
when one ended that the user has not looked at. The tray lists running
jobs with their step, progress, time and Stop, then the day's finished
ones with their result and a link to it. A job the user started that
ends while they are elsewhere in the console says so in a toast (with
Review), or in an error notice when it failed.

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

## The Overview

Every overview is the one OverviewPage template
(docs/design/components/OverviewPage, ADRs O1 to O7 in
docs/design/dashboards/adr-overviews.md): a header with the scope and the
time range (1 h, 24 h, 7 days or Custom, kept in the address), one
attention line (only what is not fine, or one green line), exactly four
KPI tiles, and at most two rows of panels (the Overview has three). Each
overview is a definition in `internal/overview/defs/` and is answered by
one request, `GET /api/v1/overviews/<area>`.

- **Overview** (Home): Needs you, Sites, the last 24 hours with the
  committed changes marked, what is different since your last visit
  (new, gone and changed devices, services, tunnels, certificates, lists,
  countries and networks), and the areas' state. When nothing needs
  attention it shows its quiet rows: what was resolved, what is coming up
  (certificates and temporary rules that end within 7 days), what is
  different.
- **Compare sites** (shown with two sites or more), and an Overview tab
  first in each of the 22 areas.
- **Anomalies** (Logs & monitoring): a deviation from the weekday-hour
  band of the last four weeks, grouped, with its likely cause (a change
  in the 15 minutes before), Roll back when that change is the latest,
  and Acknowledge, Expected, Not caused by this, Useful or Noise, each
  audited and undoable.

### Wall mode

`/console/wall` (or `?wall=1` on the Overview) shows one overview at a
time, dark and read-only, in the guide's wall type (18 px at the least),
turning through the overviews chosen for the screen, with the time it
was last updated and a warning when that is more than two minutes ago.
A screen shows a pairing code; an administrator enters it under Users &
authentication, Wall displays, Pair a display (name, site, overviews,
seconds per overview). The screen then holds a cookie that reads only
its overviews (`GET /api/v1/overviews/<area>`) and nothing else; deleting
or disabling the display signs it out. A session that may change things
is not shown a wall: it is asked to pair a display. A user whose role only
reads may open the wall with their own session.

### Morning summary

Node settings, Morning summary: at "Send at" (local time, the node
settings' time zone) the cluster's leader sends what the Overview says
for the last 24 hours: its green line when all is quiet, else what needs
attention, then the four figures and the first entries of its lists. By
mail (server, user, a credential for the password, sender, recipients)
and by webhook (a JSON POST whose `text` Slack and Mattermost show; a
credential presents a token as its type says). A summary missed by more
than 30 minutes is not sent late. Integrations shows its state and Send
now; `GET /api/v1/summary` shows it as it would go out.

## What is built

| Part | Where | What it does |
| --- | --- | --- |
| Shell | `shell.js`, `shell.css` | navigation by task; search over pages, objects and addresses (Ctrl K); the pending change with its countdown, confirm and roll back; light, dark and the system's; comfortable and compact (kept per browser) |
| Object pattern | `config.js` | every kind's list and detail; the detail's tabs Overview, Configuration, References (pills of what it uses and what uses it), History (its records, with revert); a delete that names what still uses the object and wants its name typed |
| Rule table | `rules.js` | rules by direction and zone pair, in order, with source, destination, service, action, log, hits and a sparkline of recent hits; rules that never matched, disabled ones and ones behind a broader rule are flagged; the destination NAT that leads to a rule is shown; rows are dragged to reorder (one change that numbers the direction's rules ten apart); the policy lookup points at the rule a connection meets |
| Topology | `topology.js`, `topolayout.js` | the graph of `GET /api/v1/topology` (built by `internal/topograph` from the model and what the node observes), laid out in semantic ranks by `topolayout.js` (barycenter order, orthogonal routes in channel lanes, the 60-shape budget, focus, the search path) and drawn by Cytoscape exactly as computed; node tests in `jstest/topolayout.test.cjs`, the screen walk `scripts/ui-topology.mjs` against a console started with `--topology-fixtures` |
| Wizards | `wizards.js` | a port forward (NAT and filter rule, the sources from existing aliases or networks) and a new network segment (VLAN, zone, interface, DHCP, the way out), each step checked, the summary with the plan, applied as one change |
| Table | `table.js`, `datatable.css` | the one table of every list (see Tables) |
| Wizards | `wizards.js` | eight tasks, each one change (see Wizards) |
| Dashboard | `dashboard.js`, `charts.js` | attention strip, charts with baselines and change marks, top lists, layouts by role, tiles per user |
| Integrations | `config.js` | a card per integration: state, last transfer, last error, where its data goes, where to configure it |
| Service catalogue | `config.js` | the built-in service names, read-only |

API the console added: `GET /api/v1/{kind}/{id}/uses`, `GET
/api/v1/history?kind=&id=`, `GET /api/v1/policy-lookup`, `GET
/api/v1/services/catalog`, `GET/PUT/DELETE /api/v1/preferences/{key}`
(per user), `GET /api/v1/{kind}?with=used_by`, and `GET /api/series`
(the node's figures over time, recorded every 30 s and kept 15 days).

## Where each page applies which law

* **Jakob**: the rule table, objects and pending bar follow the consoles
  operators know (zone pairs, pills, commit and confirm).
* **Hick, progressive disclosure**: wizards ask three short steps; the
  detail opens on its form, the rest is a tab away.
* **Miller, chunking**: navigation in nine groups; forms in their groups;
  the rule table in zone pairs.
* **Fitts**: the primary action of a page (New, Apply, Confirm) is the
  large filled button at a fixed place.
* **Tesler**: wizards make the IDs, the references and the change set;
  the policy lookup works out zones from the interfaces.
* **Doherty**: lists and tabs show at once and fill in; the search keeps
  its index for a minute.
* **Nielsen**: the pending change is always visible; a delete names what
  it would break and wants the name; errors say what to do.

## Open

* Custom services and service groups as model kinds (the catalogue is
  built in today).
* The impact of a change counts connections; brokered sessions and
  access grants it would end are not named yet.
* Model pages fetch on every visit; a cache per kind with background
  refresh would make returning instant (M14).
* A heatmap of rule hits; the charts' cursor shared with Replay.

## Glossary

One word for one thing, in the console and the docs; a test
(`jstest/glossary.test.cjs`) fails on the words in the right column, and
the smoke walk fails when two pages or tabs share a name.

| Term | Means | Not |
| --- | --- | --- |
| filter rule (rule) | a rule of the rule table: match and action | policy rule, ACL |
| defaults | the `firewall_policy` object: default action, established, invalid, ICMP, management ports | policy |
| access policy | who may request access to a resource | policy |
| NAT rule | a translation | port mapping |
| object | anything of the model with an id | item, entity |
| alias | a named set of addresses, networks or ports, or filled from outside | group, set |
| user group | a group of users | group |
| zone | a named set of interfaces with a default action | segment |
| IPS signature / signature source | a Suricata rule / a feed of them | IPS rule |
| network services | DHCP, DNS, NTP, router advertisements, relay | services |
| load balancer service | an `lb_service` | service |
| change | one write to the model | edit, update |
| change set | changes prepared together, applied as one | draft, staging |
| change history | applied changes over time | history |
| replay | recorded capture sessions | history |
| apply | make changes live, with the countdown | save, commit, deploy |
| confirm | keep live changes | accept, approve |
| roll back | undo live changes | revert, undo |
| connection | an entry of the connection table | session, state |
| flow | observed traffic between two ends | connection |
| session | a signed-in user or a brokered access | connection |
| node | one Testudo host | device, box, appliance |
| kernel writes | this node's switch that lets Testudo change the kernel | netops writes |
| diagnostics | the kernel's raw state, read-only | running state |

## Tests

* Go tests for every endpoint the console uses (`internal/confapi`).
* `go test ./internal/web` runs the scripts' unit tests with Node
  (`internal/web/jstest`): filter terms, address and port matching, the
  view state in the address, formatting; no table rows written as HTML;
  the glossary.
* `scripts/ui-smoke.mjs`: a Playwright walk over the main paths
  (navigation, search, an object's detail and its references, the rule
  table and the lookup, a wizard to its summary) in light and dark; an
  object list by keyboard only (filter, open beside the list, back,
  reload); a live table under 50 updates a second keeping scroll,
  selection and selected text.
* `scripts/ui-shots.mjs`: every page in light and dark, for reviews
  (`docs/webui-audit.md`).
