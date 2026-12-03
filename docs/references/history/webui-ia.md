---
type: Reference
title: "Web console: one place per thing"
description: "Audit of the console's structure as of commit f1c12bd, for the third round (structure and behaviour, not colours)."
status: deprecated
tags: [moved]
timestamp: "2026-11-23T15:54:20Z"
generated: { by: docs-agent/1, at: 2026-11-23T15:54:20Z }
---

# Web console: one place per thing

Audit of the console's structure as of commit `f1c12bd`, for the third
round (structure and behaviour, not colours). It checks the eleven
findings of the brief, adds what this audit found, and ends with the
daily tasks of a firewall operator compared with FortiGate, PAN-OS and
OPNsense. The concept that answers it is
[webui-concept-3.md](webui-concept-3.md); intel and credentials are in
[intel-import-export.md](../../features/policy/threat-intel-import-export.md).

The rule the round is measured against: every change is applied live, so
each thing has **one place**, and that place shows what it is set to do
and what it is doing. A second view of the same thing is a defect.

## Method

* `internal/web/assets/index.html` (navigation and the live panes) and
  `config.js` (`PANE`, `LABEL`, `buildBars`, `OPENS_ON`) were read for
  the page and tab matrix; every tab below is in one of them.
* The detail panel was measured with a script (`flyout.mjs`, Playwright,
  a zone opened from its list) at 1440, 1100 and 800 px wide, 900 px
  high, scrolled and not. Pictures: `docs/images/audit/flyout-*.png`
  (generated, not committed).
* The model (`internal/model`), the renderer (`internal/fwrender`), the
  intel package, the stages and the storage were read for the reference,
  generated-rule, credential and log inventories; file and line are
  given where a claim depends on them.

## 1. Pages and tabs

Every page is a section of the navigation; its tabs are one per model
kind (`PANE`, `LABEL`) plus extras from `buildBars()`. A section whose
`index.html` pane has content of its own also gets a **Running state**
tab (`config.js:150-154`): seven sections have one.

| Group | Page | Tabs (kind) | Running state shows | Duplicates and collisions |
| --- | --- | --- | --- | --- |
| Monitor | Dashboard | – | – | – |
| | Topology | – | – | – |
| | Flows | – | – | – |
| | Devices | – | – | – |
| | Talkers | – | – | – |
| | Alerts | – | – | – |
| | History | – | past capture sessions, their anomalies and snapshots | **"History"** is also a tab of Changes (change history) and of every object's detail |
| | Health | – | subsystems, **audit log** | the audit log is also Changes → Audit log |
| | Probes | – | – | – |
| | TCPDump | – | – | – |
| Policy & objects | Firewall | Rules (`filter_rule`), Zones (`zone`), Policy (`firewall_policy`) | mode and summary, logged packets (latest 200), rules as loaded with counters, per-rule counters, system nftables | Rules, rules as loaded and per-rule counters are three views of one rule base; **"Policy"** is the baseline here and `access_policy` under Access; **"Rules"** is also used for IPS rules |
| | NAT | NAT rules (`nat_rule`) | NAT rules as loaded, conntrack (live connections) | NAT rules twice; the connection table is a Monitor question, not a NAT tab |
| | Objects | Aliases (`alias`) | – | – |
| | IPS & early drop | IPS (`ips_policy`), IPS rules (`ips_rule_source`), Applications (`app_rule`), Early drop (`xdp_filter`) | – | "IPS rules" are rule *sources* (signature feeds), not rules |
| Threat intel & services | Intelligence | Intelligence (`intel_source`), catalogue and lookup inside | – | – |
| | Service catalogue | Built in | – | **"Services"** means three things (this, LB services, DHCP & DNS) |
| Network | Interfaces | Configuration (`interface`), Bonds, Bridges, VLANs, PPPoE, DHCPv6 | kernel interfaces with counters | the interface list twice: model and kernel |
| | Routing | Static routes, Gateways, Policy routes, BGP, OSPF, VRFs, Path policies | kernel routing table | static routes appear in both |
| | DHCP & DNS | Overview, Leases, DHCP, Router advertisements, DNS resolver, DNS records, NTP, DHCP relay | – | the pane's own label is "Services" (`aria-label`) |
| | WiFi | – | radios and link quality | – |
| VPN & fabric | VPN & fabric | Tunnels (`wg_tunnel`), Peers (`wg_peer`), IPsec (`ipsec_tunnel`), Fabric | WireGuard stats, devices and peers, IPsec tunnels | tunnels, peers and IPsec each twice |
| Load balancing & ingress | Load balancer | Services (`lb_service`), Routers, Pools, Middlewares | – | "Services" |
| | Certificates | Certificates | – | – |
| Identity & access | Users & sign-in | Users, Groups, Roles, API tokens, Identity provider, LDAP / AD, RADIUS, TACACS+, SAML, RADIUS accounting | – | Users also appear as a card on Settings; **"Groups"** are user groups, and the round adds host and service groups |
| | Access | Resources, Policies (`access_policy`), Grants | summary, request form, grants, resources and policies, brokers, SSH CA, access log | resources, policies and grants each twice; "Policies" |
| | Guests | Captive portals, Vouchers | – | – |
| Integrations | Integrations | Overview, Log export (`log_export`), SNMP, SNMP users | – | log export is also a card on Settings |
| System | Cluster & HA | Overview, Flows across sites, Sites, Nodes, HA pairs, Rollout, Fence devices | – | – |
| | Changes | Change sets, History, Audit log | – | "History", "Audit log" |
| | Settings | Node settings | this node (write gate, IPFIX), log export, baseline maintenance, my account, users | log export and users repeat other pages |

