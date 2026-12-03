---
type: Architecture Decision
title: "ADR: topology renderer, updates and layout (prompt 14, part C, step 2)"
description: "At the sizes measured the map is not slow by the brief's metrics: first render 165–203 ms cold (416–499 ms at 4x CPU), 60 fps pan and zoom, no long task in a minute of live updates, heap levelling at 8–10 MB."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-26T15:16:06Z"
generated: { by: docs-agent/1, at: 2026-11-26T15:16:06Z }
---

# ADR: topology renderer, updates and layout (prompt 14, part C, step 2)

Status: **approved 2026-11-26** with the recommended answers to QR1–QR3;
built except T7 (see As built). Context: [perf.md](../references/audits/topology-performance-profile.md) (the before numbers, measured on
three new fixtures up to 40 switches, 78 access points and 2,000 clients)
and [adr-topology.md](0025-topology.md). Extends that ADR; T7 (drag) stays
as decided there.

## What the measurements say

At the sizes measured the map is **not slow** by the brief's metrics:
first render 165–203 ms cold (416–499 ms at 4x CPU), 60 fps pan and zoom,
no long task in a minute of live updates, heap levelling at 8–10 MB.
Clients are counted per switch on the server and the layout caps shapes at
60, so the scale site draws 88 elements (347 with everything open).

What costs is constant work and the drawing:

* **The render loop never stops.** Cytoscape keeps a 60 Hz
  `requestAnimationFrame` loop from the first visit until the tab closes,
  because the instance is destroyed only when the view or search changes.
  Idle main-thread time on Flows rises from 0.1 to 0.6 s per minute after
  visiting the map; on the idle map it is 4.3 s per minute.
* **Everything is a full rebuild.** A live update, a click, opening a
  group and any address change fetch the graph, rerun the layout and
  replace every element (1–6 ms now; it grows with the graph).
* **The drawing differs from the drafts:** the scale map opens at 0.48
  zoom with 6 px names; the inspector covers half the map; the minimap
  hides; opening a group keeps the viewport; no site picker or time range.

## R1. Renderer: keep Cytoscape

**Decision (QR1).** Keep Cytoscape and fix how it is used. A custom SVG
renderer would remove the render loop and give DOM nodes for
accessibility, but it is a rewrite of pan, zoom, hit testing, the
minimap and edge routing for no measured speed gain. Revisit if the
after-measurement of R2 still fails the idle budget, or if the
accessibility layer (R6) cannot be done beside the canvas.

## R2. Lifecycle: no work when nobody looks

* The Cytoscape instance is destroyed when the topology pane is left
  (and when the tab is hidden, `visibilitychange`) and created again on
  return from the cached graph and positions, with the viewport restored
  from the URL (`?z=&x=&y=`).
* Budget: idle main-thread time on any other page after visiting the map
  equals a tab that never opened it (within 10 %). On the idle map: under
  1 s per minute at 1x; if Cytoscape cannot be held below that while
  shown, the renderer is set to render only on change
  (`autoungrabify`, no animation, a throttled `cy.renderer()` notify) and
  the after-measurement decides R1 again.

## R3. Updates: structure versus data

* A live update fetches the graph and **diffs** it against the shown one.
  When the structure (node IDs, groups, edges, collapsed state) is the
  same, it sets data on existing elements in one `cy.batch` (traffic,
  counts, link state, badges); no layout, no remove/add. Only a changed
  structure reruns the layout, and nodes that exist in both keep their
  positions.
* Selecting, focusing and searching change classes only: no fetch, no
  layout. Opening a group relayouts that group's subtree and **fits the
  view to the opened group** (draft).
* `hashchange` refetches only when the view, site or time range changes.
* Live updates are coalesced to at most **2 per second**.

## R4. Layout off the request path, worker when needed

`topolayout.js` is already a pure function of graph and options. It
stays on the main thread while it is cheap (0.3–5 ms today); a
performance test fails when it exceeds **8 ms at 4x CPU** on
`perf-scale` with every group open, and the answer to that failure is to
run the same module in a Worker (QR2). Positions are cached per graph
structure and per user, which is also where T7's dragged positions go.

## R5. The drawing as drafted

* **Readable on open.** The budget loop also checks the fitted size: it
  collapses groups until node names are at least 10 px at the fitted zoom
  (the scale site opens with all buildings collapsed, as drafted).
