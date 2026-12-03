---
type: Design Rule
title: "OverviewGrid"
description: "The layout every area Overview uses: a 12-column grid, a fixed KPI row, then chart rows that are always filled edge to edge."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# OverviewGrid

The layout every area Overview uses: a 12-column grid, a fixed KPI row, then chart rows that are always filled edge to edge.

- Grid: `ov` (12 columns, gap `space-4`). Never `auto-fit`/`auto-fill`: they leave orphan cells and ragged rows, which is why Overviews look unfinished.
- **Row 1**: exactly four `KpiTile`s (`s3`).
- **Following rows**: spans in a row must add up to 12. Allowed patterns: 8 + 4, 6 + 6, 4 + 4 + 4, 12. Every panel in a row has the same height class (`h-chart` 300px or `h-tall` 380px).
- Order: the question asked most first. Firewall: verdicts over time, top blocked, zone matrix, top rules. Traffic: throughput, Sankey (12 wide), protocol mix, top talkers.
- A panel whose data is missing keeps its place and shows its state (see ChartPanel); never remove a panel and let the row collapse.
- Global time range in the page header (15 min, 1 h, 24 h, 7 d, custom) applies to every panel; one shared crosshair.
- Below 1100px: KPIs 2 × 2 (`s6`), panels full width (`s12`). Below 700px: one column.
