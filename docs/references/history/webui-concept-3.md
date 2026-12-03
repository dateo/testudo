---
type: Reference
title: "Web console, third round: concept"
description: "The principle: every change is applied live, so each thing has one place."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T14:47:14Z"
generated: { by: docs-agent/1, at: 2026-11-22T14:47:14Z }
---

# Web console, third round: concept

Status: accepted, 2026-11-22. Answers the audit in
[webui-ia.md](webui-ia.md) and [intel-import-export.md](../../features/policy/threat-intel-import-export.md).
Decisions that change the model or storage are ADRs:
[0007 credentials](../../decisions/0007-credentials.md),
[0008 typed references](../../decisions/0008-typed-references.md),
[0009 hosts, services and groups](../../decisions/0009-hosts-services-groups.md),
[0010 intel source model](../../decisions/0010-intel-source-model.md),
[0011 log storage](../../decisions/0011-log-storage.md).

The principle: **every change is applied live, so each thing has one
place**. That place shows what the thing is set to do, what it is doing,
and edits it. Raw kernel and daemon state has one expert page.

## 1. Navigation

```text
Monitor            Policy              Objects             Network
  Dashboard          Firewall            Hosts               Interfaces
  Logs               NAT                 Services            Routing
  Connections        Access policies     Aliases             Network services
  Devices            Threat protection   Credentials         Wireless
  Flows              Guest access        Intelligence        VPN
  Talkers                                                    Load balancer
  Alerts           Identity            System                Certificates
  Topology           Users               Health
  Routes             Sign-in             Changes
  Neighbours                             Cluster & HA
  Leases                                 Integrations
  Captures                               Diagnostics
  Replay                                 Settings
```

* **Running state tabs are removed** (7 today). What each showed moves
  to the object it is about (live columns and the Overview of the
  sheet) or to a Monitor page; the raw text goes to Diagnostics.

| Was | Goes to |
| --- | --- |
| Firewall → Running state: mode and summary | the rule base header ("default-deny · in sync · 41 rules") |
| logged packets | Logs → Traffic; "Show logs" on each rule |
| rules as loaded, per-rule counters | Hits and Last hit columns of the rule base, generated rows (§2) |
| system nftables | Diagnostics → Kernel ruleset; "View in kernel" on a rule |
| NAT → Running state: NAT as loaded | Hits column of NAT rules; Diagnostics |
| conntrack | Monitor → Connections (with kill) |
| Interfaces → Running state | live columns of Interfaces (link, speed, addresses, rx/tx, errors) and discovered devices (§4) |
| Routing → Running state | Monitor → Routes (kernel table, with "from object" pills); static routes show "installed" |
| VPN → Running state | handshake, endpoint, rx/tx columns on tunnels and peers; IPsec SA state on tunnels |
| Access → Running state | grants show live sessions; request form is "Request access" on Access policies; access log is Logs → Authentication & access; brokers and SSH CA go to Integrations |
| Settings → Running state | this node's switch for kernel writes stays in Settings; log export status on the export rows; users and My account under Identity (account menu for My account) |
| Health → Audit log | Logs → Configuration & audit |
| Monitor → History (capture sessions) | **Replay** (its own name) |

* **Renames** (glossary in §12): Firewall defaults (`firewall_policy`),
  Access policies (`access_policy`), Load balancer services
  (`lb_service`), Network services (DHCP, DNS, NTP, RA, relay), Service
  catalogue (built in), Filter rules vs IPS signatures and Signature
  sources (`ips_rule_source`), Replay (capture sessions) vs Change
  history, User groups vs Host groups vs Service groups.
