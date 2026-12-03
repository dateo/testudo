---
type: Design Rule
title: "ChartPanel"
description: "A card holding one chart that answers one question; fixed height, title, unit, time frame, and a state for every situation."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# ChartPanel

A card holding one chart that answers one question; fixed height, title, unit, time frame, and a state for every situation.

- Head: title (`section-title` at 14px), meta in `caption` with **unit and time frame**, panel menu (view as table, export PNG/CSV, pin to dashboard).
- Heights are fixed per row: `h-chart` (300px) or `h-tall` (380px). A panel never shrinks to its content, so rows stay aligned and Overviews look complete.
- Colours: `chart-1`…`chart-8` for categories in a stable order per zone/interface; `verdict-*` for allow/block series; gridlines `chart-grid`. No gradients beyond a 14% area fill, no 3D, no pies over five slices.
- **Change markers**: committed change sets, failovers and restarts as dashed vertical lines with a marker; hover shows who and what.
- **States keep the panel size**: loading › skeleton of the chart's shape; no data › `state` box saying why and the one action that fixes it ("Turn on logging"); short history › "Collecting since 10:31"; error › cause and Retry. Never an empty white card.
- Click on a series, bar or Sankey link opens the matching filtered table.
- Engines (Testudo): uPlot for time series, d3-sankey for paths, Cytoscape for topology; all styled from these tokens.

**Accessibility and data** (from the UI/UX Pro Max chart rules):
- Pick the chart by the data: trend → line, comparison → bar, flow → Sankey, distribution over time → heatmap; no pie or donut beyond five slices.
- Legends sit next to the chart and toggle series on click; tooltips show exact values and work with the keyboard (focusable points, bars and links), not on hover only.
- Every chart has an `aria-label` with its key finding ("Blocked connections rose 41% after 14:02") and "View as table"; sortable tables set `aria-sort`.
- Series that must be told apart differ in lightness or pattern (dashed, dotted), not hue alone; data lines 3:1 against the ground, labels 4.5:1; gridlines stay `chart-grid`.
- More than 1,000 points are aggregated server-side with drill-down; axes are labelled with units, ticks thinned instead of rotated.
- Numbers and times on axes through `Intl`; export CSV and PNG from the panel menu.
- "Live" appears only with the time of the last update and turns into a stale state ("Paused · last 14:02") when updates stop.
