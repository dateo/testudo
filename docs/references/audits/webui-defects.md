---
type: Reference
title: "Web UI defects: audit (r14)"
description: "Reported: when live data arrives, a page jumps back to its first sub-tab."
status: deprecated
tags: [moved]
timestamp: "2026-11-26T14:17:52Z"
generated: { by: docs-agent/1, at: 2026-11-26T14:17:52Z }
---

# Web UI defects: audit (r14)

Status: audit, no fix. Two defects reported against the Web UI: live data
resets the page under the operator, and the topology is slow and not as
designed. Each has a reproduction in `scripts/`; file and line references
are to `internal/web/assets/` at the commit this audit started from
(173c9ca) unless a path says otherwise.

## Defect 1: live data takes the page from under the operator

Reported: when live data arrives, a page jumps back to its first sub-tab.

### Root cause (verified)

The sub-tabs of a section (the `cfg-bar` row: Overview, Flows, Top talkers,
the object kinds) are **not** what resets: each is an address
(`#/live/<view>`, `#/<kind>`) and survives every push (checked for all 73
panes, see Method). What resets is everything a view keeps only in its DOM
or in a closure, on the two code paths that draw a view again from scratch
when live data arrives:

1. **The overviews redraw every panel on a push.** `OverviewPage.mount`
   subscribes to the live store and reloads the overview on the first push
   15 s after the last reload (`overview-page.js:395`), every 30 s anyway
   (`overview-page.js:394`) and when the pane shows (`:396`). `load()`
   (`:353`) ends in `paint()` (`:305`), which empties the rows
   (`rowsBox.replaceChildren()`, `:328`) and builds every panel anew
   (`Charts.panel`, `:335`). The "What is different" panel of the Overview
   is a `tabs` panel whose selected tab is a local of the renderer and is
   always the first after a build (`tabs()`, `:130`; `if (i === 0)
   queueMicrotask(() => show(t))`, `:145`). So the Overview's New / Gone /
   Policy hygiene tabs jump back to New at most 15 s after the operator
   chose another, and with them every panel shown as its table (the
   panel's Table tool), every series switched off in a legend, the focus
   (the focused element is removed) and the attention line's items.
2. **A model change redraws the open list.** A change event on
   `/api/v1/events` (`config.js:3363`, `listen`) reaches `onChange`
   (`config.js:3343`), which calls `route()` whenever no sheet, form or
   dialog is open (`config.js:3360`; a rollback calls it too, `:3371`).
   `route()` (`config.js:332`) runs `listView` again, which builds a new
   table and fills the main area (`fill(main, …)`, `config.js:976`): the
   focus is lost and the filter box comes back empty although the address
   still says `?q=` (seen in the test below), and the table's scroll
   resets. Any other operator's or session's write, a rollback, or an
   importer refresh is such a change.

What does not reset: the live views drawn by `app.js` keep their tables
(`liveTable` caches one per view, `app.js:591`), so the filter, sort, scroll
and focus of Flows, Sessions, Health, Logs and Devices survive the
once-a-second patches; the SideSheet is protected (a change while it is
open only marks the page stale, `config.js:3359`, and redraws it when the
sheet closes, `config.js:3377`), so a sheet's tab and a form in edit keep
what is typed.

### Every live subscription and what it calls

| Source | Subscriber | Calls | Redraw |
| --- | --- | --- | --- |
| `/api/live` SSE, `snapshot` and `patch` (about 1 per second; `app.js:1839`, `:1843`, `:1848`) | `showSnap` (`app.js:1790`) | topbar session, uptime, live dot; `renderFirewallPolicy` (`:1808`, every push, any pane); `renderSettings` (once); `renderActive()` (`:1811`) | in place for the active pane's renderer (`PANE_RENDERERS`, `app.js:1756`): tables through the cached `liveTable` (`set()`); some cards by `innerHTML` (route watcher `app.js:1232`, WiFi `:1082`, NAT gauge `:1528`, Sankey `:798`/`:925`, which is drawn again each push) |
| same, `snapshot` | `loadAccess()` when Access shows (`app.js:1846`) | Access tables | in place; `<select>` values restored (`app.js:1283`) |
| same, `patch` with `access_rev` | `loadAccess()` (`app.js:1855`) | as above | as above |
| live store (`components/stores.js:30`) set by `showSnap` (`app.js:1813`); `Testudo.onLive` (`shell.js:32`) | overview pages (`overview-page.js:395`) | `load()` → `paint()` | **whole page: every panel rebuilt** |
| | config list views with live columns (`config.js:966`) | `t.repaint()` at most every 2 s | in place (rows) |
| | sidebar badges (`nav.js:119`) | `badge()` | in place |
| | activity panel (`activity.js:159`) | `load()` on a new jobs revision | the panel list |
| | Scans (`scans.js:187`) | `loadList()` on a new jobs revision | table `set()` |
| | firewall policy line (`rules.js:41`) | `paint()` | in place |
| `/api/v1/events` SSE `change` (`config.js:3364`) | `onChange` (`config.js:3343`) | invalidates the kind's stores; toast; **`route()`** unless a sheet, form or dialog is open | **whole view: `listView` / overview views rebuilt** |
| `/api/v1/events` `apply` | `config.js:3369` | toast; on a rollback **`route()`** unless editing | whole view |
| timer 30 s | overview pages (`overview-page.js:394`) | `load()` → `paint()` | **whole page** |
| timer 30 s | Anomalies (`anomalies.js:267`) | `load()`, not while a sheet is open | table |
| timer 30 s | Topology (`topology.js:570`, not for fixtures) | `show({ reload: true })` → fetch, layout, all Cytoscape elements replaced | map elements (viewport kept), see defect 2 |
| `testudo:infra-changed` | Topology (`topology.js:568`) | as above | as above |
| timer 5 s | apply store (`components/stores.js:20`, `interval: 5000`) → pending-change bar (`shell.js:293`) | `paint()` | in place |
| timer 1 s | activity panel elapsed time (`activity.js:155`) | `paint()` while a job runs | the open panel |
| timers 10 s | wall display (`wall.js:29`, `:113`) | tick, page turn | wall only |

### Where each piece of UI state lives

| State | Lives in | Survives a push | Survives a model change |
| --- | --- | --- | --- |
| Section sub-tab (view) | URL (`#/live/<view>`, `#/<kind>`), marked by `markBar` (`config.js:263`) | yes | yes |
| Last tab of each sidebar entry | server preferences (`nav.tab.<entry>`, `nav.js:151`) | yes | yes |
| Logs category, netdev device tab, topology view/focus/search/groups | URL (`?cat=`, `?tab=`, `topology.js` `state()`) | yes | yes |
| Overview range and scope | URL (`overview-page.js:194`) | yes | yes |
| Overview "What is different" tab | closure of the panel renderer (`overview-page.js:130`) | **no**: first tab again | **no** |
| Overview panel shown as table, legend series off | DOM of the panel (`chart.js` panel tools and legend) | **no** | **no** |
| Table filter text, sort, open row | URL through `saveURL` (`table.js:607`) and the table instance | yes in live views | **no**: box empty, URL keeps `q` |
| Table column order and visibility | server preferences (`Prefs`, `table.js:258`) | yes | yes |
| Table scroll | DOM of the table instance | yes in live views | **no** (new table) |
| Page scroll | document scroller | yes (Overview kept 336 px) | yes when the height stays |
| Focus | DOM | yes in live views; **no** on overviews | **no** |
| Object sheet tab (Overview, References, History) | closure in `editView` (`config.js:1809`) and `objectTabs` (`config.js:2015`, opens on Configuration, `:2034`) | yes (sheet not redrawn) | yes while open (stale until closed) |
| Form in edit | DOM inputs, `S.editing`, `S.dirty` | yes | yes (redraw deferred) |
| Live snapshot | `lastSnap` (`app.js`) and the live store (`components/stores.js:30`) | n/a | n/a |
| Topology viewport | Cytoscape instance | yes (`topology.js:342` keeps it) | yes |

### Reproduction

`scripts/ui-livestate.mjs`: on the Overview it selects the second tab of
What is different, shows a panel as its table, switches a series off,
scrolls and focuses the tab, then waits for the reload a real push causes;
on five live views it types a filter, scrolls and waits for three real
pushes; on Objects › Hosts it types a filter and writes a host from outside
the page (a model change); in the SideSheet it selects History, then edits
a field and types, with pushes and a model change in between. It cleans up
the hosts it wrote.

Run against `testudo web --privsep=false` built from this tree (the engine
pushes a patch about every second):

```text
  Overview: live push real
ok   Overview, second tab of What is different: hash kept ("#/live/dashboard" -> "#/live/dashboard")
FAIL Overview, second tab of What is different: tabs kept (["Gone0"] -> ["New0"])
ok   Overview, second tab of What is different: scroll kept (336 -> 336)
FAIL Overview, second tab of What is different: focus kept ("Gone0" -> "body")
FAIL Overview, second tab of What is different: panelTables kept (1 -> 0)
FAIL Overview, second tab of What is different: seriesOff kept (1 -> 0)
FAIL Overview: the focused tab is still in the page
  Traffic › Flows: live push real
ok   Traffic › Flows: hash kept ("#/live/flows?q=10.&sort=-bytes" -> "#/live/flows?q=10.&sort=-bytes")
ok   Traffic › Flows: tabs kept (["Flows"] -> ["Flows"])
ok   Traffic › Flows: scroll kept (195 -> 195)
ok   Traffic › Flows: focus kept ("Filter rows" -> "Filter rows")
ok   Traffic › Flows: typed kept ("10." -> "10.")
ok   Traffic › Flows: filter kept ("10." -> "10.")
  Sessions › Sessions: live push real
ok   Sessions › Sessions: hash kept ("#/live/sessions" -> "#/live/sessions")
ok   Sessions › Sessions: tabs kept (["Sessions"] -> ["Sessions"])
ok   Sessions › Sessions: scroll kept (0 -> 0)
ok   Sessions › Sessions: focus kept ("body" -> "body")
ok   Sessions › Sessions: typed kept (null -> null)
ok   Sessions › Sessions: filter kept ("" -> "")
  Health › Subsystems: live push real
ok   Health › Subsystems: hash kept ("#/live/health?q=10.&sort=state%2Cname" -> "#/live/health?q=10.&sort=state%2Cname")
ok   Health › Subsystems: tabs kept (["Subsystems"] -> ["Subsystems"])
ok   Health › Subsystems: scroll kept (0 -> 0)
ok   Health › Subsystems: focus kept ("Filter rows" -> "Filter rows")
ok   Health › Subsystems: typed kept ("10." -> "10.")
ok   Health › Subsystems: filter kept ("10." -> "10.")
  Logs › Authentication & access: live push real
ok   Logs › Authentication & access: hash kept ("#/live/logs?cat=access" -> "#/live/logs?cat=access")
ok   Logs › Authentication & access: tabs kept (["Logs","Authentication & access"] -> ["Logs","Authentication & access"])
ok   Logs › Authentication & access: scroll kept (0 -> 0)
ok   Logs › Authentication & access: focus kept ("body" -> "body")
ok   Logs › Authentication & access: typed kept (null -> null)
ok   Logs › Authentication & access: filter kept ("" -> "")
  Devices › Devices: live push real
ok   Devices › Devices: hash kept ("#/live/devices?q=10.&sort=ip" -> "#/live/devices?q=10.&sort=ip")
ok   Devices › Devices: tabs kept (["Devices"] -> ["Devices"])
ok   Devices › Devices: scroll kept (0 -> 0)
ok   Devices › Devices: focus kept ("Filter rows" -> "Filter rows")
ok   Devices › Devices: typed kept ("10." -> "10.")
ok   Devices › Devices: filter kept ("10." -> "10.")
ok   Hosts: the list has its filter box
ok   Hosts: a host written from outside the page
ok   Objects › Hosts, model changed elsewhere: hash kept ("#/hosts?q=liv&sort=name" -> "#/hosts?q=liv&sort=name")
ok   Objects › Hosts, model changed elsewhere: tabs kept (["Hosts"] -> ["Hosts"])
ok   Objects › Hosts, model changed elsewhere: scroll kept (0 -> 0)
FAIL Objects › Hosts, model changed elsewhere: focus kept ("Filter rows" -> "body")
FAIL Objects › Hosts, model changed elsewhere: typed kept ("liv" -> null)
FAIL Objects › Hosts, model changed elsewhere: filter kept ("liv" -> "")
ok   Sheet: another host written from outside the page
ok   SideSheet, History tab of a host: hash kept ("#/hosts?open=1fff5bcd-0d3f-46a7-93df-378cb4906b91&sort=name" -> "#/hosts?open=1fff5bcd-0d3f-46a7-93df-378cb4906b91&sort=name")
ok   SideSheet, History tab of a host: sheet kept (true -> true)
ok   SideSheet, History tab of a host: sheetTabs kept (["History"] -> ["History"])
ok   Edit: another host written from outside the page
ok   SideSheet, form in edit: hash kept ("#/hosts?open=1fff5bcd-0d3f-46a7-93df-378cb4906b91&sort=name" -> "#/hosts?open=1fff5bcd-0d3f-46a7-93df-378cb4906b91&sort=name")
ok   SideSheet, form in edit: sheet kept (true -> true)
ok   SideSheet, form in edit: focus kept ("INPUT" -> "INPUT")
ok   SideSheet, form in edit: typed kept ("livestate-mwxkn1c6-0 typed while live" -> "livestate-mwxkn1c6-0 typed while live")
ok   SideSheet, form in edit: nothing typed is lost
ok   no page errors
8 checks failed
exit 1
```

### Method

All 73 panes were also walked with a probe that selects an inner tab,
scrolls, focuses and types, and compares after 6 s of pushes; only the
overviews changed (and only once their 15 s / 30 s reload came). A second
walk of seven overviews over 36 s reproduced the reset on the Overview
(Gone → New) and the lost focus on every overview with an attention line.

## Defect 2: the topology is slow and not as designed

Profile, method, results per size and the verified causes are in
[docs/design/topology/perf.md](topology-performance-profile.md); the script is
`scripts/ui-topology-perf.mjs`.

Summary (three fixtures added for it: 10 network devices; 5 switches, 40
access points, 400 clients; 40 switches in 3 buildings, 2,000 clients):

* Not slow in the measured sense at these sizes, even at 4x CPU: first
  render 165 to 203 ms cold (416 to 499 ms at 4x), 60 fps while panning and
  zooming, no long task in a minute of live updates, heap level at 8 to
  10 MB after 300 updates (one hour extrapolated: under 11 MB).
* Verified: every update, selection, opened group and address change
  fetches the graph, runs the whole layout on the main thread and replaces
  every Cytoscape element (`topology.js:281`, `:311`, `:342`, `:567`,
  `:379`); cheap now (about 1 to 6 ms) but a full rebuild each time.
* Refuted: clients and access points are counted per switch on the server
  (`internal/topograph/topograph.go:842`); no force layout (`preset`,
  `topology.js:334`); no edge labels in Physical until a focus or search
  (`topolayout.js:648`); no node moves on live data.
* Found: Cytoscape's render loop runs 60 times a second from the first time
  the map is opened until the tab closes, on every page, because the
  instance is destroyed only when the view or search changes
  (`topology.js:291`); idle main-thread time on Flows goes from 0.1 s to
  0.6 s per minute after visiting the map, and is 4.3 s per minute on the
  map with nothing changing.
* Not as designed: the scale map opens at 0.48 zoom with 6 px names (the
  budget keeps the Data centre's floor open in one row); the inspector lies
  over half the map instead of beside it; the minimap shows only when part
  of the map is out of view; opening a group keeps the viewport; no site
  picker or time range; dragging (T7) not built.