* **Drift** appears only when it exists: a warning pill on the affected
  row ("kernel differs"), an item in the attention strip, and on the
  object "Re-apply" and "Show difference" (model rendering vs what the
  kernel or daemon has, from the stage's existing drift check).
* Every model list gets a **Status** column fed by the list API
  (`?with=status`): in effect, pending (in a change set or waiting for
  confirmation), failed to apply (with the stage's reason), disabled,
  drift.

## 2. The firewall is one rule base

```text
┌ Firewall ─ default-deny · kernel in sync · 41 rules · 9 generated ─────────────────────────────┐
│ [By zone pair ▾ | Flat | Matrix]  [filter: tag:pci  hits:>0 …]  [Settings] [New ▾]           │
│                                                                                                │
│ ▾ Defaults (input, before every rule)                                                          │
│   #  ID   NAME                     FROM → TO     MATCH                   ACTION  HITS   OWNER   │
│   ·  d1   Established, related     any → any     ct state est,rel        accept  98 213 Default │
│   ·  d2   Invalid                  any → any     ct state invalid        drop        17 Default │
│   ·  d3   Loopback                 lo → fw       iif lo                  accept   4 120 Default │
│   ·  d4   Management               any → fw      tcp 22, 8443            accept     412 Default │
│ ▾ Generated before the rules                                                                   │
│   ·  g1   DNS on lan0              lan → fw      udp,tcp 53              accept   2 310 ▣ DNS resolver "home" │
│   ·  g2   IKE for hq-link          wan → fw      udp 500, 4500, esp      accept      88 ▣ IPsec "hq-link"     │
│ ▾ lan → wan  (3 rules)                                       [Add rule here]                   │
│   10 r12  Web out                  lan → wan     ▣ Web browsing          accept  11 204 ⓘ 2 min  ✎ │
│   20 r13  Block ads                lan → wan     ▣ ads (intel)           drop       990 ⓘ 1 min  ✎ │
│ ▾ Generated after the rules                                                                    │
│   ·  g7   Grant alice → nas01      vpn → lan     ▣ nas01 · SMB           accept     221 ▣ Grant #4 (2 h left) │
│ ▾ Defaults (end)                                                                               │
│   ·  d9   lan default              lan → *       –                       drop        34 Zone "lan" │
│   ·  d10  Default action           * → *         –                       drop       171 Default │
└────────────────────────────────────────────────────────────────────────────────────────────────┘
```

* **One listing, from the renderer.** `fwrender` already decides the
  order; it gains a second output next to the nft text: the rule base as
  rows `{chain, position, id, kind, owner{kind,id}, name, from, to,
  match, action, log, editable}`. The kernel comment of every rendered
  line becomes `<kind>:<uuid>` (filter rules keep their bare UUID for
  compatibility of hit counters), so hits join to every row, generated
  ones included. `GET /api/v1/rulebase?node=` serves it. The table and
  the kernel cannot disagree because they come from one function.
* **Defaults** are the `firewall_policy` object shown as rows: each row
  edits its field in place (Management edits the always-open ports;
  Invalid has a toggle; the Default action row edits default-deny, with
  the commit-confirm it already has). Timeouts, offload and hardening
  (SYN-flood guard, anti-spoof defaults) are the **Settings** action,
  a sheet over the same object.
* **Generated rows** are read-only, in their real position, with an
  *Owned by* pill that opens the owner in the sheet: network services
  (per object, not per type: `serviceInput` learns the owning object),
  IPsec, HA, fabric, captive portal, access policies and grants, LB
  kernel mode, IPS (one row "inspect lan ↔ wan" per zone pair), early
  drop (shown as a row before everything: "dropped on the driver",
  hits from the XDP counters), and the missing **WireGuard listen
  port** (a generated row per tunnel, which fixes the gap of the audit).
* **Views of the same rows**: by zone pair (default), flat (evaluation
  order per chain), and **matrix**: zones × zones, each cell the
  verdict for new connections (allow all / some / none), the number of
  rules and hits; a click filters the table to that pair. The cell
  verdict is computed by the same policy lookup as "Which rule?" over
  the same rows, so the matrix and the lookup cannot disagree (a test
  checks both against random rule sets).
* **NAT** stays its own page. A port forward's NAT rule and its filter
  rule point at each other (`filter_rule.nat_rule` ref, role
  `admits`), and each shows the other as a pill.
* Rule rows: sequence, ID (short), name, from/to, match with object
  pills (services by name, ports on hover), action in verdict colour,
  log icon, hits, last hit, tags, status; disabled rows are struck
  through. "Used by" counts on every object pill's hover card.

## 3. The side sheet

```text
┌ top bar ──────────────────────────────────────────────────────────────────────────┐
├──────────────────────────────────────────┬────────────────────────────────────────┤
│ list, full width, dimmed 8 %, scrolls,   ║ Zone  lan          ● in effect   ⋯  ✕  │ ← fixed header
│ clickable (switches the sheet)           ║ Overview  Configuration  References    │
│                                          ║ Logs  History                          │
│ ▸ guest                                  ║────────────────────────────────────────│
│ ▶ lan        ← open row marked           ║  scrolling body                        │
│ ▸ wan                                    ║                                        │
│                                          ║                                        │
│                                          ║────────────────────────────────────────│
│                                          ║ [Apply] [Add to change set] [Cancel]   │ ← fixed footer
└──────────────────────────────────────────┴────────────────────────────────────────┘
   ↑ the pending-changes bar, when shown, sits above the footer; the sheet ends at it
```

* `position: fixed; top: var(--topbar-h); bottom: var(--pending-h, 0);
  right: 0; height` from `100dvh`; width 40 % (min 480 px), dragged at
  the left edge, kept per user (`Prefs sheet:width`). Below 900 px it is
  full screen. The list never reflows.
* Header: kind, name, status pill, actions menu (Open as page, Clone,
  Show logs, View in kernel, Delete…), close. Footer: the form actions.
  Body scrolls alone.
* Keyboard: focus moves into the sheet on open and back to the row on
  close; Escape closes (asks first when the form is dirty); `j`/`k` and
  ↑/↓ outside inputs move to the next/previous row of the list with the
  sheet open; the open object stays in the URL (`?open=`).
* One component (`sheet.js`) for object details, quick edits, the rule
  draft, and **wizards** (§7). The `.pd` grid goes.

## 4. References

See [ADR 0008](../../decisions/0008-typed-references.md).

* Every pointer is a typed reference stored as the target's UUID; a
  reference that may point at several kinds lists them
  (`ref=host|host_group|alias`), resolved by UUID (unique across kinds).
* Every reference has a **role**: `ui:"ref=interface,role=listens_on"`.
  Roles: `member_of`, `listens_on`, `serves`, `routes_via`,
  `translates_to`, `protects`, `admits`, `matches_source`,
  `matches_destination`, `uses_service`, `belongs_to`, `binds`,
  `inspects`, `authenticates_with`, `signs_with`, `runs_on`. The
  References tab phrases them: "DNS resolver *home* listens on *lan0*".
* **Interfaces become objects of every NIC.** The node reports its
  devices; a device without an `interface` object is listed under
  Interfaces as *discovered* with **Adopt**, which creates an object that
  changes nothing (ifstage only undoes what it did). The 23 `ifname`
  fields become `Ref[Interface]` by a one-time migration that finds or
  creates the object per name. An interface object may be scoped to a
  site with the device name overridable per node, so a site-wide DHCP
  scope on "lan" still means `eth1` on one member and `enp3s0` on the
  other.
* **Three kinds of reference**:
  * *direct*: typed fields; block deletion (as now);
  * *derived*: by address or name, computed: hosts, aliases, DNS
    records, static leases, NAT targets, rule networks and routes whose
    addresses fall in an interface's or zone's subnets; DNS records
    whose names match a host's FQDN. Shown with "derived from 10.1.0.0/24";
    they warn on change or delete, never block;
  * *generated*: objects and rules made by another object or a wizard,
    through `made_with {kind, id}`; shown with what they were made with.
* **Reverse index** in `confstore`, rebuilt incrementally on every
  commit (forward refs of the changed objects in, old ones out), with
  the derived index (a prefix trie of every address-bearing field) next
  to it. `GET /api/v1/{plural}/{id}/references?direction=used_by|uses&depth=1..3`
  answers grouped by kind and role, each entry marked direct, derived or
  generated. `used_by` counts and the delete check use the index
  instead of scanning every object (today `UsedBy` walks the model).
* **References tab**: Used by / Uses, grouped by kind with counts, role
  pills, filter, and a graph at depth 1–3 (the topology drawing code).
  Live joins where they exist: hits for rules, flows and log records
  through the object (counts with "Show logs").
* **Impact preview** extends round two's `POST /api/v1/impact`: a change
  to an identity-relevant field (address, subnet, zone, name, ports) or
  a delete lists every direct, derived and generated reference affected,
  next to the connections it would cut, in the summary and the diff.

## 5. Hosts, services and groups

See [ADR 0009](../../decisions/0009-hosts-services-groups.md).

* **host**: name, FQDNs, addresses or ranges (v4/v6), MAC, description,
  tags, owner; interface and zone shown as derived. FQDNs are resolved
  through the configured resolver and refreshed by TTL; the current
  addresses and resolution time are visible; the nft set is updated by
  element, no reload. Wildcards are not supported (stated in the form);
  DNS-snooping for them is a later option. "Also create a DNS record".
* **host_group**: hosts, host groups (nested, cycles refused), with
  derived zones and interfaces shown.
* **service**: protocol (`tcp`, `udp`, `tcp+udp`, `sctp`, `icmp`,
  `icmpv6` with type/code, `any`), destination ports and ranges, source
  ports, description, tags; optional **bound hosts** ("web-1 · HTTPS
  8443/tcp"). **service_group**: services, groups and catalogue entries,
  nested, with a purpose. Flow classification looks up bound services,
  then custom, then the built-in catalogue. Catalogue entries can be
  cloned into a service.
* Templates (*Windows clients*, *Linux servers*, *Infrastructure
  basics*, *Printers*, *VoIP*, *IoT*) ship as data and are copied into
  the model on request; never updated afterwards.
* Rules reference hosts, host groups, aliases (dynamic content only),
  services and service groups; inline ports and networks stay for speed
  with "Convert to service / host".
* **Aliases** keep the dynamic types (URL table, GeoIP, identity,
  intel). `host` and `network` aliases migrate to hosts and host groups,
  `port` aliases to service groups of `tcp+udp` services (what they
  match today), with references rewritten in one migration.
* **Shared policy sets**: `policy_set` (ordered rule templates with
  parameters: source, destination, zones) and `policy_set_instance`
  (bindings, placement). The renderer expands instances; their rows show
  the instance as owner. Editing the set is one change for all
  instances, and the plan shows a per-instance diff. **Detach** turns an
  instance into ordinary rules.
* **Purpose and bulk edit**: rules get `tags` and `ticket`; the table
  filters by them; a selection can be edited at once (add or remove a
  service, swap a host group, logging, disable) as one change set with a
  combined diff. **Find similar** lists rules that share sources,
  destinations or services, or differ in one element, and offers a
  merge into one rule with groups. Unused, empty and all-members-unused
  groups are flagged in their lists.
* **Group impact**: editing a group lists every rule, NAT rule, LB
  object and wizard result using it, per zone pair and site, with the
  effective difference (addresses and ports newly allowed or no longer
  allowed per rule), before the one commit.

## 6. Credentials and intel

See [ADR 0007](../../decisions/0007-credentials.md), [ADR 0010](../../decisions/0010-intel-source-model.md)
and [intel-import-export.md](../../features/policy/threat-intel-import-export.md#target-a-source-is-transport-authentication-format-mapping-schedule).
Credentials sit under Objects; a credential's sheet shows its type, set
or not, expiry, last successful use, where it is used, and **Test**.

```text
New intelligence source ─ step 2 of 5 ─────────────────────────
 Source       GeoLite2 Country (MaxMind)       licence: GeoLite2 EULA
 Credential   needs: account ID and licence key (basic)
              where: maxmind.com → Manage licence keys
              (•) New credential   ( ) Use existing [ maxmind ▾ ]
              Account ID [ 123456      ]  Licence key [ ••••••••• ]
                                                [Test and continue]
 1 Source ─ 2 Credential ─ 3 Format & mapping ─ 4 Preview ─ 5 Schedule
```

## 7. Wizards where the task starts

* The **Wizards button goes**. Each wizard is reachable from Ctrl K and
  starts in context:

| Where | Entry | Wizard (prefill) |
| --- | --- | --- |
| Firewall, New ▾ / empty state | Allow access to…, Internet access for a zone | rule from objects; egress (zone of the pair) |
| NAT, New ▾ / empty state | Port forward | port forward |
| Interfaces, New ▾; interface row | New network segment; Create segment on this port | segment (parent interface) |
| Load balancer, New ▾; pool row | Publish a service, Internal load balancing; Publish | publish (pool) |
| VPN, New ▾ | Site-to-site, Remote access | as now |
| Intelligence, New ▾ | Add source, Set up threat protection | source flow (§6); threat protection |
| Device, flow, connection, log row | Publish this server, Allow from here, Block | publish (host and port), rule draft (source), block draft |
| Alias / host / service row | Use in a rule | rule draft with the object |

* One engine, in the sheet: steps, validation per step, reuse of
  existing objects (pick or create, inline), "create related policies"
  with source selection, a summary with every object, its references and
  the diff from `POST /api/v1/plan`, one transaction with confirm and
  rollback. Every object a wizard makes carries the label
  `wizard=<name>`, and all but the first are `made_with` the first, so
  each shows the others among its references.
* The eight wizards of round two move onto the engine; the brief's
  missing ones (publish, egress, load balancing, site-to-site, remote
  access, threat protection) exist already and move with them.

## 8. Logs

See [ADR 0011](../../decisions/0011-log-storage.md) for storage.

```text
┌ Logs ─ Traffic | Threat | VPN | Load balancer | Network services | Authentication | System | Configuration ┐
│ [ action:drop dst:10.1.0.0/16 rule:"Block ads"  ________________ ] [Last 1 h ▾] [Saved ▾] [● Live ‖]       │
│ ▁▂▂▃▇█▅▃▂▁▁▂▃▂▁▁▂▂▃▄▃▂▁   ← histogram, drag to zoom; change markers ┆                                       │
│ TIME      ACTION  RULE           FROM→TO   SRC            DST             PROTO/PORT  APP    COUNTRY      │
│ 12:41:07  drop    ▣ Block ads    lan→wan   10.1.0.23      203.0.113.9     tcp/443     tls    NL  intel ▣  │
│ …                                                                    [Export ▾] [Send this search to SIEM] │
└────────────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

* **Pipeline**: every source becomes a structured record `{ts (UTC),
  node, site, category, severity, source, message, fields}` in one
  store per node; the same records feed `log_export`, so the console
  and the SIEM see the same thing. Inventory of sources and their
  parsers: [webui-ia.md §6](webui-ia.md#6-logs).
* **Categories** (each a tab with its own default columns, filters and a
  small dashboard): Traffic, Threat, VPN, Load balancer, Network
  services, Authentication & access, System, Configuration & audit.
* **Viewer**: the table module with a time histogram, `field:value`
  query bar, saved searches (Prefs), live tail with pause (the hold-rows
  freeze), click a value to filter or exclude, every record links to its
  rule, object, flow, device, identity or change set; detail in the
  sheet with raw line and related records (same flow, session, change
  set); export CSV/JSON; "Send this search to my SIEM" creates a
  `log_export` filter.
* **Show logs** on every rule, object, device and flow opens the viewer
  prefiltered (`rule:<id>`, `object:<id>`, `addr:<ip>`).
* **Never endanger forwarding**: NFLOG drops messages, never packets,
  when the reader lags; per-rule logging gets its own limit (a log-only
  line with `limit rate` before the verdict line, so the limit never
  changes the verdict); sampling per rule; dropped-record counters per
  source shown on the Logs settings.
* **Settings in context**: logging per rule (none, start, end, both,
  sample 1/N) on the rule; retention per category (size and age),
  usage, and what happens when full on the Logs page's Settings;
  exporters there too (Integrations links to them).
* **Logs dashboard**: volume by category and severity, top blocked
  sources, destinations and ports, top rules by logged hits, threat
  categories, failed sign-ins, VPN up/down, daemon errors; each drills
  into the viewer; change markers on the axis.

## 9. Feels like a firewall

* **Diagnose connectivity** (Monitor, and on every flow, connection,
  device and log row): source, destination, protocol, port, optional
  ingress interface. Answers in order, each step with its evidence and a
  link: ingress zone; route decision (`RouteGet` through netops with
  VRF, policy routes, chosen gateway); destination NAT; the deciding row
  of the rule base (defaults and generated rows included); source NAT;
  IPS inspection of the pair and recent alerts for the tuple; intel
  matches for both ends; DNS filter verdict when a name is given;
  recent log records and current connections for the tuple; **Capture**
  (5 min). `POST /api/v1/diagnose`.
* **Status bar** on every page: node, HA role, site, uptime, pending
  changes, system time with zone.
* **Interfaces as a port panel**: link, speed, addresses, zone, VLANs on
  top, rx/tx and errors at a glance; discovered devices with Adopt.
* **Monitor pages**: Connections (kill), Routes, Neighbours, Leases, VPN
  status in the tunnel rows.
* **Verdict colours and words** are one set across rules, logs and
  dashboards: allow (accept), deny (drop), reject, alert, with fixed
  tokens.

## 10. API work

| Endpoint | For |
| --- | --- |
| `GET /api/v1/rulebase` | §2 rows with owners, positions, hits |
| `?with=status` on lists | in effect, pending, failed, drift per object |
| `GET /api/v1/{plural}/{id}/references` | §4 |
| `GET /api/v1/node/devices` | discovered NICs for Adopt |
| `POST /api/v1/impact` (extended) | references affected |
| `PUT /credentials/{id}/value`, `POST /credentials/{id}/test` | §6 |
| `POST /api/v1/intel/preview`, `GET …/records?format=`, `GET …/{id}/export?format=`, `GET /edl/{id}` | intel and lists |
| `GET /api/v1/logs?q=&from=&to=&category=&limit=&cursor=`, `GET /api/v1/logs/histogram`, SSE `/api/v1/logs/tail` | §8 |
| `POST /api/v1/diagnose` | §9 |

## 11. Order and tests

Order of the brief: sheet → navigation and Running state removal → rule
base (defaults, generated, matrix) → references, reverse index,
References tab → hosts, services, groups → policy sets and bulk edit →
credentials and migration → intel source model, preview, export, EDL →
wizards in context → log pipeline, storage, viewer → logs dashboard →
diagnose and the remaining conventions.

Two defects of the audit are fixed first, as their own commits: the
SNMPv3 passwords in the plan output (a `Redact` for the services stage)
and the missing WireGuard listen-port opening.

Tests as the brief lists them; additionally: the rule base listing and
the nft text come from one render (golden files), the matrix agrees with
the lookup, every migrated field round-trips (old config in, new config
out, same rendering), and a Playwright check that no page shows the same
object list twice.

## 12. Glossary changes

| Term | Means | Not |
| --- | --- | --- |
| firewall defaults | the `firewall_policy` object: default action, established, invalid, ICMP, management ports | policy |
| access policy | who may request access to a resource | policy |
| filter rule (rule) | a rule of the rule base | policy rule, ACL |
| generated rule | a row of the rule base made by another object | system rule, hidden rule |
| IPS signature / signature source | a Suricata rule / a feed of them | IPS rule |
| host | an address object: addresses and FQDNs | alias (for addresses) |
| host group / service group / user group | a named set of hosts / services / users | alias, set |
| alias | a named set filled from outside: URL table, GeoIP, identity, intel | group |
| service | protocol and ports, optionally bound to hosts | port alias |
| network services | DHCP, DNS, NTP, RA, relay | services |
| load balancer service | an `lb_service` | service |
| credential | a reusable secret: token, key, password, certificate | secret, token field |
| replay | recorded capture sessions | history |
| change history | applied changes over time | history |
| log record | one structured line of the log store | event, entry |
