---
type: Design Rule
title: "OverviewPage"
description: "The one template of every overview: the home Overview, Sites and each area's Overview tab."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# OverviewPage

The one template of every overview: the home Overview, Sites and each area's Overview tab. A page is rendered from its **definition** (data, not code: `internal/overview/defs/<area>.json`) and **one answer** from the server (`GET /api/v1/overviews/<area>?scope=&range=`), then kept live.

- **Header**: the group as a breadcrumb (`caption`), the title (`page-title`), then on the right "Updated hh:mm:ss" (turning into "Not updated since …" in `warning` when updates stop), the scope picker (one site or All sites; shown only when there is more than one site), the time range (SegmentedControl: 1 h, 24 h, 7 days, Custom with a from–to popover) and the area's one main action. Scope and range live in the address and apply to every part of the page.
- **Attention line**: one line, only this scope's open problems, each a link with its icon and words, most urgent first; what does not fit becomes "+N more". Nothing wrong: one green line with the definition's `normal` words ("All normal").
- **KPI row**: exactly four KpiTiles. Each figure has its unit and a comparison or limit in its foot ("usual for Monday 14:00", "of 262,144"); the whole tile leads to the filtered list, with scope and range carried over. A figure that cannot be read shows "–" and says why; one with too little history says "Collecting since …".
- **Panel rows**: at most two, spans adding to 12 (8+4, 6+6, 12), equal heights per row. Kinds: timeseries (ChartPanel), bars, table, list (one line of context and one action per item, no charts inside), sites, status, tabs, matrix, sankey, map, grid. Every panel has its states, keeping its size: data, empty (the reason, and the action that fixes it), collecting, error.
- **Quiet state**: a definition may name quiet rows; when the attention line is empty they replace the first rows (the Overview's Coming up and Resolved).
- **Behaviour**: first paint from one request; refreshes every 30 s while shown and on a pushed update (at most every 15 s), keeping the old figures marked while the new ones come (LoadingStates); skeletons only after 300 ms. Every KPI, item, row and chart point drills down with scope and range kept.
- **Wall mode** (`OverviewPage.mount(pane, area, { wall: true })`, ADR O6): the same page without the range, scope and main action, without drill-down links or item actions, in the Wall type styles, refreshing every 30 s whether shown or not; `/console/wall` mounts one per overview of the display and turns through them.
- **Adding an area** means adding a definition and, where its data is new, its sources on the server; never a hand-written page.