* **Inspector beside the map**: the map narrows to the left of the
  SideSheet instead of lying under it.
* **Minimap always shown**, bottom left.
* **Site picker and 1 h / 24 h / 7 d** above the map; traffic on links
  for the range.
* T7 drag as in adr-topology.md, stored with R4's cached positions.

## R6. Budgets (layer 10 of the test ADR)

On `perf-small`, `perf-normal`, `perf-scale` and `perf-scale` all open, at
1x and 4x CPU, run nightly as the median of three:

| Metric | Budget |
| --- | --- |
| First render from cache | < 400 ms (4x) |
| Pan and zoom | 60 fps, worst frame < 33 ms (4x) |
| Live minute at 2 updates per second | no long task > 50 ms |
| One data-only update | no layout, no element added or removed |
| Heap over a 60 min soak | < 16 MB, no growth after minute 5 beyond 1 MB |
| Idle after leaving the map | as a tab that never opened it (±10 %) |
| Node names at fitted zoom | ≥ 10 px |

`scripts/ui-topology-perf.mjs` becomes `tests/e2e/perf/topology.spec`;
the fixtures stay in `internal/topograph/fixtures.go`. A keyboard and
screen reader list of nodes and links beside the canvas (the canvas is
`aria-hidden`) is checked by the accessibility layer.

## Order of work (after approval)

R2 (lifecycle, idle budget) → R3 (diff updates, class-only focus,
coalescing) → R5 (readable on open, inspector beside, minimap, fit on
open) → site picker and range → R6 specs → R4 worker only if its test
fails → T7.

## Questions for approval

* **QR1 Renderer.** Recommended: keep Cytoscape, fix lifecycle and
  updates (R1–R3); decide again on the after numbers. Alternative: an SVG
  renderer now.
* **QR2 Worker.** Recommended: layout stays on the main thread behind an
  8 ms budget test, Worker only on breach. Alternative: Worker from the
  start (constant message cost, no measured need).
* **QR3 Positions.** Recommended: cache positions per user and graph
  structure on the server (Prefs), shared with T7. Alternative: in the
  browser only (lost on another machine).

## As built

Numbers in [perf.md](../references/audits/topology-performance-profile.md), "Results (after)". All R6 budgets pass at
1x and 4x CPU on the three fixtures.

1. **R2 lifecycle:** the Cytoscape instance is destroyed when the pane is
   left (a class observer on the pane, `testudo:pane`) and when the tab is
   hidden; it is made again from the cached graph, with the viewport from
   the address (`?z=&x=&y=`, by `replaceState`). Flows after the map now
   costs what it costs without it (+2 %). **Not met:** the idle map itself
   (about 3 s a minute above the page's baseline): Cytoscape's render loop
   cannot be stopped while it shows. Per R1 the renderer stays; an SVG
   renderer is the answer if this matters on real hardware.
2. **R3 updates:** every redraw patches the elements (`patchElements`):
   what stays keeps its identity and only its data, position and classes
   change; a data-only update adds and removes nothing (checked). The
   layout function still runs on a focus or a click (it is pure and takes
   0.3 to 3 ms); no fetch happens for them. Live updates are coalesced to
   two a second, and Pause in the top bar holds them.
3. **R4:** no Worker: with everything open on `perf-scale` the layout
   takes 1.4 ms (6.1 ms at 4x), inside the 8 ms budget.
4. **R5:** the budget loop also collapses groups until names are at least
   10 px when fitted (worked out once per graph, opened groups and page
   width, so a focus or the inspector collapses nothing); the scale site
   opens with every building collapsed at zoom 1. The inspector sits
   beside the map (the map narrows); the minimap always shows; opening a
   group fits the view to it.
5. **Site picker and range:** `GET /api/v1/topology?site=&range=now|1h|24h|7d`.
   Another site's map is drawn from the model only and says so (this node
   observes its own site); a range averages the interfaces' throughput
   from the series store. Fixtures ignore the range.
6. **T7 (drag, positions per user, Re-layout): not built.** The layout
   routes every edge as fixed orthogonal segments; a node moved after the
   layout breaks its routes, and routing around a placed node needs the
   layout to take fixed places as input. QR3 (positions kept in the
   user's preferences) applies when it is built.
7. `scripts/ui-topology.mjs` checks "the minimap is shown" (it checked
   the old hiding before); 36 of 36 checks pass.
