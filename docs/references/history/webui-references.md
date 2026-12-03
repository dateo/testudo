---
type: Reference
title: "Web console: references"
description: "What the console takes from other design systems and libraries."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T11:40:20Z"
generated: { by: docs-agent/1, at: 2026-11-22T11:40:20Z }
---

# Web console: references

What the console takes from other design systems and libraries. Unless a
row says "code", only the pattern is taken: no source is copied, so no
licence travels with it. A library whose code is used is vendored under
`internal/web/assets/vendor` with its licence, as
[ADR 0005](../../decisions/0005-console-libraries.md) requires.

Allowed for code: MIT, Apache-2.0, BSD, ISC. Studied but never used as
code: anything under AGPL, SSPL, the Elastic License, BSL or a paid tier
(Grafana, Kibana, AG Grid Enterprise, MUI X Pro, react-admin Enterprise,
vendor firewall consoles).

Licences were read from the npm registry on 2026-11-22
(`npm view <package> license`).

| Reference | Licence | What we take | Why | Where it lands |
| --- | --- | --- | --- | --- |
| PatternFly (`@patternfly/react-core`, `react-table` 6.7) | MIT | pattern: the primary–detail layout (list stays, detail beside it); the toolbar anatomy (filters, chips, bulk bar that replaces the toolbar); empty states with one next action; the log viewer's pause and "jump to newest" | the closest system to an infrastructure console (OpenShift), written for operators who live in lists | table module, object pages, live views |
| IBM Carbon (`@carbon/react` 1.121) | Apache-2.0 | pattern: data table behaviour (sticky header, row expansion, batch actions, sort indicators); notification kinds (inline next to the cause, toast only for background events); status indicator shapes; the 2x grid | matches the IBM Plex type already in use; its table and status rules are documented in detail | table module, error placement, LEDs |
| Tremor (`@tremor/react` 3.18) | Apache-2.0 | pattern: KPI card anatomy (figure, delta against a baseline, a tiny trend); the tracker (a row of status cells over time); the filter bar over a dashboard | compact dashboard parts that say "compared to what" | dashboard tiles, attention strip, uptime tracker for tunnels and HA |
| Tremor Blocks | not verified | pattern only, studied as a UX reference | its licence could not be confirmed; nothing is copied | dashboard layout |
| shadcn/ui (`shadcn` 4.23) data-table example | MIT | pattern: faceted filters (a filter per column with counts), column chooser in the toolbar, row actions in a kebab at the row's end | the clearest small example of a full toolbar | table toolbar |
| TanStack Table (`@tanstack/table-core` 8.21.3) | MIT | **code** (if ADR 0006 is accepted as proposed): row models for sorting, filtering, faceting, selection, column visibility, order and size | headless and framework-free; 8.21.3 ships one minified file (58 KB, 15 KB gzipped) without dependencies. 9.x does not (89 modules and a dependency) | `vendor/table-core.js`, used by `table.js` |
| TanStack Virtual (`@tanstack/virtual-core` 3.19) | MIT | pattern: windowing with overscan and measured rows | its 3.x is ES modules only; fixed-height rows need about 60 lines of our own | `table.js` windowing |
| Recharts 3.11, Nivo 0.99 | MIT | pattern: one tooltip per cursor position across series, legends that toggle series, reference lines and areas for a baseline, annotations on the time axis | the interaction model for time series, kept on uPlot for rendering | dashboard charts, change markers, shared cursor |
| uPlot 1.6 | MIT | **code** (vendored already): rendering, `cursor.sync` for the shared cursor | fast, small, already in the console | every time series |
| Grafana, Kibana | AGPL, Elastic | UX only: time-range picker, annotations, shared crosshair | the reference behaviour operators expect | dashboard time range, markers |
| Vendor firewall consoles | proprietary | UX only, mostly as the list of mistakes to avoid | see [webui-audit.md](../audits/webui-audit.md) | |
