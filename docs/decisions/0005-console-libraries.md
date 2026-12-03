---
type: Architecture Decision
title: "ADR 0005: Libraries and structure of the web console"
description: "The console grows from a visibility tool into an enterprise firewall console: a navigation by task, one pattern for every object of the model, a rule table by zones, wizards, a topology and live charts."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-22T02:41:21Z"
generated: { by: docs-agent/1, at: 2026-11-22T02:41:21Z }
---

# ADR 0005: Libraries and structure of the web console

Status: accepted.

## Context

The console grows from a visibility tool into an enterprise firewall
console: a navigation by task, one pattern for every object of the model,
a rule table by zones, wizards, a topology and live charts. It is vanilla
JavaScript embedded in the binary, with no build step and no CDN, behind a
strict Content-Security-Policy (`script-src 'self'`, no `eval`). Forms are
generated from the model's schema (`ui.json`). A terminal UI and a command
line come later, so logic stays behind `/api/v1` and `/api/live`.

The candidates were weighed on five things: can it be vendored as one
file, does it work offline and under the CSP, its licence, its size, and
whether it is maintained.

## Decision

| Need | Choice | Why | Not chosen |
| --- | --- | --- | --- |
| Time series | **uPlot** 1.6 (MIT, ~50 KB) | fast with thousands of points, canvas, no dependencies, one file; a chart never blocks the page | Apache ECharts (Apache-2.0, ~1 MB): heatmaps and gauges would be easier, but its size is twenty uPlots; the heatmap of rule hits is a table with coloured cells instead |
| Topology | **Cytoscape.js** 3.30 (MIT) with the built-in `cose` and `breadthfirst` layouts | graph model with selection, filtering and styling; layouts without an extension; works under the CSP | vis-network (physics only, harder to keep stable), AntV G6 (larger, more moving parts); dagre/ELK extensions are not needed for zones, interfaces and sites |
| Sankey | **d3-sankey** (kept) | already vendored | |
| Components | **own design tokens and a few components** (pills, tabs, drawers, wizard, virtual table) | the console's look is already token-based; a web component library (Shoelace/Web Awesome, Carbon) would bring a second styling system and shadow DOM that the schema forms would have to cross | Carbon's data table and Shoelace's dialogs were read as references |
| Tables | **own virtualised table** | rows are fixed height; rendering the visible window of 10,000 rows is a few dozen lines; no grid library fits the CSP and the schema forms without adapters | AG Grid Community (MIT, large), Tabulator (MIT) |
| Framework | **none** | the cost of a React or Vue rewrite (a build step, a second dependency tree, rewriting 4,000 lines of working views) is not justified by what the console does; the views become modules with one shared shell | |

Every vendored file sits under `internal/web/assets/vendor/` with its
licence and is listed in `docs/THIRD_PARTY.md`.

## Structure

* **The shell** (`index.html`, `app.js`): the navigation by task (Monitor,
  Policy & Objects, Threat Intel & Services, Network, VPN & Fabric, Load
  Balancing & Ingress, Identity & Access, Integrations, System), the
  context bar (scope, search, pending changes, health, user) and the
  theme and density switches.
* **The object pattern** (`config.js`): one list and one detail for every
  kind, generated from `ui.json`, with references and history from the API.
* **Pages with their own views** (dashboard, flows, topology, rule table,
  wizards) use the shell's helpers and the same API.

## Schema extensions

Forms stay generated. The `ui` struct tag gains keys the generator copies
to `ui.json`, so the model describes its forms:

* `group=` (exists): a field set; fields of a group named `Advanced` are
  shown collapsed.
* `columns` (per kind, in the console's map until a tag carries it): the
  columns of the list.

Wizards are compositions of generated forms plus summary steps; they make
one change set that is committed and confirmed as one change.

## New API

* `GET /api/v1/references/{kind}/{id}`: the objects this one uses and the
  ones that use it (from the model's references), for the References tab
  and for safe deletes.
* `GET /api/v1/policy-lookup?src=&dst=&port=&proto=`: which filter rule a
  connection meets first, from the model.
* `GET /api/v1/services/catalog`: the built-in service names (port to
  name), read-only.

## Consequences

* No build step, no network at run time, the CSP stays as it is.
* About 400 KB of vendored code for uPlot and Cytoscape, loaded only by
  the pages that use them.
* The console's look stays one system: tokens for colours, spacing, type
  and severity, light and dark, comfortable and compact.
