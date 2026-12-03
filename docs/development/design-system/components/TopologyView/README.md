---
type: Design Rule
title: "TopologyView"
description: "The network as a live map: zones as regions, the firewall at the centre, interfaces, hosts, device groups, tunnels and sites as nodes, traffic and health drawn on top; it answers \"what talks through this firewall and is anything broken\"."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# TopologyView

The network as a live map: zones as regions, the firewall at the centre, interfaces, hosts, device groups, tunnels and sites as nodes, traffic and health drawn on top; it answers "what talks through this firewall and is anything broken".

**Views** (segmented control): *By zone* (default: zones as coloured regions, the firewall in the middle), *By interface* (physical ports, VLANs, bonds as the first ring), *Sites* (cluster members, sites and tunnels). The view, filter, selection and zoom live in the URL.

**Nodes.** Circle 44px with a Lucide icon from the Iconography table (server, monitor, laptop, wifi, globe, lock-keyhole for tunnels), label under it in `table` style, identifying value in `data` mono. The firewall is a dark rounded rectangle (`nav-bg`) with node name and HA role. Large groups collapse into one node with a count ("42 clients") and expand on click. Never draw more than ~150 visible nodes; aggregate beyond that.

**Zones** are regions with a 5% fill and a 50% border in their stable chart colour (`chart-1` Clients, `chart-2` Servers …, the same colour as in every chart), name in uppercase `caption` at the top left.

**Edges.** Neutral `border-strong` at rest; the overlay maps a metric to **width** (throughput, sessions) or colour (loss, blocks), never both at once. Down links are `danger` and dashed; degraded `warning`. Arrows only for one-way relations (tunnels, NAT).

**State on nodes**: selected `brand` 3px ring; alert `warning`; failure `danger` with the icon in `danger`. Colour always with a second signal (ring width, dash, badge).

**Interaction**: hover shows a tooltip with three or four facts (throughput, sessions, rules and last hit); click selects and opens the inspector (SideSheet) beside the map; double-click zooms into a group; right-click offers the row-menu actions (Show logs, Diagnose from here, Create rule, Capture). Zoom buttons and Fit bottom right; legend bottom left; search highlights and centres matches.

**Layout** is stable: positions are kept between refreshes and per user after a manual move; "Re-layout" recomputes. Live updates change widths and colours, never positions.

**States**: skeleton of grey regions while loading; "No interfaces yet · Add an interface" when empty; a banner when live data stops ("Live data paused since 14:02 · Retry"), with the last picture kept.

**Engine**: Cytoscape (vendored), styled only from these tokens; the dot grid ground uses `chart-grid`. Accessibility: a "View as table" toggle lists nodes and links with the same facts.
