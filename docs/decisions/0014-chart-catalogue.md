---
type: Architecture Decision
title: "ADR 0014: One chart module with a fixed catalogue"
description: "Charts live in two places: the dashboard (charts.js, uPlot) and the Sankey on the Flows page (app.js, d3-sankey)."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-23T07:51:14Z"
generated: { by: docs-agent/1, at: 2026-11-23T07:51:14Z }
---

# ADR 0014: One chart module with a fixed catalogue

Status: accepted, 2026-11-22. Extends ADR 0005.

## Context

Charts live in two places: the dashboard (`charts.js`, uPlot) and the
Sankey on the Flows page (`app.js`, d3-sankey). Most pages have none. The
brief asks for an Overview of four to eight charts on every main page
with the dashboard's range, cursor, change markers and drill-down, and
for consistent colours, units, empty states and exports.

## Decision

**A module `chart.js`** that every Overview uses, with this catalogue
and these engines:

| Type | Engine |
| --- | --- |
| Time series: line, stacked area, bars over time | uPlot (vendored) |
| Top-N bars, utilisation bars and gauges | our own SVG (a few dozen lines; no library) |
| Sankey | d3-sankey (vendored) |
| Heatmap (zone × zone, hour × day) | our own SVG grid |
| Status grid and status band (ports, tunnels, link state over time) | HTML/CSS |
| Sparkline in table cells | uPlot in sparkline mode, or SVG polyline for under 60 points |
| Small multiples | repeated time series sharing one scale |
| Geo map (optional, later) | d3-geo + Natural Earth 1:110m (public domain), vendored only when built; this ADR is extended then |

Rules every chart follows, enforced by the module rather than by each
page:

* **Range and cursor** from one store per page (15 min, 1 h, 24 h, 7 d,
  custom), shared with the dashboard; one cursor across the page's time
  series; change markers from the change history on every time axis.
* **Units and frame** always printed (bit/s, sessions, %; "last 1 h").
* **Colours from tokens**: verdict (allow, drop, reject), severity, and
  zones — each zone gets a stable colour from an 8-token palette in
  creation order, the same on every chart; light and dark themes.
* **States**: skeleton while the first answer is out; *no data*
  (distinct from zero); *collecting since …* when the history is shorter
  than the range; the *not enabled* empty state when the data needs a
  collector that is off.
* **Accessibility**: "view as table" for every chart; legends are
  buttons that toggle series; tooltips give exact values and absolute
  time.
* **Export**: PNG and CSV of what is drawn.
* **Click-through** carries the filter (a bar of "Top blocked sources"
  opens Logs filtered to that source and range).
* **Pin**: any chart can be pinned to the dashboard; a pin stores the
  chart id and its filter, per user.
* No 3D, no decorative gradients, no pie with more than five slices.

**Data**: series come from `GET /api/v1/metrics/series` (today's
`/api/series` moved and extended); top-N and matrices from the log store
(ADR 0011) or from live counters. A chart declares what it needs; the
module asks once per range change.

## Consequences

* No new library now; the geo map adds d3-geo (ISC) and the Natural Earth
  file when it is built.
* `charts.js` (dashboard) and the Sankey move into the module; the
  dashboard keeps its look.
* Each area's *new* data (DHCP, DNS, NTP, LB, system) needs a collector;
  the catalogue does not wait for them, their charts show *not enabled*
  until then.

## As built (2026-11-23)

* `chart.js` (window.Charts): `range(key)` is one store per page, kept in
  the user's preferences (`<key>:range`) and the address (`?range=`);
  `picker`, `panel` (title, unit, link, and the tools Table and CSV for
  what is drawn), `timeseries` (uPlot, change marks from the history, a
  shared cursor per page, stacked areas, "collecting since" when the
  history is shorter than the range, the empty and failed states),
  `bars` (top-N, our own markup, each bar a link carrying its filter) and
  `gauge` (share of a limit, warning from 80 %, critical from 95 %).
* Overviews so far: Traffic (per-interface throughput, protocol mix, top
  talkers and services from the live stream, the way to the Sankey) and
  Sessions (the table now, concurrent sessions and table use over time,
  by state and protocol). The Sankey stays first on Flows, where it
  filters the flow table.
* Series still come from `/api/series`; the move to
  `/api/v1/metrics/series` and the dashboard's own charts onto the
  module come later. Not yet: heatmaps, status grids and bands, small
  multiples, sparklines in cells, pins of single charts, PNG export,
  zone colours, and the Overviews of the other areas (most need the log
  store, ADR 0011, or new collectors).
