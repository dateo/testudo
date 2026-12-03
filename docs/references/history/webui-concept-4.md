---
type: Reference
title: "Web console, round 4: firewall first, an overview per area, answers that stay"
description: "Audits: webui-ia.md §8 (navigation, tasks, tree test) and webui-feedback.md (toasts, dialogs, loading, empty states)."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T17:42:09Z"
generated: { by: docs-agent/1, at: 2026-11-22T17:42:09Z }
---

# Web console, round 4: firewall first, an overview per area, answers that stay

Status: accepted 2026-11-22: the structure as proposed, confirmation by
rendered output (ADR 0017 option A), every keyless source enabled and
kept locally (ADR 0016), round 3's remaining work merged into §7.

Audits: [webui-ia.md §8](webui-ia.md#8-round-4-where-things-live-and-what-comes-first)
(navigation, tasks, tree test) and [webui-feedback.md](webui-feedback.md)
(toasts, dialogs, loading, empty states). Decisions: ADRs 0012–0017.

Testudo is a firewall first. The sidebar, the defaults and the shortest
paths follow that order: protect and control, then observe, then run the
network, then administer the box.

## 1. Firewall-first navigation

### 1.1 The sidebar

Dashboard on its own line at the top (with pinned and recent pages under
it), then seven groups. No group has more than seven entries or fewer
than two; every entry is a page with its own Overview tab first (§4).

| Group | Entry (order = frequency) | Tabs (Overview first, then work) | Was |
| --- | --- | --- | --- |
| — | **Dashboard** | summary tiles linking into each overview; attention strip; pinned charts | Monitor → Dashboard |
| **Policy** | Firewall rules | Overview · Rules · Zones · Zone matrix · Policy sets · Defaults | Policy → Firewall |
| | NAT | Overview · Rules · Port forwards (filtered view) | Policy → NAT |
| | Threat prevention | Overview · IPS · Intel blocking · Applications · Early drop · Signature sources | Policy → Threat protection |
| | Zero-trust access | Overview · Grants · Resources · Policies | Policy → Access |
| | Guest access | Overview · Portals · Vouchers | Policy → Guest access |
| **Objects** | Hosts & groups | Hosts · Host groups | Objects → Hosts (Aliases tab) |
| | Services & groups | Services · Service groups · Built-in | Objects → Services |
| | Dynamic lists | Intelligence sources · Geo · Identity · URL tables · legacy aliases | Objects → Intelligence; Aliases |
| | Schedules | Schedules (new kind `schedule`: named time windows a rule can name) | — |
| **Logs & monitoring** | Logs | Traffic · Threats · Alerts · System · Audit (one viewer, categories) | Monitor → Logs, Alerts |
| | Sessions | Overview · Sessions (kill on the row) | Monitor → Connections |
| | Traffic | Overview (Sankey first) · Flows · Top talkers | Monitor → Flows, Talkers |
| | Replay | Sessions · Timeline | Monitor → Replay |
| **Network** | Interfaces | Overview · Interfaces · VLANs · Bonds · Bridges · PPPoE · Wireless · DHCPv6 client | Network → Interfaces, Wireless |
| | Routing | Overview · Static · Gateways · Policy routes · BGP · OSPF · VRFs · Kernel table · Neighbours | Network → Routing; Monitor → Routes, Neighbours |
| | VPN | Overview · WireGuard tunnels · Peers · IPsec · Fabric | Network → VPN (id `wireguard` becomes `vpn`) |
| | DHCP | Overview · Scopes · Static leases · DHCPv6 · Router advertisements · Relays · Leases | Network services |
| | DNS | Overview · Resolver · Records · Filtering · Forwarding · Query log | Network services |
| | NTP | Overview · Service · Sources · Clients | Network services |
| | Load balancing | Overview · Services · Routers · Pools · Middlewares | Network → Load balancer |
| **Inventory** | Devices | Overview · Devices · Scans · Schedules | Monitor → Devices |
| | Topology | Map · Neighbours by LLDP | Monitor → Topology |
| **Users & authentication** | Users & groups | Users · Groups | Identity tab |
| | Authentication sources | OIDC · SAML · LDAP / AD · RADIUS · TACACS+ | Identity tabs |
| | Accounting | RADIUS accounting · Users on the network | Identity tab; Devices |
| | Administrators | Roles · API tokens | Identity tabs |
| **System** | Health | Overview · Subsystems · Data sources | System → Health |
| | Changes | Drafts & change sets · History · Audit log | System → Changes |
| | Cluster & HA | Status · Sites · Nodes · HA pairs · Rollout · Fence devices | System → Cluster & HA |
| | Certificates & credentials | Certificates · Credentials · Local authority | Network → Certificates; Objects → Credentials |
| | Integrations | Log export · SNMP · Guacamole · Sentry | System → Integrations |
| | Diagnostics | Diagnose connectivity · Probes · Captures · Kernel firewall · Kernel NAT | System → Diagnostics; Monitor → Probes, Captures |
| | Settings | Node settings · Name resolution & time · Data & first run · Backups & updates · This node | System → Settings |

Counts: Policy 5, Objects 4, Logs & monitoring 4, Network 7, Inventory 2,
Users & authentication 4, System 7. 33 entries (was 36) in 7 groups plus
the Dashboard.

**Why each move.**

* *Policy before everything else*: the product stance; it was below the
  fold.
* *Monitor split in three*: Logs, Sessions, Traffic and Replay are
  monitoring (Logs & monitoring); Devices and Topology are inventory, kept
  as their own group because visibility is the project's origin; Probes,
  Captures, kernel routes and neighbours are diagnostics or views of a
  page that already exists (Routing).
* *Connections → Sessions*: the word every firewall uses; "connection"
  stays in the help text.
* *Flows + Talkers → Traffic*: three views of one thing become one page
  with views; the Sankey leads its Overview.
* *Alerts → Logs*: an alert is a log record with a severity; "Threats" is
  a category of the same viewer. Threat prevention keeps the settings.
* *Aliases out of the Hosts page*: what is left of aliases (URL tables,
  geo, identity) are dynamic lists, beside the intelligence that feeds
  them.
* *Credentials and Certificates together under System*: both are secrets
  the box keeps for itself and both expire.
* *Identity split*: eleven kinds behind one entry become four entries by
  question (who, signs in how, seen where, administers what).
* *Network services → DHCP, DNS, NTP*: one page per service (§5).
* *VPN id*: the hash becomes `#/vpn`; `#/wireguard` redirects.

**Old links keep working.** A redirect table maps every old hash to its
new place (`#/live/flows` → `#/traffic/flows`, `#/live/talkers` →
`#/traffic/talkers`, `#/live/nat` → `#/sessions`, `#/live/routes` →
`#/routes/kernel`, `#/services-overview` → `#/dhcp`, `#/wireguard` →
`#/vpn`, every kind's plural stays as it is). A Playwright test opens each
old hash and checks where it lands.

### 1.2 Prioritisation and speed

* **Order inside a group by frequency** (the task inventory), not by
  alphabet or by when it was built.
* **Badges only with meaning**: header — draft and pending changes;
  Logs — unacknowledged CRITICAL alerts; Dynamic lists — failing sources;
  Cluster & HA — degraded; Health — failed subsystems; Certificates &
  credentials — expiring within 14 days. Numbers only where the number is
  the message (alerts); a dot otherwise. No decorative counts.
* **Collapsible groups** remembered per user (server-side, in the user's
  preferences, so they follow the user across browsers); a **collapsed
  rail** with icons and tooltips below 1100 px or on demand.
* **Pinned and recent** at the top: up to five pins, the last five pages
  visited, per user.
* **Two clicks**: every task of the inventory is reached in at most two
  clicks from the sidebar (tree test, §8).
* **Command palette** (Ctrl K) lists every page, every tab, every object
  and every action, including "Create rule", "Port forward", "Scan
  network", "Diagnose connectivity", "Enable DHCP on …".
* **Sub-tab memory**: each page reopens on the tab it was left on (per
  user, per page); the Overview is the default only on the first visit.
* **Role-aware**: an entry is hidden only when the role cannot read
  anything on it; otherwise it shows read-only, with the reason in a
  banner ("read-only: your role has firewall:read").

### 1.3 Enforcement comes from the server

`ENFORCED` goes. The engine says, per kind and per object, whether it is
**applied**, **pending** (in a change waiting for confirmation),
**failed** (with the stage and its message), **not applicable on this
node** (scoped elsewhere, or its subsystem not installed) or **stored
only** (no stage consumes it yet). [ADR 0013](../../decisions/0013-enforcement-status.md).
The banner "not applied to the running system yet" appears only for
*stored only*, and a test fails if any registered kind is neither
consumed by a stage nor listed as stored-only.

## 2. From discovery to hosts

[ADR 0012](../../decisions/0012-discovery-jobs.md) moves discovery to `/api/v1` and
makes every long task a job.

### 2.1 Scans as jobs

```
Inventory › Devices › Scans                                   [ New scan ]
┌───────────────────────────────────────────────────────────────────────────┐
│ Target      10.1.0.0/24 ▾ (address, CIDR, interface or zone)              │
│ Profile     ( ) Ping sweep (•) Top 100 ports ( ) Services and versions    │
│             ( ) OS detection ( ) Custom ports [__________]               │
│ Repeat      [ never ▾ ]                          Estimated 1–2 min        │
│                                                   [ Start scan ]          │
└───────────────────────────────────────────────────────────────────────────┘
 Running
 ▸ 10.1.0.0/24 · top ports · 37 % · 41 hosts so far · 0:48 · ~1:20 left  [Cancel]
 History
   10.1.0.0/24  top ports   today 09:12   57 hosts  · 3 new · 2 changed · 1 gone  [Open] [Compare]
   lan0 (zone)  ping sweep  yesterday     54 hosts                                [Open]
```

* Profiles: ping sweep (`-sn`), top ports (`--top-ports 100`), services
  and versions (`-sV`), OS detection (`-O`, root on the privileged side),
  custom ports. Targets: an address, a CIDR, an interface (its subnets)
  or a zone (its interfaces' subnets).
* Checked against the user's rights (`discovery:write`), audited, one
  scan per node at a time, ten per user per hour; scheduled scans are
  `scan_schedule` objects (target, profile, interval), so they replicate
  and show in Changes.
* Progress from nmap's own `--stats-every 2s` with XML output: hosts found
  so far, percentage, elapsed, estimate. Cancel kills the process group.
  The job survives navigation and shows in the activity centre (§3.2).
* Without nmap the Scans tab shows the *dependency missing* empty state
  with the install command (`apt install nmap`); passive discovery, ARP,
  LLDP, mDNS and SNMP keep filling Devices.

### 2.2 Result view

The standard table, one row per device found:

| Column | From |
| --- | --- |
| Status against the model | **new** (no host has its MAC, address or FQDN) · **known host** (link to it) · **changed** (address, MAC, name or ports differ from the host; the differences listed) · **gone** (in the previous scan of this target, not in this one) |
| Addresses | v4 and v6 |
| Name, FQDN | nmap hostname, PTR, DHCP lease, mDNS, LLDP/SNMP sysName |
| MAC, vendor | ARP and the OUI registry (§6) |
| Device type, OS hint | `classify.go`, nmap OS match |
| Open ports and services | nmap, named by the service registry (§6.5) |
| First / last seen, interface, zone | inventory |

"Compare" puts two scans of the same target side by side: new, gone, and
per device the ports opened and closed.

### 2.3 Convert to host

From a row, a selection, or the same action on Devices, Traffic,
Sessions, Logs and the address lookup. It opens the side sheet:

```
Convert 3 devices to hosts                                         [×]
┌───────────────────────────────────────────────────────────────────┐
│ printer-2f        10.30.0.17  00:1b:a9:…  Brother  printer        │
│   Name   [printer-2f            ]  FQDN [printer-2f.corp.example] │
│   Group  [Printers ▾] (suggested: 4 printers in 10.30.0.0/24)     │
│   Services offered here                                            │
│     [x] IPP 631/tcp (built-in)  [x] HTTPS 443/tcp (built-in)      │
│     [ ] 9100/tcp  → new custom service "jetdirect" [edit]         │
│   Tags   printer · Brother · seen by scan 09:12                   │
├───────────────────────────────────────────────────────────────────┤
│ web-1             10.1.0.20   ⚠ host web-1 exists (same MAC)      │
│   Field     Existing host        Scan                 Keep         │
│   Address   10.1.0.21            10.1.0.20            ( ) (•)      │
│   FQDN      web-1.corp.example   —                    (•) ( )      │
│   Ports     443                  443, 8443            add 8443 [x] │
├───────────────────────────────────────────────────────────────────┤
│ …                                                                  │
└───────────────────────────────────────────────────────────────────┘
             3 hosts · 1 merge · 2 bound services · 1 new service
                               [ Review the change set ] [ Cancel ]
```

* **Name** from (in order) hostname, PTR, LLDP/SNMP sysName, mDNS name;
  lower-cased, spaces and dots to dashes, made unique; editable. **FQDN**
  from the PTR record.
* **Addresses, MAC, vendor, device type, OS hint** go into the host
  (addresses), its new `macs` field and tags; interface and zone are
  shown, not stored (they follow from the address).
* **Group**: suggested by device type within the subnet ("Printers"), by
  the subnet ("Clients 10.20.0.0/24") or by existing similar hosts; or a
  new group.
* **Ports → services**: each open port is matched against built-in and
  custom services; matches are offered as the host's bound services
  ("web-1 · HTTPS 443/tcp"), unknown ports as new custom services. All
  are checkboxes, none is preselected for ports above 1024 that no
  service names.
* **Merge** when a host has the same MAC, address or FQDN: both side by
  side, a choice per field.
* Everything is one change set; after it commits, the sheet ends with
  "3 hosts created · Create a rule for these hosts · Add to policy set ·
  Show their logs" (peak-end).

### 2.4 Host ↔ device

* The host gets a **Discovery** tab: last seen, address and port history,
  the scans that saw it. The device row says "Managed as host web-1".
* The link is the host's MAC (new optional field `macs`), else its
  addresses. Additive field, older files load unchanged.
* **Drift** becomes a finding on the host and in the attention strip:
  address changed, a new open port, not seen for N days (per host group,
  default 14).
* **Auto-adoption rules** (`adoption_rule` objects: match device type,
  vendor, subnet, open port → host group, tags) produce a *draft* change
  set after each scan for review; they never commit on their own.

## 3. Feedback that feels finished

One component library in `feedback.js`, used by every page, and lint
tests that fail the build when a page goes around it.

### 3.1 Channels

| Channel | For | Lifetime | Component |
| --- | --- | --- | --- |
| Inline | field validation (after first blur), row status pills *pending · applying · applied · failed*, per-row spinners | as long as the state | `Field.error`, `Row.status` |
| Banner | conditions: subsystem degraded, feed failing, read-only role, change awaiting confirmation | until resolved; dismissible only when resolved | `Banner.show(key, {level, text, action})` |
| Toast | transient success and info, with Undo where possible | 5 s, paused on hover and focus | `Toast.ok(text, {undo})` |
| Error notice | anything that failed and needs action | until dismissed; "Copy details" (request, status, server message, time) | `Notice.error(problem, {retry})` |
| Activity centre | every background job: scan, import, feed refresh, apply, capture, backup | until seen; history of 50 per user | header tray, `Jobs` |
| Dialog | decisions | modal | `Dialog.confirm({title, object, impact, danger, typeToConfirm})` |

`problem()` stays the one place that turns a server answer into "what
failed: why; what to do". Errors no longer go to toasts.

Dialogs replace all ten `confirm()` calls. Destructive or
connectivity-affecting actions (break glass, remove a cluster member,
end an override, discard a change set with more than one object) name
the object and the impact and ask to type its name. Reversible actions
(end a connection, delete a capture, revert a record) prefer Undo over a
question where the server can undo; where it cannot, a plain dialog.

### 3.2 Activity centre and jobs

A tray in the header (an icon with a ring while something runs). Each
job: what, who started it, progress (steps and percentage, or
indeterminate), elapsed and estimate, result with a link to it ("57 hosts
· 3 new · Review"), cancel where the server supports it. Jobs come from
`GET /api/v1/jobs` and the live stream (ADR 0012); the scan, feed
refreshes, imports, applies with their stages, captures and backups are
jobs. Unfinished jobs stay visible until done (Zeigarnik); finished ones
until seen.

### 3.3 Loading

* Nothing for answers under 300 ms (no flicker); a skeleton shaped like
  the final layout on a first load after that; steps and an estimate for
  anything over 2 s; cancel where the server can.
* **Stale data stays** while refreshing: the old rows or chart, a subtle
  "updating" mark and "updated 12 s ago". Tables and charts never blank on
  refresh (the live tables already hold rows; the object lists, the side
  sheet and the charts learn it).
* Buttons: idle → busy (spinner, disabled, same width) → done (check for
  1 s) or back to idle with the error notice; no double submit; focus
  returns to the button.
* `aria-busy` on loading regions; one polite live region per page
  announces results ("57 hosts found", "Saved").
* Doherty: navigation, filtering, opening the side sheet and saving a
  draft answer visibly within 400 ms (drafts are local until committed).

### 3.4 Empty states

One component: icon, title, one sentence, one primary action.

| Variant | Example |
| --- | --- |
| First use | "No NAT rules · Publish a server to the internet with a port forward. [Create a port forward]" |
| Nothing yet, running | "No sessions yet · Sessions appear as traffic passes." |
| Not enabled / missing dependency | "Flow capture is off · Start it to see zones, interfaces and processes. [Start capture]"; "nmap is not installed · `apt install nmap`, then reload." |
| Filtered to nothing | "Nothing matches proto:udp port:53 · [Clear filters]" |
| No permission | "Your role cannot read DHCP · It needs network:read; an administrator grants it under Users & authentication → Administrators." |
| Error | "The leases could not be read · The DHCP server does not answer on this node. [Retry]" |

The copy lives once, in a catalogue in `docs/webui.md` and in
`empty.js` keyed by page and variant; code refers to keys, not sentences.

### 3.5 Change feedback

* Edits collect in the **draft** change set shown in the header ("Draft ·
  4 changes · Review · Commit"). Saving an object adds it to the draft;
  nothing applies until Commit. A single-object edit can still be
  committed directly from its sheet ("Save and apply").
* Whether a commit waits for confirmation is decided by the server from
  what the commit changes on the running system: [ADR 0017](../../decisions/0017-commit-confirm-by-impact.md).
  This is the one place this round touches a rule of the original brief
  (rule 3) and it is a question for approval (§10).
* After a commit, the objects in it show *applying → applied* or *failed
  · stage · reason* in place, in their rows and sheets.

### 3.6 Motion and polish

120–200 ms for the side sheet, menus and row insertions; no animation on
data refresh except a 600 ms change mark on changed cells; everything off
under `prefers-reduced-motion`. One focus ring, hover and pressed states
on every control; space reserved for content that loads (no layout
shift). Every task ends visibly: the wizard's summary with links, "Scan
finished · 12 new devices · Review".

### 3.7 Enforced by tests

`internal/web/jstest/feedback.test.cjs` scans the assets and fails on:
`confirm(` or `alert(`; an error passed to a toast; the literal
"Loading…"; an empty-state sentence outside the catalogue; a table or
chart that empties its body before new data arrives (a check on the
shared render helpers).

## 4. An overview per area

[ADR 0014](../../decisions/0014-chart-catalogue.md) fixes the chart catalogue and the
shared module.

### 4.1 Layout of every Overview

```
Firewall rules   [Overview] Rules  Zones  Zone matrix  Policy sets  Defaults
┌ range: [15m 1h 24h 7d] · compare: [none ▾] · ● live ─────────── [Pin ▾] ┐
│ ┌ Allowed vs blocked ───────────────────┐ ┌ Top rules by hits ────────┐ │
│ │ stacked area, change markers ▼ ▼      │ │ ███████ allow-web   41k   │ │
│ │                                        │ │ █████   dns-out     28k   │ │
│ └────────────────────────────────────────┘ └───────────────────────────┘ │
│ ┌ Zone × zone ────────┐ ┌ Top blocked sources ┐ ┌ Never hit · shadowed ┐ │
│ │ heatmap             │ │ bars                │ │ 7 · 2  [Review]      │ │
│ └─────────────────────┘ └─────────────────────┘ └──────────────────────┘ │
│ ┌ Source zone → rule → action → destination zone (Sankey) ────────────┐ │
│ └──────────────────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────────────────┘
```

Same range, cursor, change markers and drill-down rules as the dashboard;
every chart answers one question, says its unit and time frame, has
"view as table", PNG/CSV export and a click-through that carries the
filter. The dashboard becomes a summary of these overviews; any chart
can be pinned to it.

### 4.2 The charts, by area

*Data*: **have** — recorded today; **counter** — exists as a live value,
needs recording as a series; **new** — needs a collector or the log store
(ADR 0011).

| Area | Chart (type) | Question | Data |
| --- | --- | --- | --- |
| Firewall | Allowed vs blocked over time (stacked area) | Is blocking up? | new: log store, per-verdict counters |
| | Top rules by hits (bars) | What carries the traffic? | counter: rule counters |
| | Never-hit and shadowed rules (number tiles) | What can I remove? | counter + rulebase analysis |
| | Top blocked sources, destinations, ports (bars) | Who knocks? | new: log store |
| | Zone × zone traffic and blocks (heatmap) | Which paths are used and denied? | new: per zone pair counters |
| | Source zone → rule → action → destination zone (Sankey) | How does policy route traffic? | new: log store |
| NAT | Active translations (line) | How busy is NAT? | counter: conntrack NAT |
| | Port-forward hits per rule (bars) | Which forward is used? | counter |
| | SNAT port use per address (utilisation bars) | Am I running out of ports? | new: conntrack by translated source |
| Threat prevention | Alerts by severity over time (stacked bars) | Is it getting worse? | new: log store |
| | Top signatures and categories (bars) | What attacks? | new: log store |
| | Intel and DNS-filter blocks per list (bars) | Which list earns its place? | counter: set hits, resolver stats |
| | Early-drop rate (line) | Is XDP shedding load? | have: `drops` |
| | Blocked origins (map, optional) | Where from? | new: log store + geo |
| Traffic | Throughput by zone, service or application (stacked area) | What fills the link? | have per interface; new per zone/service |
| | Sankey zone/interface → service → destination or country | Where does traffic go? | have (flows, connection table) |
| | Protocol mix (bars) | What kind of traffic? | have (flows) |
| | Top talkers (bars) | Who? | have |
| Sessions | Concurrent sessions, setup rate (lines) | How loaded? | have: `conntrack`; new: rate |
| | Table use against its limit (gauge + line) | Near exhaustion? | have: `conntrack_pct` |
| | Sessions by state and zone (bars) | What is half-open? | counter |
| Devices | By type and vendor (bars) | What is on the network? | have (inventory) |
| | New devices over time (bars) | Something new? | new: first-seen series |
| | Managed (host) vs unmanaged (tile) | How much is known? | new: device ↔ host link |
| | Devices per segment (bars) | Where? | have |
| Interfaces | In/out against link speed (lines) | Saturated? | have + link speed |
| | Errors and drops (lines) | Bad cable? | counter: netlink stats |
| | Link-state timeline (status band) | Flapping? | new: link events |
| | Port panel (status grid) | Everything at a glance | have |
| Routing | Gateway latency, loss, jitter with failover marks (lines) | Is the uplink good? | have: gateway monitor (series new) |
| | BGP/OSPF neighbours and prefixes (status grid + numbers) | Are peers up? | counter: FRR |
| VPN | Tunnel status grid | Which is down? | have |
| | Throughput per tunnel (lines) | Who uses it? | have: `wireguard_samples` |
| | Handshake / SA age (bars) | Stale peers? | have |
| | Remote users online (number + list) | Who is in? | have |
| Load balancing | Requests per service, latency percentiles, errors (lines) | Healthy and fast? | counter: proxy metrics |
| | Backend health over time (status band) | Which backend flaps? | new |
| DHCP | Pool use per scope with exhaustion warning (utilisation bars) | Running out? | new: Kea lease stats |
| | Leases over time, conflicts and declines (lines) | Something wrong? | new |
| DNS | Queries per second, cache hits, blocked (lines) | Busy, effective? | new: Unbound stats |
| | Top domains and clients (bars) | Who asks what? | new: query log |
| | Upstream latency and failures (lines) | Is upstream slow? | have: `sample:dns`; new per upstream |
| NTP | Offset and stratum (lines), reachability per source (status grid), clients served (number) | Is time right? | new: chrony tracking/sources |
| Users & authentication | Sign-ins and failures by source, MFA use, active sessions | Attacks on logins? | new: audit log as series |
| System health | CPU, memory, disk, temperatures, restarts, HA sync, log store use | Is the box fine? | new except HA |

The Traffic overview and its Sankey come first (the Sankey is already
back on the Flows page since `1b5271a`). Charts whose data is *new* arrive
with the collector or the log store they need; until then their slot
shows the *not enabled / dependency missing* empty state, never a fake
zero.

## 5. Network services: one place per service

[ADR 0015](../../decisions/0015-network-services-and-appliance-resolution.md).

### 5.1 DHCP, DNS, NTP pages

* **DHCP**: Overview · Scopes (`dhcp_scope`) · Static leases (the
  scopes' reservations, each bound to a host where one matches) · DHCPv6
  and router advertisements (`router_advert`) · Relays (`dhcp_relay`) ·
  Leases (live, with "Save as host" through §2.3 and "Make static").
* **DNS**: Overview · Resolver (`dns_resolver` settings) · Records
  (`dns_record`, linked to hosts) · Filtering (the resolver's block
  categories and allow list) · Forwarding (its `domain_forwards`) · Query
  log (log store category).
* **NTP**: Overview · Service (`ntp_service`: interfaces, allow) ·
  Sources (its servers, pools, NTS) · Clients (chrony's client list).
* Each page has a **per-interface table**: "lan0 · DHCP 10.1.0.100–199 ·
  resolver · NTP", one row per interface, from the references index.

No kind changes; only where they are shown.

### 5.2 From the interface

The interface and VLAN side sheet gets a **Services** section: DHCP,
DHCPv6/RA, DNS and NTP on this interface, each with on/off and its key
settings. "Enable DHCP here" creates a `dhcp_scope` prefilled from the
interface's subnet (pool = the upper half minus the last ten addresses,
router = the interface address, DNS and NTP = the DHCP defaults of §5.3,
domain = the default domain) — in the same change set as the interface
when it is new, or on its own. The DHCP page and the interface show the
same object; the "New network segment" wizard uses the same component.

### 5.3 Name resolution and time for the box itself

New section **System → Settings → Name resolution & time**, scoped like
every `node_settings` (global, site, node):

```
DNS servers this firewall uses    (•) System  ( ) Custom
  Effective now: 127.0.0.1 — the built-in resolver (lan0, wg0)
                 upstream 192.0.2.53, 192.0.2.54 — learned by DHCP on wan0
  [ Resolve a name: [example.org      ] Test ]  → 93.184.215.14 in 12 ms
Search domains    [corp.example                  ]
Time sources      (•) System  ( ) Custom [ntp1.example, nts:time.cloudflare.com]
  Effective now: chrony, 4 sources, offset +0.3 ms, stratum 2   [ Test ]
Time zone         [Europe/Berlin ▾]   (display and logs)
DHCP defaults     DNS (•) this firewall ( ) global servers ( ) custom
                  NTP (•) this firewall ( ) global servers
                  Domain [corp.example]   Lease [12h]
```

*System* means: the built-in resolver when one runs on this node,
otherwise the servers learned by DHCP, PPPoE or RA on the uplink,
otherwise the operating system's configuration; for time, the built-in
NTP service's upstreams, otherwise the operating system's defaults. The
effective values and their origin are always shown. The console's own
lookups (feeds, ACME, LDAP, log export, host names, updates) go through
one resolver built from this setting. Changing it goes through the
normal change path with an impact preview (hosts by name, feeds, ACME).

## 6. Useful data from the first start

[ADR 0016](../../decisions/0016-default-data-sources.md).

* At first start, and idempotently after, `intel_source` objects are
  seeded for catalogue entries that need no key and whose terms allow
  use without registration, commercial use included. They are ordinary
  objects marked *Default* (`made_with: defaults/<name>`), committed by
  the actor `system` with the note "system defaults".
* **Enabled and fetched** (reference data): DB-IP country and ASN lite,
  iptoasn, AWS, Google, Google Cloud, Microsoft 365, GitHub, Fastly,
  Cloudflare, Tor exits, Spamhaus DROP, Feodo Tracker, the IANA service
  registry, the IEEE OUI registry; ET Open rules when the IPS is
  installed.
* **Also enabled as data** (decided: the project is non-commercial, so
  every keyless source whose terms allow free use is kept locally): CINS,
  blocklist.de, FireHOL level 1, ET compromised, StevenBlack, each with
  its confidence; *reference* mode leaves these out. **Keyed** (GeoLite2,
  IPinfo, now also URLhaus): recommended with the credential flow.
* **Data, not enforcement**: seeding creates no rule, no alias used by a
  rule, no IPS drop policy and no DNS block. Matches enrich flows,
  devices, logs and charts. Blocking is offered by a card ("12 sessions
  today to Feodo C2 addresses · Set up threat protection").
* **First run**: a step (and the same list under Settings → Data & first
  run) shows each source, where from, about how big, how often; a switch
  each and "None" for air-gapped, metered or private sites. Unattended
  installs choose with `--default-data all|reference|none`.
* **Offline bundle**: a signed, versioned archive with each release
  (service and OUI registries, DB-IP lite, iptoasn — what may be
  redistributed), imported in the UI or with `testudo data import`.
* **Responsible downloads**: jobs in the activity centre, staggered after
  start, through the box's own resolver and proxy, with ETag and
  If-Modified-Since, backoff and the provider's limits; sanity checks
  (format, record count, shrink or growth beyond a threshold) keep the
  last good version and raise a finding; in a cluster one member fetches
  and the others receive it.
* **Upgrades offer, never add**: a new default in a later release is
  offered; a default the operator deleted or disabled stays so.
* **Service names** come from the IANA registry plus a small curated
  overlay of application names; precedence: bound services, custom
  services, overlay, IANA. Built-ins stay clonable.
* Attribution ("IP geolocation by DB-IP") shows on the source, next to
  country data and on the About page.

## 7. Order

The brief's order, with the two things round 3 still owes placed where
they are needed:

1. Server-reported enforcement (ADR 0013): the UI stops lying.
2. Feedback components and their lint (§3): dialog, banner, toast with
   Undo, error notice, activity centre with the jobs API, skeleton, empty
   state.
3. Navigation with redirects (§1).
4. DHCP, DNS, NTP pages; the interface's Services section; name
   resolution and time (§5, ADR 0015).
5. Default sources, first run, sanity checks, offline bundle (§6, ADR
   0016) — together with round 3's intel source model (ADR 0010), which
   it builds on.
6. IANA service registry (§6).
7. Chart module and area overviews, Traffic first (§4, ADR 0014) — the
   charts that need the log store come with round 3's log pipeline (ADR
   0011), built at this point.
8. Discovery jobs and results (§2.1–2.2, ADR 0012).
9. Convert to host and the host ↔ device link (§2.3–2.4).
10. Change feedback: drafts and confirmation by impact (§3.5, ADR 0017).

Round 3's "wizards in context" folds into step 3 (New ▾ entries on each
page) and its "diagnose connectivity" into Diagnostics in step 3.

## 8. Tests

* Playwright tree test: each of the 20 tasks reachable in at most two
  clicks from the sidebar or one palette search; every old hash lands on
  its new place.
* Scan job: progress moves, cancel stops nmap, navigating away and back
  keeps the job; results show new/known/changed/gone against a seeded
  model.
* Convert to host: names, FQDN, MAC, tags, group, bound services; a merge
  keeps the chosen fields; one change set.
* Feedback: no indicator under 300 ms (delayed fake server), stale rows
  and charts stay during refresh, errors stay until dismissed, the lint
  test fails on a planted `confirm(`.
* Overviews render with no data, a short history ("collecting since …")
  and full data; the Sankey filters the traffic table.
* Enabling DHCP from an interface creates the same scope the DHCP page
  shows.
* Effective DNS and NTP reported correctly for system, DHCP-learned and
  custom (netns test with a DHCP server on the uplink).
* A fresh install seeds the defaults once and creates no blocking rule;
  `--default-data none` seeds nothing; a deleted default stays deleted
  after a simulated upgrade; a shrunken feed is held back with the last
  good version.
* Enforcement: every registered kind is consumed or listed stored-only;
  a host used by a rule reports *applied*.

## 9. Glossary changes

| Old | New |
| --- | --- |
| Connections | Sessions |
| Flows, Talkers | Traffic (views: Flows, Top talkers) |
| Alerts (page) | Logs → Alerts |
| Threat protection | Threat prevention |
| Access | Zero-trust access |
| Network services | DHCP, DNS, NTP |
| Load balancer | Load balancing |
| Users & sign-in | Users & groups, Authentication sources, Accounting, Administrators |
| Aliases (URL table, geo, identity) | Dynamic lists |

## 10. For approval (answered 2026-11-22: approved; ADR 0017 option A; keyless sources kept locally; round 3 merged)

1. The structure of §1.1 (7 groups + Dashboard, 33 entries) and the
   redirects.
2. **Confirmation by impact (ADR 0017).** Rule 3 of the original brief
   says *every ruleset change* applies with automatic rollback unless
   confirmed within 60 s. This brief asks that small edits no longer each
   start a countdown. The ADR proposes: no countdown when a commit changes
   nothing the kernel or a daemon runs (descriptions, tags, unused
   objects, credentials' metadata, schedules not yet used, dashboards);
   the countdown stays for every commit that changes the running system,
   including a host whose address is in a rule's set. Drafts make that
   one countdown per batch instead of one per object. The brief's wider
   version (no countdown for rule changes that cannot touch management
   access) would relax rule 3 and needs your explicit yes.
3. New kinds and fields: `scan_schedule`, `adoption_rule`, `schedule`,
   host `macs`, the name-resolution and time fields of `node_settings`,
   the seed ledger of ADR 0016. All additive: older files load unchanged.
4. The default sources and their licence status (ADR 0016), in
   particular Spamhaus DROP (commercial use not stated) and the IEEE OUI
   registry (redistribution not stated): enabled by default or listed
   only until confirmed.
5. Moving the 35 console routes outside `/api/v1` (scans first) into
   `/api/v1` keeps the old paths as aliases for one release.