Count: 30 pages, 66 tabs, **7 Running state tabs**, 14 tabs or cards
that repeat another view, 6 names used for two or more things
(Policy/Policies, Rules, Services, History, Audit log, Groups).

### Findings 1–3 of the brief, checked

| # | Finding | Holds? | Evidence |
| --- | --- | --- | --- |
| 1 | Duplicate and parallel tabs | Yes, in 7 sections | table above; `config.js:150` adds Running state whenever the pane has children |
| 2 | Rules made by other objects only in the kernel view | Yes | the rule table (`rules.js`) lists `filter_rule` objects only; the baseline, grants, service openings, listeners, portal and IPS rules exist only in "rules as loaded" (see §3) |
| 3 | Name collisions | Yes, and two more | Policy/Policies, Services, Rules from the brief; History and Audit log found here; Groups arrives with this round |

## 2. The detail panel

`.pd.open` (`table.css:120-138`) makes the page a two-column grid: list
left, panel right, `position: sticky` below the top bar.

| Width | Panel top | Panel bottom | List | Behaviour |
| --- | --- | --- | --- | --- |
| 1440 | 167 px (below tabs, title and filter) | 909 px, 9 px past a 900 px viewport | squeezed from 1172 to 632 px; columns cut ("Change…") | moves with the list until it sticks |
| 1100 | 424 px, **under** the list | 1149 px | full width | the panel is a second block below the list |
| 800 | 424 px, under the list | 1149 px | full width | same; the form scrolls with the page |

Finding 4 of the brief holds. More from the measurement:

* The panel's actions (Apply, Add to change set, Delete) are at the end
  of the form and scroll away with it.
* Escape does not close the panel; focus stays in the list; the open
  object is in the URL (`?open=`), which is right.
* The rule table (`rules.js`) has its own panel with the same CSS, so
  the two cannot drift today, but neither is a sheet.
* Wizards do not use the panel at all: they open as a modal over the
  page (`wizards.js:26`, `.palette-backdrop`).

## 3. What decides traffic but is not in the rule table

The rule table lists `filter_rule` objects. Everything else below is
rendered into the same table `inet testudo` by `internal/fwrender`
(`render.go`) and is visible only in the read-only "rules as loaded".
Order inside a chain (`assembleBody`, 542-635): ct timeouts, SYN proxy,
offload, stateful, loopback, guards, SYN-flood, rest of the baseline,
`ct status dnat accept`, **filter rules**, zone tail, zone defaults, drop
log. In `input`, service openings, IPsec, DHCPv6 client, portal, HA and
fabric come before the filter rules (`Build`, 253-297); in `forward`,
access policies and grants come after them.

