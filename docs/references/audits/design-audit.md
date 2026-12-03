---
type: Reference
title: "Audit: the console against the Testudo Console Design System"
description: "Phase 0 of prompt 7, written 2026-11-23 against a858fbf."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Audit: the console against the Testudo Console Design System

Phase 0 of prompt 7, written 2026-11-23 against `a858fbf`. No code changed.
Spec: the guide copy in this folder. Decisions that answer this audit:
[adr-rollout.md](../../decisions/0020-design-system-rollout.md).

Sources:

* `audit/guidelines-css-html.md`, `audit/guidelines-app-config.md`,
  `audit/guidelines-js.md`: the Vercel `web-design-guidelines` review of
  every file in `internal/web/assets/` (vendor excluded), one `file:line`
  per finding, grouped in the Review gate's priority order. The skill is
  not installed here; its rule text (`vercel-labs/web-interface-guidelines`,
  `command.md`) was applied together with `Interface-rules.md`, which wins
  where they differ (sentence case).
* `audit/screenshots.md`: every page and SideSheet kind at 1440, 1100 and
  390 px in light and dark, with overflow, clipping and script errors per
  page. The pictures stay out of git (the Devices page shows the build
  machine's own network); the script that makes them is listed there.
* Greps and counts in this file were run on `a858fbf`.

## 1. Summary

| Review-gate group | Findings | Worst |
| --- | --- | --- |
| 1 Accessibility | 109 | focus rings invalid or missing; navigation by `<button>`; dialogs without focus trap; contrast 3.0–4.1:1 on small text and badges |
| 2 Pointer and touch | 41 | targets 18–22 px; drag-only rule reordering; tap-only maps |
| 3 Performance | 39 | refetch on every live push (`rev` type mismatch); panes rebuilt every second; no virtualisation outside DataTable |
| 4 Style consistency | 47 | 13 native `<select multiple>`; three button systems; hand-drawn icons |
| 5 Layout and responsive | 26 | see screenshots; no rail below 1100 px |
| 6 Type and colour | 45 | condensed face in 52 rules; no tabular figures in most numbers; `toLocale*` without zone |
| 7 Motion | 11 | non-token durations; no `duration-*` in JS animations |
| 8 Forms and feedback | 60 | unlabeled inputs; destructive actions without confirm or Undo; false "Rolled back" toast |
| 9 Navigation and state | 36 | 17 live tables and most view state not in the URL; no `beforeunload` |
| 10 Charts and data | 38 | no text summary or "View as table"; palettes from old accents |
| **Total** | **452** | |

Higher groups block (Review gate). Every page fails group 1 today because
the shell's focus ring and navigation are shared; fixing the shell in
Phase 1/3 clears most of group 1 for every page at once.

## 2. Bugs found on the way (not design; confirmed in the code)

| Where | What happens |
| --- | --- |
| `config.js:1148` | `datetime` fields: a UTC value is cut to 16 characters and shown as local time, then saved back from local time. Every save of an unchanged form moves the value by the browser's UTC offset. |
| `config.js:2154` | "Roll back now": `api()` does not throw on HTTP errors, so "Rolled back" is toasted even when the rollback failed. The countdown also rebuilds the button every second, so keyboard focus is lost. |
| `logs.js:91` | `history.replaceState` resolves to the local `function history()` (line 31): clicking a log category throws a TypeError; `?cat=` never reaches the URL. |
| `scans.js:189`, `infra.js:419` | the jobs `rev` (number) is compared with `dataset.rev` (string): the panes refetch on every live push. |
| `rules.js:466` | `crypto.randomUUID` exists only in secure contexts: creating a rule fails on a console reached over plain HTTP by a LAN address (`wizards.js:128` already has `uuid()` for this). |
| `app.css:285, 296`, `shell.css:294, 409, 432, 536` | `outline: 2px solid var(--focus-ring)`, but `--focus-ring` is a box-shadow list: the declaration is invalid and the focus ring never shows. |
| `app.css`, `table.css` | `var(--line)` and `var(--sheet-top)` are used but never defined. |

Proposed: fix these in one small PR before Phase 1 (they are behaviour,
not design), each with a test where the harness allows.

## 3. Shared failures (every page)

These come from the shell and the shared stylesheets, so every page below
inherits them; the per-page sections list only what is specific.

**Group 1, accessibility.** Sidebar entries and section tabs are
`<button>`s that set `location.hash` (`index.html:82-142`,
`config.js:208`, `config.js:2708`): no Ctrl/middle-click, 51
`role="tabpanel"` sections without an owning tab. The focus ring is a
box-shadow (`app.css:182`), invisible in forced-colours mode, and broken
where written as an outline (section 2). Command palette and wizard dialog
have no combobox/listbox roles, no focus trap, no focus return
(`shell.js:96-115`, `wizards.js:57`). No skip link. 9 contrast failures
(`--fg-faint` small text 4.11:1; white on dark-theme red 3.03:1; input
borders ~1.5:1).

**Group 2, pointer and touch.** Chips, pills, help, toast and copy buttons
are 18–22 px; compact density makes controls 26 px; the coarse-pointer rule
covers 6 selectors (`audit/guidelines-css-html.md` §2).

**Group 4, style consistency (the system lines of the gate).**

| Gate line | Today |
| --- | --- |
| Only tokens | 72 own custom properties (`app.css:44-125`), none of the guide's names in use with the guide's meaning; 44 hex literals in `app.css`, 29 `rgba()`; `--line`, `--sheet-top` undefined |
| Built from the guide's components | none yet; nearest equivalents: `table.js` (DataTable engine), `sheet.js`, `feedback.js`, `empty.js`, `chart.js` |
| Every reference field uses the ObjectPicker | `widget()` renders refs as native `<select>` / `<select multiple>` (`config.js:1090`); 11 more `multiple` selects in `wizards.js`; rules split objects and literals into two fields (`source` + `source_nets`, `destination` + `destination_nets`, `port_aliases` + `ports`, `internal/model/entities.go:190-196`) |
| Every reference shown as an ObjectPill | text links and comma lists in tables and sheets |
| Components through stores | components fetch directly: `chart.js` (5 endpoints), `table.js` `Prefs`, `shell.js` (polls `/apply` every 5 s, `dashboard.js` every 10 s as well); 7 separate `testudo:snapshot` listeners; pane lifecycle ad hoc (`testudo:pane` vs sidebar hooks) |
| Icons | 41 inline `<svg>` symbols in `index.html` (`i-dash` … `i-settings`), plus `app.js`, `infra.js`, `login.html`; not Lucide; `⚠` used as an icon in `rules.js` (4), `app.js` (2), `topology.js` (1) |

**Group 6, type and colour.** `--font-cond` (IBM Plex Sans Condensed) in
52 places (`app.css` 19, `config.css` 8, `shell.css` 22, `table.css` 2,
`login.html` 1); mono used for labels; font sizes 11–56 px outside the
guide's eight styles; no `font-variant-numeric: tabular-nums` on most
numbers; `toLocale*String()` 67 times without the configured time zone and
with no zone shown (logs must show it); `Intl.*` used once.
Dark is the default today (`app.css:44`); the guide makes light the
default with the sidebar dark in both.

**Group 7, motion.** `--t-fast` 100 ms / `--t-med` 160 ms and literal
durations in JS; the SideSheet slides at 160 ms (guide token: 240 ms).
Reduced motion is honoured in 5 places but not for JS-driven animation.

**Group 8, forms and feedback.** Labels to the left in a 150 px column
inside the sheet (`table.css:139`); unlabeled inputs (`config.js:1075,
1076, 1365, 2000, 2259, 2260, 2349, 2534`); no `name`/`autocomplete` on
rule forms; one `<label>` wrapping several controls (`config.js:1159`).
Destructive actions without confirmation or Undo: discard change set
(`config.js:535`), replace credential (`1961`), replace second factor
(`2459`), take vote (`2395`), hand over leadership (`2403`), revert from
history (`1804`), clear flows (`app.js:122`), reset learned baselines
(`app.js:308`). No native `confirm()` remains (`Feedback.confirm` since
round 4).

**Group 9, navigation and state.** Filters/sort/open row are in the URL
only for tables built with `url` (8 lists); 17 live tables and the Sankey
controls, object-detail tab, references view, leases filter and snapshot
inspector are not (`audit/guidelines-app-config.md` §9). No
`beforeunload` for full-page forms.

## 4. Vocabulary and Taste (whole console)

Counted over string literals and HTML text in `assets/` (rough grep; the
lint in Phase 1 makes it exact).

| Guide says | Found | Examples |
| --- | --- | --- |
| kernel → the firewall, the engine, Applied | 27 | `app.js:236` "The kernel forgets it…", `app.js:1817` "the kernel holds the model's rules", `rules.js:21` "kernel in sync", `config.js:167` tab "Kernel table" |
| conntrack → Sessions, session table; conntrack max → Session limit | 5 | `app.js:245` "conntrack flow flushed", `app.js:499` NAT quality hint with `nf_conntrack_max`, `app.js:1975` "conntrack not loaded" |
| nftables → Firewall rules / Engine rule set (Diagnostics only) | 2+ | `empty.js:55` "No nftables tables loaded", `index.html:724` "System nftables (read-only)" |
| masquerade → Source NAT (interface address) | 2+ | `empty.js:101`, `wizards.js:293` |
| accept / drop → Allow / Block | model enums shown raw in places; `rules.js:368` help text | rule form `Action` select shows `accept drop reject` (`entities.go:184`) |
| alias → Host, host group, network, Dynamic list | tab "Aliases" (`config.js:111`), `index.html:330` "Identity aliases", ui.json help texts | |
| daemon / FRR / Suricata → Routing service, Threat prevention engine | 6 | `config.js:759` "routing daemon not running", `config.js:2514` "This node runs no … daemon", `empty.js:78` "BGP and OSPF run in FRR" |
| netlink, eBPF, XDP | 4 | `app.js:497`, `app.js:500`, `app.js:1636` "netlink subscribe unavailable"; LABEL `xdp_filter: 'Early drop'` is already right |
| in effect / in sync / loaded → Applied | 20 | `config.js:1584`, `config.js:1602`, `rules.js:21` |
| Filter rules → Firewall rules | `config.js:111` LABEL `filter_rule: 'Filter rules'` | |
| commit-confirm / rollback → Confirm changes, automatic rollback in 4:52 | `config.js:2686` "Rollback of #… is incomplete" | |
| Taste: "failed", "Error: …" | 15 | `app.js:384` "failed to load", `app.js:2233` "render failed", `app.js:648` |
| Taste: em dash | 7 | `&mdash;` in `app.js` (5), `index.html:591, 692` |
| Taste: `...`, straight quotes in UI text | 3 | `config.js:2633`, `index.html:781` |
| Emoji / symbol icons | 7 | `⚠` in `rules.js`, `app.js`, `topology.js` |

Model-side strings (`ui:"…,help=…"` tags rendered into `ui.json`) carry
the same terms (e.g. `entities.go:196` SYN proxy help "the kernel no longer
picks up…"); they are in scope because the console shows them.

## 5. Pages

For each page: the guide components it should be built from, what it
fails beyond section 3 (by gate group), vocabulary, and the old CSS it
depends on. Old-CSS families: `app.css` (`card`, `kpi`, `grade-*`, `wg-*`,
`sankey-*`, `spark-*`, `combo-*`, `nav-*`), `shell.css` (`fb-*` feedback,
`act-*` activity, `rule-*`, `diag-*`, `chart-*`, `tile-*`, `att-*`,
`mx-*`, `pal-*`, `wizard-*`), `config.css` (`cfg-*`, `ref-*`, `refs-*`),
`table.css` (`dt-*`, `sheet-*`). Screenshot observations are added from
`audit/screenshots.md`.

### Shell (AppShell, command palette, change set, activity)
* Components: AppShell, Button, StatusBadge, Feedback (activity centre,
  toasts, banners), Icon, Logo.
* Fails: 1 (nav as buttons, palette ARIA, no skip link), 2 (no 56 px rail;
  collapsed rail below 1100 px not built), 9 (nav pins/recent in
  `localStorage`). Sidebar has no Dashboard entry at the top (it is a tab),
  group "Users & authentication" is its own group (guide: under System),
  System has 7 entries plus Users 4 (Miller ≤ 7 per group).
  Activity panel rebuilds every second and destroys a focused Stop
  (`activity.js:155`). Pending bar polls twice (`shell.js:228`,
  `dashboard.js:332`). Header has no scope (site/node/HA role).
* Old CSS: `app.css` `sidebar-*`, `nav-*`, `topbar-*`; `shell.css` `ctx-*`,
  `pal-*`, `pending-*`, `act-*`.

### Login
* Components: LoginPage, Logo (`testudo-horizontal-by-dateo-reversed.svg`),
  FormField, Button, Feedback (banner-danger), StatusBadge (HA dot).
* Fails: 4/6 animated ASCII banner as SVG text in the condensed face
  (`login.html:21-54, 100`), "observability console" subtitle; 8 MFA code
  field always present (`login.html:76`), errors in lower case and vague
  ("invalid credentials", "too many failed attempts; wait a few minutes",
  `web.go:466-504`); no node identity, no login notice, SSO not first.
  Good already: server-rendered, works without JS, `autocomplete`
  attributes.
* Old CSS: inline `<style>` in `login.html` (own palette copy).

### Dashboard
* Components: OverviewGrid, KpiTile (exactly four), ChartPanel,
  StatusBadge, EmptyState, LoadingStates.
* Fails: 3 polls `/apply` itself (`dashboard.js:332`) and fetches 4
  endpoints directly; 4 KPI row is a grade card + 4 kpis + WireGuard card
  in their own styles (`grade-*`, `wg-dash-*`), rows not 12-column;
  10 no "View as table", no change markers, charts without text summary.
* Vocabulary: quality hints with kernel terms (`app.js:497-501`).
* Old CSS: `app.css` `grade-*`, `kpi-*`, `wg-*`; `shell.css` `att-*`,
  `tile-*`.

### Policy › Firewall rules (Overview, rules, Zones, Policy sets, Set placements, Defaults)
* Components: DataTable with sections per zone pair and Default rows,
  ObjectPill in Source/Destination/Service cells (max three, "+N"),
  StatusBadge verdicts, ViewSheet/EditSheet, ObjectPicker, zone matrix
  (not in the guide yet, G6), OverviewGrid on Overview.
* Fails: 1/2 reorder by HTML5 drag only (`rules.js:235`); 4 verdict shown
  as `accept/drop/reject` in forms; split fields (`source_nets`, …);
  `⚠` icons; 9 rule table state partly in URL; 8 `crypto.randomUUID`
  bug (section 2).
* Vocabulary: "Filter rules", "kernel in sync" (`rules.js:21`),
  `rules.js:368` help "accept or drop"; Defaults tab name vs guide
  "Default rules".
* Old CSS: `shell.css` `rule-*`, `mx-*`; `table.css` `dt-*`; `config.css`
  `cfg-*`.

### Policy › NAT
* Components: DataTable, ObjectPicker (interface, original/translated
  address as one field each), ViewSheet, EmptyState first-use
  ("No port forwards · Publish a server").
* Fails: 4 type enum shown raw (`dnat snat masquerade one_to_one`);
  live NAT table not in URL (`app.js:1900`).
* Vocabulary: masquerade; "NAT" quality hint with `nf_conntrack_max`.
* Old CSS: `config.css`, `table.css`, `app.css` (`#nat-body` live table).

### Policy › Threat prevention (IPS policy, Signature sources, Applications, Early drop)
* Components: DataTable, ViewSheet, StatusBadge, Feedback banner for a
  failing feed.
* Fails: 8 help strings name Suricata/XDP; empty states without action.
* Vocabulary: daemon/engine names (product names only in Diagnostics and
  About).
* Old CSS: `config.css`, `table.css`.

### Policy › Zero-trust access, Guest access
* Components: DataTable, ViewSheet, Wizard (request/approve grant),
  StatusBadge (grant state), ObjectPicker (resources, users).
* Fails: 9 grants table not in URL (`app.js:1716`); 8 PAM request form
  inputs without labels; access log time without zone (`config.js:2610`).
* Old CSS: `app.css` (`pam-*` ids), `config.css`.

### Objects › Hosts & groups, Services & groups, Dynamic lists
* Components: DataTable, ObjectPill, ObjectPicker (group members,
  service ports), ViewSheet with facts (addresses, zone, last seen) and
  next actions (Create rule, Show logs, Publish this server), References
  tab, EmptyState.
* Fails: 4 group members via `<select multiple>`; "Aliases" tab and
  ui.json help ("Aliases of addresses…"); built-in services table not in
  the DataTable look; 8 intel lookup term not in URL (`config.js:966`).
* Vocabulary: alias, "Nested aliases" (`entities.go:173`).
* Old CSS: `config.css` `ref-*`, `refs-*`, `intel-*`; `table.css`.
* Missing: the guide's Objects group lists **Schedules**, a kind that
  does not exist (G5).

### Logs & monitoring › Logs (Logs, Alerts)
* Components: DataTable (live, Pause, absolute times with zone),
  ChartPanel (histogram), ObjectPill for addresses that are objects,
  StatusBadge severities.
* Fails: 8 TypeError on category click (section 2); 6 times without zone;
  9 alert filters partly in URL.
* Old CSS: `shell.css` `sev-*`, `app.css` `severity-*`.

### Logs & monitoring › Traffic (Overview, Flows, Top talkers)
* Components: OverviewGrid (throughput, **Sankey 12 wide**, protocol mix,
  top talkers), ChartPanel (Sankey through d3-sankey), DataTable.
* Fails: 9 Sankey metric/top-N/view not in URL (`app.js:1160-1162`);
  10 Sankey without "View as table" toggle (it renders a table under it),
  talkers tables not in URL; palette from old accents (`charts.js:144`).
* Old CSS: `app.css` `sankey-*`, `spark-*`; `shell.css` `chart-*`.

### Logs & monitoring › Sessions (Overview, Sessions)
* Components: OverviewGrid, KpiTile ("Session limit" with "18% of
  131,072"), DataTable (live), row action "Kill session".
* Vocabulary: "conntrack flow flushed" (`app.js:245`), "conntrack not
  loaded" (`app.js:1975`), utilisation gauge "nf_conntrack_max"
  (`app.js:1966`).
* Old CSS: `app.css` (`conntrack-*` ids), `shell.css` `gauge-*`.

### Logs & monitoring › Replay
* Components: DataTable, ChartPanel with change markers, SideSheet for a
  snapshot.
* Fails: 9 snapshot inspector not in URL (`app.js:2168`); anomalies and
  snapshots tables not in URL. Not placed in the guide's sidebar (G5).

### Network › Interfaces (Overview, kinds, Wireless)
* Components: OverviewGrid, DataTable, ViewSheet with facts
  ("WAN 1 · eth0", addresses, zone, link), StatusBadge link state
  (Up/Degraded/Down/Not connected), Wizard (VLAN, bond).
* Fails: device names shown first, label second; Wireless detail not in
  URL. Vocabulary: "link-flap" (`app.js:497`).
* Old CSS: `app.css` `wifi-*`, `config.css`.

### Network › Routing (Overview, Static routes, Gateways, Policy routes, BGP, OSPF, VRFs, Path policies, Kernel table, Neighbours)
* Components: DataTable, ViewSheet, StatusBadge (neighbour state),
  OverviewGrid.
* Fails: 10 tabs (Miller: four tabs in a sheet; a page tab bar of 10 needs
  grouping); "Kernel table" and "Neighbours" live tables not in URL.
* Vocabulary: "Kernel table" → "Routing table" (Vocabulary), "routing
  daemon not running" (`config.js:759`), FRR (`empty.js:78`).

### Network › VPN, DHCP, DNS, NTP, Load balancing
* Components: OverviewGrid per area, DataTable, ViewSheet, ObjectPicker
  (DHCP static leases, LB backends), Wizard (WireGuard peer with QR, LB
  service).
* Fails: 8 leases filter not in URL (`config.js:2534`); peer handshake
  state as text; QR dialog focus. NTP is not in the guide's Network group
  (G5).
* Vocabulary: "This node runs no … daemon" (`config.js:2514`).

### Inventory › Devices (Overview, Devices, Scans, Infrastructure, Schedules, SNMP profiles, Device classes)
* Components: DataTable, OverviewGrid, Feedback (scan as a job in the
  activity centre), Wizard "Make hosts from scan result", ObjectPicker.
* Fails: 3 refetch on every push (section 2); 2 infrastructure map
  tap-only (`infra.js`); 9 devices table not in URL (`app.js:1313`).
  Eight tabs (Miller).
* Old CSS: `shell.css` `infra-*`, `conv-*`; `app.css`.

### Inventory › Topology
* Components: TopologyView (Cytoscape) with By zone / By interface / Sites,
  overlay, legend, "View as table", Pause.
* Fails: 1/2 tap-only, no keyboard path, no table view; 10 colours not
  `chart-*`; positions not kept per user; site picker state not in URL.
* Old CSS: `shell.css` `topo-*`.

### Users & authentication (Users & groups, Authentication sources, Accounting, Administrators)
* Components: DataTable, ViewSheet, FormField, Feedback.
* Fails: 8 "Replace second factor" without confirmation (`config.js:2459`);
  TOTP enrolment inputs without labels; token reveal once without copy
  feedback. Guide places it under System (G5).

### System › Health, Changes, Cluster & HA, Certificates & credentials, Integrations, Diagnostics, Settings
* Components: OverviewGrid (Health, Cluster), DataTable, ViewSheet,
  Feedback (banners for degraded subsystems), StatusBadge.
* Fails: 8 Discard change set, Take vote, Hand over leadership, Replace
  the value without confirmation; audit/history/site flows without
  filter or paging (`config.js:2594, 2314, 2428`); history times without
  zone.
* Diagnostics is the one place kernel terms may stay, labelled as such
  ("Engine rule set"); today the raw view is "Kernel firewall & NAT" and
  "System nftables (read-only)" — rename the tab, keep the content.
* Vocabulary: Changes uses "Rollback"; Settings "in effect"
  (`config.js:1584, 1602`).

## 6. Where the guide is silent or disagrees with itself

The brief says: ask before inventing. These need an answer before or
during Phase 1.

* **G1** SideSheet README: "transitions 160ms slide"; tokens and Taste:
  `duration-slide` 240 ms. Proposed: the token.
  *Resolved 2026-11-24 in the guide:* SideSheet README names `duration-slide` (240 ms).
* **G2** `components/bundle.css` fails the guide's own token lint: font
  sizes 11, 11.5, 12, 12.5, 13, 14 px written raw (25×), radii 2 px and
  3 px, `#ffffff` twice. Proposed: map to the type styles (11/11.5 →
  `caption`), radii to `radius-sm`, `#ffffff` to `brand-ink` /
  `nav-fg-active`; correct the guide.
  *Resolved 2026-11-24 in the guide:* bundle.css uses the type shorthands, `radius-sm`, `brand-ink`, `brand-hover` and the new `scrim` token; no raw value is left.
* **G3** `tokens.css` defines type styles only as classes (`.table`,
  `.label`, `.body`, `.data`, `.kpi`, `.caption`); `.table` (55 uses),
  `.label` (14) and `.kpi` (19) already mean other things in the markup,
  and component CSS has no token for a font size. Proposed:
  `--type-<style>` shorthands generated beside the classes (ADR D1),
  rename the colliding markup classes.
  *Resolved 2026-11-24 in the guide:* tokens.css and tokens.json carry `--font-size-<style>` and `--type-<style>`; the generator no longer adds them.
* **G4** `tokens.css` switches themes only by `[data-theme]`; LoginPage
  says the login follows the browser's setting, Interface rules want
  `color-scheme` per theme. Proposed: generated
  `prefers-color-scheme` block and `color-scheme` (ADR D1).
  *Resolved:* recorded as a guide decision (README, "Decisions recorded with the console rollout"); the console's generator adds the System block and `color-scheme`.
* **G5** Sidebar: the AppShell preview shows Dashboard, Policy (5),
  Objects (Hosts & groups, Services & groups, Dynamic lists, Schedules),
  Logs & monitoring (Logs, Traffic, Sessions), Network (Interfaces,
  Routing, DHCP, DNS, VPN, Load balancing), Inventory (Devices, Topology),
  System (Users & authentication, Health, Settings). Not placed: Replay,
  NTP, Changes, Cluster & HA, Certificates & credentials, Integrations,
  Diagnostics, and the four Users & authentication entries. "Schedules"
  is a kind that does not exist.
  *Resolved 2026-11-24 in the guide:* AppShell README, "Navigation as built".
* **G6** Components the guide names or implies but does not define:
  Dialog (Feedback), Menu / overflow menu (SideSheet, DataTable row menu),
  Tabs and SegmentedControl (SideSheetStates), CommandPalette (AppShell),
  HoverCard / Tooltip (ObjectPill), PropertyList (SideSheet body), Stepper
  (Wizard), ZoneMatrix (Firewall Overview), Toast (in Feedback but no API
  in `index.d.ts`). Each is used in more than one place, so by the brief
  each goes into the guide first.
  *Resolved 2026-11-24 in the guide:* one README each under components/ (Dialog, Menu, Tabs, CommandPalette, Tooltip, PropertyList, Stepper, ZoneMatrix, Toast).
* **G7** LoginPage mentions recovery codes, WebAuthn/passkeys and
  self-service reset; none exists in the backend and none is in the
  brief's list of backend additions.
  *Resolved:* recorded as a guide decision: not built, not offered.
* **G8** ObjectPicker negation (`!`, `pill-neg`) needs the firewall to
  render negated matches, which it cannot today: a behaviour change
  outside "you do not change what the firewall does".
  *Resolved 2026-11-24 (Noah: "continue with Still open"):* address
  entries may be negated (`!=` conditions per family, lines without an
  address term pinned with `meta nfproto`), services may not, the SYN
  proxy refuses them; the policy lookup honours them; a real-kernel test
  loads them.
* **G9** "Doherty budget on the reference appliance": no reference
  appliance is defined in the repo.
  *Resolved:* recorded as a guide decision: measured on the console's scale tests.
* **G11** SideSheet and SideSheetStates give the object name 18–20 px
  semibold; the type scale has no such style (section-title 16, page-title
  22). Built with page-title until the guide adds a `sheet-title` style.
  *Resolved 2026-11-24 in the guide:* new text style `object-title` (18/24, 600), used by the SideSheet head.
* **G10** Sentence case vs the Vercel guidelines' Title Case: settled by
  Interface rules (sentence case); recorded so the review does not flag
  it.
  *Resolved:* recorded as a guide decision.

## 7. Screenshots

See [audit/screenshots.md](design-audit-screenshots.md): 1,652 screenshots, the ten worst layout problems (audit log 1,459 px wide at every width; tables and sheets wider than 390 px; the top bar wrapping at 1100 px; table fields squeezed in sheets) and per-page overflow and clipping counts.
