---
type: Reference
title: "Topology: performance profile and drawing against the drafts (r14 audit)"
description: "--topology-fixtures; each also carries the Logical draft's model):"
status: deprecated
tags: [moved]
timestamp: "2026-11-26T15:36:04Z"
generated: { by: docs-agent/1, at: 2026-11-26T15:36:04Z }
---

# Topology: performance profile and drawing against the drafts (r14 audit)

Status: audit, no fix; the "before" numbers. Reported: the topology is slow
and not as designed. Script: `scripts/ui-topology-perf.mjs`. Fixtures:
`perf-small`, `perf-normal`, `perf-scale` in `internal/topograph/fixtures.go`
(added for this profile beside the drafts' scenarios). Code references are to
`internal/web/assets/` unless a path says otherwise.

## Method

* **Fixtures** (Physical view, built into the binary, served with
  `--topology-fixtures`; each also carries the Logical draft's model):

  | Fixture | Network devices | Clients | Buildings |
  | --- | --- | --- | --- |
  | `perf-small` | 10: a core, 3 access switches, 6 access points (plus the HA pair) | 45 | 1 (3 floors) |
  | `perf-normal` | 5 switches (a core, 4 access), 40 access points (plus the HA pair) | 400 | 1 (4 floors) |
  | `perf-scale` | 40 switches (a core, 39 access), 78 access points (plus the HA pair) | 2,000 | 3 (8 floors) |

* **Live data.** The map reloads its graph every 30 s (`topology.js:570`,
  skipped for a fixture) and on `testudo:infra-changed` (`topology.js:568`),
  both through `show({ reload: true })` (`topology.js:281`). The script
  dispatches that event and answers the reload through Playwright's
  `page.route` with the fixture's graph changed as live data changes it:
  traffic on every link, clients per switch going up and down, a core
  uplink going down and up. The console's own live stream (`/api/live`, a
  patch about every second) runs as usual throughout.
* **First render:** from setting the address to the first frame painted
  after Cytoscape holds the nodes. Cold is the first map of the tab
  (Cytoscape and the icon sprite load); warm is the median of three
  rebuilds (another view in between).
* **Frame rate:** `requestAnimationFrame` intervals during two rounds of a
  mouse drag on the map (pan) and 20 wheel steps in and out (zoom).
* **Long tasks:** `PerformanceObserver('longtask')` over one minute of live
  updates at the real period (30 s, two updates) and at 2 s (30 updates);
  main-thread time from CDP `Performance.getMetrics` (`TaskDuration`,
  `ScriptDuration`) over the same minute, for the whole page.
* **Update time:** from the event to the painted frame after the new layout.
  The probe polls once a frame, so the figure is quantised to frames (about
  17 to 33 ms of it is waiting for frames); the work itself is the fetch,
  the layout (`TopoLayout.layout` timed by wrapping it) and the element
  replacement (`cy.batch` timed by wrapping it).
* **Heap:** CDP `Runtime.getHeapUsage` after `HeapProfiler.collectGarbage`,
  once a minute during a 10-minute run with an update every 2 s (300
  updates, the three fixtures side by side in their own browser contexts).
  The target metric is one hour; **the one-hour figures are extrapolated**
  from the least-squares trend of minutes 1 to 10, both for one hour of
  real live data (120 reloads, fewer than this run made) and for one hour
  at this run's rate (1,800 reloads).
* **Stability:** positions of every node before and after each kind of
  update; whether the viewport and the Cytoscape instance survive and
  whether the elements are replaced.
* **Idle cost:** CDP main-thread time over 30 s with no input and the live
  stream blocked, on the map, on Flows after the map was open, and on Flows
  in a tab that never opened the map; `requestAnimationFrame` callers
  counted by wrapping the function.

## Environment

AMD Ryzen AI 7 PRO 350 (16 threads), 29 GB, Linux 7.0; Playwright's
headless Chromium 159.0.8154.6 (software compositing), viewport 1440 x 900;
console `testudo web --privsep=false --topology-fixtures` from this tree on
the same machine (loopback). Each run also repeated at **4x CPU throttling**
(CDP `Emulation.setCPUThrottlingRate`) as a stand-in for a slow laptop.
Headless Chromium caps frames at 60 per second.

## Results (before)

Physical view as it opens (fitted). Columns: 1x CPU / 4x CPU.

| Metric | perf-small | perf-normal | perf-scale |
| --- | --- | --- | --- |
| First render, cold (ms) | 183 / 499 | 203 / 416 | 165 / 468 |
| First render, warm (ms) | 40 / 108 | 32 / 104 | 44 / 124 |
| of it: graph request / layout (ms, warm) | 4.6 / 0.3 | 2.8 / 0.4 | 5.2 / 0.9 |
| Pan and zoom (fps; worst frame ms) | 60; 16.8 / 60; 16.8 | 60; 16.8 / 60; 16.8 | 60; 16.8 / 60; 16.8 |
| Live minute at 30 s: long tasks | 0 / 0 | 0 / 0 | 0 / 0 |
| Live minute at 2 s: long tasks | 0 / 0 | 0 / 0 | 0 / 0 |
| One update: layout + element replacement (ms, median) | 0.5 + 0.3 / 1.7 + 1.3 | 0.5 + 0.4 / 1.9 + 1.4 | 0.9 + 0.5 / 3.6 + 2.3 |
| One update to the painted frame (ms, median; frame-quantised) | 29 / 37 | 29 / 38 | 32 / 46 |
| Main thread busy per minute, whole page, live (ms) | 4,722 / 12,451 | 4,560 / 12,772 | 4,771 / 12,463 |
| of it: script (ms) | 379 / 685 | 374 / 708 | 341 / 710 |
| JS heap: start → 10 min (MB) | 6.66 → 8.34 | 6.74 → 8.45 | 7.23 → 9.04 |
| Heap trend after minute 1 (KB per update) | 0.84 | 0.81 | 1.11 |
| Heap at 1 h, extrapolated: real live data / this rate (MB) | 8.3 / 9.6 | 8.5 / 9.6 | 9.0 / 10.7 |
| Cytoscape elements drawn (nodes + edges) | 36 (28 + 8) | 44 (34 + 10) | 88 (68 + 20) |
| of them: node boxes, frames, texts, labels, edges | 8, 0, 16, 4, 8 | 10, 0, 20, 4, 10 | 20, 2, 40, 6, 20 |
| Graph nodes / groups collapsed | 8 / 0 | 10 / 0 | 20 / 2 |
| Edge labels unfocused / focused | 0 / 9 | 0 / 11 | 0 / 18 |
| Orthogonal edges | 8 of 8 | 10 of 10 | 20 of 20 |
| Fitted zoom (node names on screen) | 1.0 (12.5 px) | 1.0 (12.5 px) | 0.48 (6 px) |
| Nodes moved by an update (same, traffic, clients, link down) | 0, 0, 0, 0 | 0, 0, 0, 0 | 0, 0, 0, 0 |
| Viewport kept / elements replaced on every update | yes / yes | yes / yes | yes / yes |
| Select a node to painted focus (ms) | 33 / 61 | 33 / 60 | 32 / 98 |
| Cytoscape renders in 5 s idle | 0 | 0 | 0 |

`perf-scale` with every group and "more" opened (the operator's worst
case): 347 elements (80 graph nodes, 11 frames); opening 32 ms / 130 ms,
an update 42 ms / 117 ms to the frame, 60 fps / 59.7 fps (worst frame
33 ms at 4x), fitted zoom 0.15 (names 1.9 px). The small and normal sites
have nothing to open.

Idle main-thread time per minute, live stream blocked, 1x CPU (perf-scale):

| Page | Tasks (ms/min) | Script (ms/min) |
| --- | --- | --- |
| Flows, tab never opened the map | 97 | 12 |
| Flows, after the map was open | 616 | 177 |
| The map, nothing changing | 4,325 | 270 |

The heap levels off after the first minute (perf-scale: 8.71, 8.85, 8.86,
8.80, 8.86, 8.96, 8.96, 8.97, 9.03, 9.04 MB at minutes 1 to 10); the
remaining trend of about 1 KB per update is within what the probes
themselves keep (one timing per update) and is not a leak at this
resolution.

## Causes: verified, refuted, found

| Probable cause | Verdict | Evidence |
| --- | --- | --- |
| Graph rebuilt or layout rerun on every live update | **True, but cheap at these sizes.** Every update fetches the graph, runs the whole layout and replaces every Cytoscape element; so do a selection, an opened group and any change of the address | `show({ reload: true })` (`topology.js:281`) → `fetchGraph` → `paint` (`:310`) → `compute` (`:311`, `:118`) → `cy.batch(() => { cy.elements().remove(); cy.add(els); })` (`:342`); `hashchange` → `show()` (`:567`); `select` → `paint` (`:375`, `:379`); `activate` → `show()` (`:371`). Measured: elements replaced on 100% of updates; layout plus replacement 0.8 to 1.4 ms (1x), 3 to 6 ms (4x); no long task |
| Too many elements: every client or MAC a node | **False.** Clients and access points are counted per switch on the server; a budget of about 60 shapes and 8 per row collapses groups | `internal/topograph/topograph.go:842` (one counted edge group per switch from the MAC tables, `:844`); `topolayout.js:36` (`BUDGET = 60, MAX_ROW = 8, MAX_WIDE = 12`). 2,000 clients and 78 access points draw as 20 graph nodes, 88 elements |
| Continuous force layout or animation | **Layout: false. Render loop: true.** The layout is `preset` from `topolayout.js`, nothing moves and Cytoscape draws 0 frames when idle; but Cytoscape's renderer keeps a `requestAnimationFrame` loop at 60 per second while the map shows and **after the operator leaves it**, because the instance is destroyed only when the view or search changes | `topology.js:334` (`layout: { name: 'preset' }`); `cy?.destroy()` only at `topology.js:291`, `:300`, `:320`; nothing on leaving the pane (`topology.js:566` only opens). Measured: 60 rAF callbacks per second from `vendor/cytoscape.min.js` on the map, on the Overview and on Flows after the map; idle main thread 4.3 s per minute on the map, 0.6 s on Flows after the map against 0.1 s before it (6x) |
| Labels on all edges | **False in Physical** (port names only on focused, searched or Port names; 0 edge labels unfocused). In Logical every vertical link has its interface name, as the Logical draft asks (L8) | `topolayout.js:648` (`show = o.ports || e.onPath || e.focused || graph.view === 'logical'`) |
| Layout on the main thread | **True, but small.** No worker; the layout runs in `paint` on the main thread | `topology.js:118`, `:311`; 0.3 to 5 ms (1x), up to 14 ms cold at 4x |
| Positions change when live data arrives | **False.** 0 nodes moved under traffic, client and link-state changes; viewport kept | `topology.js:341` ("keep the viewport"); measured |
| Whole-page live work | **Found.** The console's main thread is busy 4.4 to 4.8 s per minute (12.5 s at 4x) while the map shows, independent of the topology's update period (30 s and 2 s give the same) | the Cytoscape render loop above, plus the console's live stream (`app.js:1839`, a patch every second) |

So at these sizes the map is not slow in the measured sense: it opens in
under 0.5 s cold even at 4x CPU, pans at 60 fps, never blocks the main
thread for 50 ms and does not grow. What costs is constant: the render
loop that never stops once the map has been opened, and a full rebuild of
the elements for every update, click and address change. What reads as
"slow" at scale is mostly the drawing (next section): the scale map opens
at 0.48 zoom with 6 px names, and every click redraws the whole map.

## Results (after ADR R1–R6)

Same machine, method and fixtures; `scripts/ui-topology-perf.mjs` now
also measures idle cost and checks the budgets (`TOPO_BUDGETS=fail` exits
1 on a breach). Columns: 1x CPU / 4x CPU.

| Metric | perf-small | perf-normal | perf-scale |
| --- | --- | --- | --- |
| First render, cold (ms) | 165 / 423 | 155 / 431 | 160 / 466 |
| First render, warm (ms) | 34 / 107 | 37 / 110 | 38 / 105 |
| Pan and zoom (fps; worst frame ms) | 60; 16.8 / 60; 16.8 | 60; 16.8 / 60; 16.8 | 60; 16.8 / 60; 16.8 |
| Live minute at 2 s: long tasks | 0 / 0 | 0 / 0 | 0 / 0 |
| One data-only update: elements removed or added | 0 | 0 | 0 |
| One update: layout + element patch (ms, median) | 0.5 + 0.3 / 1.6 + 0.8 | 0.6 + 0.3 / 1.6 + 0.9 | 0.8 + 0.2 / 2.9 + 0.8 |
| Fitted zoom (node names on screen) | 1.0 (12.5 px) | 1.0 (12.5 px) | **1.0 (12.5 px)**, was 0.48 (6 px) |
| Cytoscape elements drawn | 36 | 44 | 23 (all buildings collapsed, as drafted) |
| Everything open: layout (ms) | – | – | 1.4 / 6.1 (budget 8 ms: no Worker needed) |
| Select a node to painted focus (ms) | 33 / 57 | 31 / 63 | 34 / 63 |
| JS heap, 10 min with an update every 2 s (MB) | 6.6 → 8.1 | 6.7 → 8.1 | 6.7 → 7.9 |
| Heap at 1 h at that rate, extrapolated (MB) | 9.7 | 9.4 | 9.6 |
| Minimap | shown | shown | shown |
| Inspector | beside the map | beside the map | beside the map |

Idle, perf-scale, 30 s each, main thread per minute, live stream on
(it costs about 1.4 s a minute on every page):

| Page | Before | After |
| --- | --- | --- |
| Flows, map never opened | 97 ms (stream blocked) | 1,408 ms |
| Flows after the map | 616 ms (stream blocked), 6x | 1,439 ms (+2 %), Cytoscape stopped |
| The idle map | 4,325 ms | 4,496 ms |

The map no longer costs anything once the operator has left it (the
instance is destroyed and made again from the cached graph and the
viewport in the address). While the map is shown, Cytoscape's render loop
still runs about 3 s a minute above the page's baseline: it has no
supported way to stop between frames, so the "< 1 s a minute on the idle
map" goal of ADR R2 is not met; R1 says to decide again on these numbers.

## The drawing against the drafts

Drafts: `Topology-Physical.dc.html`, `Topology-Scale.dc.html`,
`Topology-Logical.dc.html` (screenshots in `screenshots/`); decisions in
`adr-topology.md`. Checked on the three fixtures.

| Draft | Built | Where |
| --- | --- | --- |
| Layers WAN → firewalls → core → access → edge, labelled on the left | As drawn: Firewalls, Core, Access, Edge rank labels, HA pair as one node at the top | `topolayout.js:625`; screenshots of the run |
| Orthogonal edges with rounded corners | As drawn: 100% of edges axis-aligned, `round-segments` | `topology.js:223` (`edge.bent`); measured |
| Groups by building and floor, collapsed with counts and problem badges | As drawn, but the scale map opens with the Data centre's floor open (8 switches and "more" in one row) next to two collapsed buildings, so the fitted map is 0.48 zoom with 6 px names; the draft opens all buildings collapsed at a readable size | the budget loop (`topolayout.js:152` to `:158`) keeps groups open while they fit 60 shapes and 12 per rank |
| Focus mode: neighbours full, the rest at a third, port names on focused links, "Esc or click empty space" | As drawn: 3 to 8 nodes faded, 9 to 18 port labels on the focused links | `topolayout.js:648`; `topology.js:375` |
| Search: expands only the groups on the path, highlights it, result line with Open port | Built (checked by `scripts/ui-topology.mjs`); not part of this profile | `topology.js:458` (`searchLine`) |
| Minimap bottom left, always | Shown only while part of the map is out of view (hidden on all three fixtures as they open) | `topology.js:242` (`mini.hidden = all`); ADR "As built" 5 |
| Inspector beside the map; the map narrows | The SideSheet lies over the right 560 of the 1,142 px map; the selection is panned into the left part; the map does not narrow | `topology.js:392`, `:395` to `:400`; ADR "As built" 7 |
| Port names only on the focused or searched path | As drawn in Physical; all vertical links in Logical (draft L8) | `topolayout.js:648` |
| Site picker and 1 h / 24 h / 7 d above the map | Missing | ADR "What still differs" |
| Opening a group: the view follows | Opening a group keeps the viewport; with everything open at scale the map runs out of view until Fit (fitted zoom 0.15, names 1.9 px) | `topology.js:371` (`show()` without `fit`) |
| Drag a node, kept per user; Re-layout (T7) | Not built | ADR "As built" 6 |

## Reproduce

```sh
go build -o testudo ./cmd/testudo
./testudo web --listen 127.0.0.1:18791 --storage "$DIR" --db "$DIR/testudo.db" --privsep=false --topology-fixtures
# from a directory where `playwright` resolves:
TESTUDO_URL=http://127.0.0.1:18791 TESTUDO_PASSWORD=… node scripts/ui-topology-perf.mjs
TOPO_CPU_THROTTLE=4 TOPO_SOAK_MINUTES=0 … node scripts/ui-topology-perf.mjs
```

`TOPO_SOAK_MINUTES=60` measures the hour directly instead of extrapolating.