| Source | Where | Kernel comment | Owner traceable |
| --- | --- | --- | --- |
| Firewall policy: established/related, invalid | stateful, input and forward (457-462) | none | no |
| Firewall policy: loopback, ICMP, always-open TCP/UDP (plus 22, the console port and a member's cluster ports, `engine/firewall.go:53-70`) | input baseline (463-474) | none | no |
| Firewall policy: SYN-flood guard, timeouts, offload | input; `ct timeout` objects; flowtable | none or object name | no |
| Firewall policy: default deny, log drops | chain policy; `t:drop:<chain>` | prefix | chain only |
| Zone: anti-spoof, intra-zone, default action | guards and tail (298-311) | set `z_<name>_<id6>` | by set name |
| DNAT pass-through | forward | none | no |
| Access policies and grants | forward, after the rules (1281-1395) | `<uuid>` | id, kind not stated |
| Network services: DHCP, DHCPv6, DNS, NTP, SNMP, relay, ND, DHCP failover | input, first (`serviceInput` 347-432) | `service: dns` … | type only; objects merged |
| DHCPv6 client | input | `dhcpv6 client` | no |
| IPsec IKE/ESP | input, first | `ipsec: <name>` | by name |
| HA: VRRP, state sync | input | `ha: vrrp`, `ha: state sync` | no |
| Fabric tunnels, BGP, BFD | input | `fabric: …` | no |
| Captive portal | input, forward guards, prerouting redirect | `portal: <name>` | by name |
| Load balancer, kernel mode | prerouting DNAT map | `<uuid>` | id |
| NAT rules | prerouting, postrouting | `<uuid>` | yes |
| IPS | chain `ips`, forward priority +10 | none | no |
| Early drop (XDP) | BPF on the driver, not nftables | – | – |

Defects found on the way:

* **WireGuard listen ports are never opened.** Tunnel devices join their
  zone (`render.go:213`), but no input rule admits the tunnel's UDP port;
  under default-deny a remote-access tunnel needs a hand-made rule.
* **`nat_rule.interface` is ignored**: the NAT renderer matches the zone
  only (`render.go:1123-1150`), so the field changes nothing.
* The LB proxy mode renders nothing; it only proposes a rule
  (`lbrender/hints.go:99`) which, when created, has no owner.
* `FilterRule.Owner` is set only by the legacy import
  (`confimport/legacy.go:270`); wizards set no owner or label.

## 4. References

`Ref[T]` (`internal/model/meta.go:88-113`) is stored as the target's
UUID; 62 fields in 33 of the 62 kinds use it (39 single, 23 lists). They
are what `/uses`, `/used-by` and `?with=used_by` see (reflection,
`reflect.go:47-82`), and they block deletion (`ReferencedError`,
`confstore/state.go:386-391`, HTTP 409). Finding 9 of the brief holds.
What they do not see:

| Pointer by string | Fields | Checked against an object? |
| --- | --- | --- |
| Interface by device name (`validate:"ifname"`) | 23: `interface.device`, `wg_tunnel.device`, `ipsec_tunnel.device` (define a device); `bond.members/primary`, `bridge.ports`, `vlan.parent`, `pppoe.parent`, `ha_pair.sync_interface`, `ha_pair.instances[].interface`, `dhcp_scope.interface`, `router_advert.interface`, `dns_resolver.interfaces`, `ntp_service.interfaces`, `dhcp_relay.interfaces`, `dhcpv6_client.interface`, `dhcpv6_client.delegate[].interface`, `snmp_agent.interfaces`, `xdp_filter.interfaces` (point at one) | no (`confstore/checks.go`, `svcchecks.go`) |
| Gateway group by name | `gateway.group`, `route.gateway_group`, `policy_route.gateway_group` | members exist |
| Fabric colour | `fabric.colors`, `cluster_node.uplinks[].color`, `path_policy.prefer` | `prefer` only |
| Routing table number | `vrf.table`, `policy_route.table`, `path_policy.table` | no |
| Secret-store entry | `wg_tunnel.key_ref`, `wg_peer.preshared_ref`, `certificate.key_ref`, `oidc_provider.client_secret_ref` | no |
| Users and groups inside alias entries | `alias.entries` of type `identity` (`group:<name>`) | at run time (`lanid/alias.go:43`) |
| Intel source inside alias entries | `alias.entries` of type `intel` (`source:<name>`) | syntax only |
| Inline addresses and ports | `filter_rule.source_nets`, `destination_nets`, `ports`; `nat_rule.source_nets`, `destination`, `port`, `translate_to`, `translate_port`; `app_rule.*_nets`; `xdp_filter.tcp_ports`, `udp_ports` | syntax only |

* There is an `interface` kind (node scope, `entities.go:142`), but NICs
  are not discovered into the model and cannot be adopted;
  `netops.ListIfaces` has no API route. `ifstage.Missing()` (names the
  model uses that the node lacks) has no caller.
* Relations by address (a DNS record or a static lease inside an
  interface's subnet, a route whose next hop is on it) are not computed
  anywhere.
* The generator emits `x-ref` for the 62 refs; `ifname` fields carry only
  `x-rule: ifname` (`schema.go:248-259`), so no client can tell that
  they point at something.
* There is no role on a reference: the References tab shows field paths
  (`source[1]`), not "listens on" or "routes via".

Hosts and services (finding 10): `alias` has types `host network port
url_table geoip identity intel` with free-text `entries` (64 chars each);
no FQDN, no protocol on a port, nothing that binds a port to a server.
The service catalogue is a Go map of 53 `{proto, port} → name` entries
(`internal/services/services.go:19-74`), read-only, usable for display
only.

## 4. References

<!-- filled from the model audit -->

## 5. Wizards

| Wizard | Starts from | Prefilled from context |
| --- | --- | --- |
| Port forward | the Wizards button in the context bar (`#ctx-wizards`) only | no |
| Publish a web service | same | no |
| Load balancing | same | no |
| Internet access for a zone | same | no |
| Site-to-site VPN | same | no |
| Remote access VPN | same | no |
| Threat protection | same | no |
| New network segment | same | no |

Finding 11 of the brief holds for the entry points; the list has grown to
the eight above since the brief was written (round two built six). None
is offered on a list's New button, in an empty state or on a row. The
live-row actions of round two (capture, add to alias, block) are the
only context entry: Block drafts a rule in the rule table
(`draftRuleWith`), which is the pattern this round generalises. Wizards
run in a modal, not in the panel, and cannot be continued as an edit.

## 6. Logs

Finding 7 holds, and the gaps are larger than the brief says. Paths are
under the storage directory (`/var/lib/testudo` with systemd).

| Source | Where it goes today | Kept | In the console |
| --- | --- | --- | --- |
| Logged packets (NFLOG group 7, 96 bytes, prefix `t:<rule uuid>` / `t:drop:<chain>`) | memory (`engine/fwlog.go:22`), bus event `firewall_log`, log export | **200 in memory**, nothing on disk | Firewall → Running state, 50 rows |
| Alerts (`anomalies`) | SQLite | **no retention** | Alerts (current session) |
| Incidents | SQLite and JSON bundles in `incidents/` | 200 per session; bundle files never deleted | Alerts, History |
| Audit (`audit_log`: helper ops, logins, user changes, applies) | SQLite | **unbounded**: `CapAuditLog` exists, nothing calls it; not hash-chained | Health → Audit log (100), Changes → Audit log (300) |
| Access events (PAM) | SQLite, hash-chained per member, merged over the cluster | no retention | Access → Running state |
| Configuration log, change sets | `config/config.log`, hash-chained, verified hourly | until compacted by hand | Changes |
| Suricata | `ips/eve.json` (rotated at 64 MiB), console in `ips/suricata.log` or journald | one rotation | alerts become anomalies (1 per SID and source per 10 min); nothing else shown |
| Traefik | `proxy/traefik.log`, `proxy/access.log` (JSON) | **no rotation** | access log tailed for flow attribution, 5 min in memory |
| keepalived, conntrackd | `ha/<name>.log` | no rotation | no |
| strongSwan | `ipsec/charon.log`, `ipsec/charon.out` | no rotation | no |
| Kea, Unbound, chrony, radvd, dnsmasq relay, snmpd | `services/<name>.log` | no rotation | leases only |
| FRR | syslog (journald) | journald | no |
| dhclient, dhcpcd, pppd | journald (their units) | journald | no |
| Engine, privileged helper | stderr → journald; `log.Printf`, JSON with `--log-json` | journald | no |
| Raft | **discarded** (`cluster/node.go:182`) | – | no |
| WireGuard | no log; handshake samples in `wireguard_samples` | unbounded | VPN → Running state |

* `log_export` (`internal/logexport`) sends five categories (firewall,
  alerts, audit, access, config) as RFC 5424, CEF or JSON over UDP, TCP
  or TLS, from a 4096-entry queue that drops the oldest. Suricata
  records other than alerts, daemon logs, the proxy's access log and the
  engine's own lines are not exported.
* Per-rule logging has no rate limit of its own: a rule's `rate_limit`
  limits the rule, not its log (`render.go:955-962`); only drop logging
  has `limit rate 10/second`.
* Unbounded tables besides the audit log: anomalies, access_events,
  snapshots, firewall_rule_samples, neighbours, conntrack_samples,
  wireguard_samples, sessions, devices. No database size check, no
  VACUUM.
* There is no search over any of it, no time range beyond the capture
  session, and no "show logs" from a rule or object.

## 7. Daily tasks

How the operator's daily questions are answered elsewhere, here today,
and in the target of [webui-concept-3.md](webui-concept-3.md). Clicks
count from any page; the search (Ctrl K) counts as one.

| Task | FortiGate | PAN-OS | OPNsense | Testudo today | Target (clicks) |
| --- | --- | --- | --- | --- | --- |
| What was blocked or allowed, by which rule? | Log & Report → Forward Traffic, policy ID links to the policy; policy list shows hits | Monitor → Traffic, rule column; rule usage on each rule | Firewall → Log Files → Live View, rule label links to the rule | Firewall → Running state: last 200 logged packets, in memory; no history, no filter by time | Logs → Traffic, rule pill both ways; rule row "Show logs" (1–2) |
| Why can't host A reach B? | Policy Lookup; `diagnose debug flow` on the CLI | Test Policy Match; `test security-policy-match` | none in the UI; packet capture | rule table "Which rule?" (policy only); TCPDump page | Diagnose connectivity: policy, route, NAT, IPS, intel, DNS filter, recent log records, capture (1) |
| What changed and who did it? | Config revisions with diff; system event log | Config log, commit diff | System → Configuration → History, diff | Changes → Change sets / History / Audit log; change markers on the dashboard charts | the same, plus markers on every time axis and log records linking to the change set (1–2) |
| Is the box healthy? | Dashboard widgets, HA status, FortiGuard licences | Dashboard: resources, HA, licences; system log | Dashboard widgets, service status | Dashboard tiles, Health subsystems, Cluster & HA | Health: interfaces, CPU, memory, conntrack, HA, daemons, feeds, certificates; status bar on every page (0–1) |
| What is on my network? | Asset identity list, FortiView sources | ACC, User-ID | ARP table, DHCP leases, Insight | Devices, Talkers, Topology; identities on Devices | Devices with identity, zone, applications; "Save as host" (1) |
| Show and kill a connection | FortiView Sessions, end session | `show session`, `clear session` (CLI) | Diagnostics → States, kill | NAT → Running state (conntrack), no kill | Monitor → Connections, kill on the row (1–2) |
| Routing table, neighbours, leases | Monitor → Routing; ARP list; DHCP monitor | Network → Virtual Routers → runtime | Diagnostics → Routes, ARP; DHCP leases | Routing → Running state; neighbours on Interfaces; DHCP & DNS → Leases | Monitor → Routes, Neighbours, Leases as pages (1) |
| VPN status | IPsec monitor, dashboard widget | Network → IPSec Tunnels, GlobalProtect gateways | VPN → status pages | VPN & fabric → Running state | the tunnel and peer rows show it (1) |
| Allow a new server in | address object, VIP, policy | address, NAT and security rule | alias, port forward with linked rule | Wizards button → Port forward or Publish; "Add rule here" in the rule table | "Publish this server" on its device or flow row, prefilled (1) |
| Is a threat feed working? | External connectors, status per feed | External dynamic lists, "test source URL" | Aliases with URL tables, alias diagnostics | Intelligence list; status only in `/api/v1/runtime` | source row: last fetch, records, errors, trend; Test on the credential (1) |
| Which certificate expires? | System → Certificates | Device → Certificates | System → Trust | Certificates | attention strip and Health; Certificates (0–1) |

Two conventions all three share and Testudo lacks: **objects first**
(addresses, groups, services, schedules edited in one place and only
referenced by rules) and **one traffic log tied to the rule base**.

## 8. Round 4: where things live and what comes first

Audit of 2026-11-22 for the brief "firewall-first navigation, area
dashboards, consolidated network services, useful data from the first
start, discovery to hosts, feedback". Feedback has its own audit:
[webui-feedback.md](webui-feedback.md). The concept is
[webui-concept-4.md](webui-concept-4.md).

### 8.1 The sidebar today

| Group | Entries | Count |
| --- | --- | --- |
| Monitor | Dashboard, Logs, Connections, Devices, Flows, Talkers, Alerts, Topology, Routes, Neighbours, Probes, Captures, Replay | 13 |
| Policy | Firewall, NAT, Access, Threat protection, Guest access | 5 |
| Objects | Hosts, Services, Intelligence, Credentials | 4 |
| Network | Interfaces, Routing, Network services, Wireless, VPN, Load balancer, Certificates | 7 |
| Identity | Users & sign-in (eleven kinds as tabs) | 1 |
| System | Health, Changes, Cluster & HA, Integrations, Diagnostics, Settings | 6 |

36 entries in 6 groups. On a 900 px high screen the Policy group starts
below the fold (Monitor alone is 13 rows plus its label).

### 8.2 The brief's findings, checked against the code

| # | Finding | Holds? | Evidence |
| --- | --- | --- | --- |
| 1 | Monitor first, 13 entries mixing firewall, network and diagnostics | yes | `index.html` nav, table above |
| 2 | Overlaps: Routes/Routing, Connections/Flows/Talkers, Alerts/Logs/Threat protection, Aliases next to Hosts | yes; Aliases now open as a tab of Hosts (`PANE.alias = 'objects'`) | `config.js` `PANE` |
| 3 | Identity: one entry hiding eleven kinds; Routing seven kinds; Network services six | yes (Routing: route, gateway, policy_route, bgp_neighbor, ospf_area, vrf, path_policy) | `PANE` |
| 4 | Certificates under Network, Credentials under Objects, diagnostics in Monitor, VPN's tab id `wireguard` | yes | `index.html`, `OPENS_ON.wireguard` |
| 5 | `ENFORCED` is hard-coded and wrong | yes: it lacks `host`, `host_group`, `service`, `service_group`, `vlan`, `bond`, `bridge`, `pppoe`, `dhcpv6_client`, `dhcp_relay`, `policy_set`, `policy_set_instance`, `snmp_agent`, `snmp_user`, `log_export`, `node_settings`; each of them shows "Stored, versioned and audited; not applied to the running system yet." although `fwrender`, `ifstage` or `svcstage` render it | `config.js:123`, `config.js:772` |
| 6 | nmap scan from a text field, toasts only, no progress, cancel or history | yes; the request blocks for up to 5 minutes (`internal/web/connect.go:79`) | [feedback audit](webui-feedback.md#what-the-operator-sees-by-situation) |
| 7 | "Save as host" keeps only the address and names it `host-10-1-2-3` | yes (`app.js` `addToAlias`, slug `'host-' + addr`); hostname, MAC, vendor, type, OS hint, ports and services are dropped although `discovery.Device` has all of them | `internal/discovery/devices.go:18` |
| 8 | Discovery outside `/api/v1` | yes: `/api/device/scan`, `/api/device/nmap-scan`; 35 routes in all still live outside `/api/v1` | `internal/web/web.go` |
| 9 | ~110 toasts, errors disappear | 107 calls, 62 errors; 3.5 s and 6 s | feedback audit |
| 10 | native `confirm()` | 10 calls | feedback audit |
| 11 | ad-hoc loading | one skeleton, five texts | feedback audit |
| 12 | free-form empty states | 72 strings | feedback audit |
| 13 | every write ends in a countdown | yes: `confapply.DefaultWindow` applies to every commit | `internal/confapply/engine.go:64` |
| 14 | Sankey lost | was true; fixed in `1b5271a` (it leads Flows, draws without the capture, falls back to the connection table). Still to do: its place in a Traffic overview and the zone/service/destination columns from server-side direction | `app.js` `renderFlowsSankey` |
| 15 | network services spread out | yes: `dhcp_scope`, `dhcp_relay`, `router_advert`, `dns_resolver`, `dns_record`, `ntp_service` are tabs of one page; DHCPv6 client sits under Interfaces | `PANE` |
| 16 | no client DNS/NTP for the appliance itself | yes: `node_settings` has thresholds, flow export, Sentry, Guacamole, MaxMind; nothing for the node's own resolver or time | `model/entities.go` `NodeSettings` |
| 17 | fresh install starts empty | yes: only roles are seeded (`seedRoles`); the catalogue has 25 entries | `internal/intel/catalog.go` |

New, found while checking:

* **The keyless URLhaus exports are gone.** abuse.ch answers HTTP 410 to
  the URLhaus text and CSV exports without an Auth-Key (reported since
  mid-2025, e.g. [opnsense/core#11078](https://github.com/opnsense/core/issues/11078)).
  The catalogue's `urlhaus-domains` and `urlhaus-urls` cannot work
  without a key and must become keyed entries.
* **The service catalogue is 60-odd ports** in a Go map
  (`internal/services/services.go`); flows to port 443 of some hosts are
  named `rpc-dynamic` because the higher end's port is looked up as well.
* **35 console routes live outside `/api/v1`** (snapshot, live stream,
  capture, tcpdump, conntrack flush, PAM, device scans). The TUI and CLI
  cannot share them cleanly.

### 8.3 Task inventory

Frequency: **D** daily, **W** weekly, **R** rare. Audience: **S**
security, **N** network, **A** administration. Clicks are counted from
any page; the search (Ctrl K) counts as one.

| # | Task | Freq | Who | Today: path | Clicks |
| --- | --- | --- | --- | --- | --- |
| 1 | What was blocked in the last hour? | D | S | Monitor → Logs (last 200 logged packets, memory only) | 1 |
| 2 | Which rule dropped A → B? | D | S | Policy → Firewall → "Which rule?" | 2 |
| 3 | Block an attacking address | D | S | its row on Logs, Flows or Devices → ⋮ → Block | 2–3 |
| 4 | Who uses the bandwidth? | D | N | Monitor → Talkers, or Flows | 1 |
| 5 | Is the VPN up? | D | N | Network → VPN | 1 |
| 6 | Is the box healthy? | D | A | Dashboard, System → Health | 1 |
| 7 | Publish a server (port forward) | W | S N | Wizards → Port forward, or Policy → NAT → New | 2 |
| 8 | Add a host or a host group | W | S | Objects → Hosts → New | 2 |
| 9 | Define a custom service | W | S | Objects → Services → New | 2 |
| 10 | End a stuck connection | W | N | Monitor → Connections → End | 2 |
| 11 | Does a threat feed update? | W | S | Objects → Intelligence, State column | 1 |
| 12 | Make a discovered device a host | W | N S | Monitor → Devices → ⋮ → Save as host (address only) | 3 |
| 13 | Add a peer for a remote user | W | N | Network → VPN → Peers → New | 3 |
| 14 | Why does traffic leave by the wrong link? | W | N | Monitor → Routes (kernel) or Network → Routing; two places | 1–2 |
| 15 | Who changed what, and undo it | W | A | System → Changes | 1 |
| 16 | Temporary access for a contractor | W | S | Policy → Access | 1–2 |
| 17 | Add a DNS record | W | N | Network → Network services → DNS records → New | 3 |
| 18 | Serve DHCP on a new segment | R | N | Network → Interfaces → VLANs → New, then Network services → DHCP → New | 6 |
| 19 | Turn on intrusion prevention | R | S | Policy → Threat protection → IPS policy | 2 |
| 20 | Set the firewall's own DNS servers and time sources | R | A | nowhere | — |

### 8.4 How the established consoles divide it

| Area | FortiGate | PAN-OS | OPNsense | What Testudo takes |
| --- | --- | --- | --- | --- |
| Start | Dashboard (widgets per area, FortiView) | Dashboard, ACC | Dashboard | a summary that links into area overviews |
| Rules | Policy & Objects (policies, addresses, services, schedules, VIPs) | Policies; Objects separate | Firewall (rules, NAT, aliases) | Policy first; Objects next to it |
| Threats | Security Profiles | Objects → Security Profiles, Policies | Services → Intrusion Detection | one "Threat prevention" page under Policy |
| Logs | Log & Report | Monitor | Firewall → Log files; Reporting | one Logs page; Sessions and Traffic beside it |
| Network | Network (interfaces, DNS, routing, SD-WAN) | Network (interfaces, zones, routers, DHCP, DNS proxy) | Interfaces; Services (DHCP, DNS, NTP) | Network with one page per service |
| VPN | VPN | Network → IPSec, GlobalProtect | VPN | under Network |
| Users | User & Authentication | Device → Authentication; User-ID | System → Access | its own group |
| System | System (admins, HA, certificates, settings, firmware) | Device | System | one System group |

Known pain points to avoid: FortiGate's split of "Policy & Objects" and
"Security Profiles" makes one rule's threat settings two places away;
PAN-OS's Device/Network split hides DNS and NTP for the box itself under
Device → Setup → Services; OPNsense spreads one service over
Services, Interfaces and Firewall pages.

### 8.5 Tree test on paper

For each task: where an experienced firewall administrator looks first,
whether today's sidebar puts it there, and where the target puts it
(target: [webui-concept-4.md §1](webui-concept-4.md#1-firewall-first-navigation)).

| # | First guess | Today right? | Target | Clicks |
| --- | --- | --- | --- | --- |
| 1 | Logs | yes, but memory-only and the threats are under Alerts | Logs & monitoring → Logs, category Traffic, action blocked | 1 |
| 2 | Firewall rules, or the log record | partly: the log record does not name the rule everywhere | Policy → Firewall rules → "Which rule?"; the log record's rule link | 1–2 |
| 3 | the log or session row | yes | row action Block on Logs, Sessions, Traffic, Devices | 1–2 |
| 4 | Traffic / FortiView-like page | no: Flows, Talkers and Dashboard compete | Logs & monitoring → Traffic | 1 |
| 5 | VPN | yes | Network → VPN, Overview | 1 |
| 6 | Dashboard | yes | Dashboard; System → Health | 1 |
| 7 | NAT, or a port-forward wizard | yes | Policy → NAT → New ▾ Port forward | 2 |
| 8 | Objects / Addresses | yes | Objects → Hosts & groups → New | 2 |
| 9 | Objects / Services | yes | Objects → Services & groups → New | 2 |
| 10 | Sessions | no: "Connections" under Monitor | Logs & monitoring → Sessions → End | 1–2 |
| 11 | Threat prevention, or the feed list | no: Intelligence is under Objects, threat settings under Policy | Objects → Dynamic lists & intelligence (state per source); Threat prevention overview links to it | 1 |
| 12 | Devices | yes, but the result loses everything but the address | Inventory → Devices → Convert to host | 2 |
| 13 | VPN | yes | Network → VPN → Peers → New | 2 |
| 14 | Routing | no: two "route" entries | Network → Routing (kernel table as a view) | 1–2 |
| 15 | System / Changes | yes | System → Changes | 1 |
| 16 | Users, or Access | no: Access sits between NAT and Threat protection without saying it is about people | Policy → Zero-trust access | 1–2 |
| 17 | DNS | no: "Network services" | Network → DNS → Records → New | 2 |
| 18 | Interfaces, then DHCP | no: two pages, six clicks | Network → DHCP → New, or Network → Interfaces → the VLAN → "Enable DHCP here" | 1–2 |
| 19 | Threat prevention / Security profiles | yes | Policy → Threat prevention → IPS | 1–2 |
| 20 | System settings | no: does not exist | System → Settings → Name resolution & time | 2 |

Clicks count to the page where the task is done (a New button or a row
action on that page is the task itself). Today 11 of 20 first guesses are
right; the target gets all 20 right in at most two clicks from the
sidebar. The Playwright tree test in round 4 checks this.
