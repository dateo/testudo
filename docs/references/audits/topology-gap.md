---
type: Reference
title: "Topology: the build against the drafts (prompt 12, step 1)"
description: "Both draw with Cytoscape (vendored 3.30.2, MIT), used by nothing else."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T17:19:51Z"
generated: { by: docs-agent/1, at: 2026-11-24T17:19:51Z }
---

# Topology: the build against the drafts (prompt 12, step 1)

Status: audit, no code changed. Drafts beside this file
(`Topology-Logical`, `Topology-Physical`, `Topology-Scale`, rendered in
`screenshots/`); today's logical map in `screenshots/today-logical.png`.
Today's physical map was captured too but is not committed: it names the
machine it ran on (the self device). Decisions: [adr-topology.md](../../decisions/0025-topology.md).

## What the build does today (checked)

| Brief | In the code |
| --- | --- |
| Two maps | True. `topology.js` (Inventory › Topology, `#/live/topology`: sites, cluster nodes, zones, interfaces, WireGuard and IPsec tunnels, read from six model lists) and `infra.js` (Network devices › Physical topology, pane `infrastructure`: LLDP devices and links, hosts on ports, "Where is it plugged in?" beside it, the devices table under it). Different toolbars, legends and styles. |
| `topology.js` uses `cose` | True (`layout: { name: 'cose' }`, edge labels always on with `autorotate`). The positions are the same on two loads of the same data (cose without `randomize` starts from the same place), but any change in the data moves every node, and there is no top or bottom: in the capture the internet is below the firewall and the zones are scattered round it. |
| `infra.js` uses `breadthfirst` or `circle` | Partly. Its first layout and every new node use `cose` (with `randomize` for a full layout); Layers is `breadthfirst` from the self device, Ring is `circle`. Dragged positions are kept in the browser's storage. No grouping, no focus mode, no path on the map (the locate panel lists the path), no minimap. |
| No shared toolbar | True. Logical: Site, Map / View as table, Pause, zoom and Fit. Physical: Hosts on their ports, Fit, Layers / Ring, Poll now. |

Both draw with Cytoscape (vendored 3.30.2, MIT), used by nothing else.

## Differences, draft by draft

### Topology-Logical

| # | Draft | Today |
| --- | --- | --- |
| L1 | One page, toolbar: View (Logical, Physical, Sites), Show (Traffic, Problems, Port names), search, As table | Separate pages; toolbar as above |
| L2 | Attention line over the map ("WAN 2: loss 4%", "Tunnel to Munich down") | None |
| L3 | WAN uplinks on top (name, provider, latency or loss), amber when degraded | No WAN nodes: an `internet` zone like any other |
| L4 | The HA pair as one framed unit, the sync link dotted between the members, "HA pair · in sync" | One "This firewall" node; HA pairs not drawn |
| L5 | Zones as coloured columns, segments stacked inside (VLAN, subnet, device count), hosts in the DMZ | Zones as circles; no segments, no hosts |
| L6 | Sites and tunnels in their own column on the right, down in red dashed | Sites as empty frames among the zones; tunnels as dashed lines |
| L7 | Width = throughput, amber = degraded, red dashed = down; legend at the bottom with the time | Width fixed; red dashed for down or errors; legend of zone colours |
| L8 | Interface names where a line meets a zone (eth3.20, eth4) | Interface names along every edge, rotated |
| L9 | Orthogonal edges with rounded corners | Straight lines at any angle |
| L10 | Zoom and fit bottom right | Zoom in, out (a chevron) and Fit bottom right |

### Topology-Physical

| # | Draft | Today |
| --- | --- | --- |
| P1 | Fixed layers Firewalls › Core › Access › Edge, labelled on the left | Force layout; Layers is breadthfirst from the self device, unlabelled |
| P2 | Access points and clients counted per switch ("4 APs · 46 clients, floor 2") | APs drawn one by one; clients only as "Hosts on their ports" dots |
| P3 | Focus mode on a selected device: its links and neighbours stay, the rest at about a third; "Focused on sw-floor2 … Esc or click empty space" | None; a click selects |
| P4 | Port names only on focused links (Gi1/0/49 · down 11:02) | Port pairs on every link |
| P5 | Inspector beside the map: kind, name, state, model, firmware, location, address; Open device, Ports, Diagnose; uplinks with state and since when; behind this switch (APs, clients, ports in use); the consequence in one sentence | None on the map; the device page is a click away |
| P6 | Devices without SNMP grey and dashed ("no SNMP") | Dashed border with a question mark ("only named by neighbours") |
| P7 | Down uplink red dashed with the time, STP backup path solid blue | Down red dashed, blocked dotted; no backup path marked |

### Topology-Scale

| # | Draft | Today |
| --- | --- | --- |
| S1 | Groups by building and floor, collapsed with counts and problem badges ("Building A · 4 floors · 9 switches · 11 APs") | No grouping |
| S2 | Search on the map: expands only the groups on the path, highlights it, result line with Open port | Locate panel beside the map lists the path; the map does not change |
| S3 | "23 more devices" on a switch; "2 more floors collapsed" | Everything drawn |
| S4 | Minimap bottom left with the visible area | None |
| S5 | At most about 60 shapes; the readability rules on a card under the map | No budget |
| S6 | The HA pair as one node ("fw-fra-01 · 02, HA pair · Active") at the top of the physical view | The self device only |

## What the data has, and lacks

* Logical: zones, interfaces (with addresses and VLANs), sites, nodes,
  tunnels, gateways (with the gateway monitor's latency and loss), HA
  pairs, hosts, live interface rates: all there. Device counts per
  segment come from discovery and the neighbour table.
* Physical: LLDP/CDP links, port state, STP state, port roles and the
  path to Testudo (N7), device kinds, MAC tables: all there. Not there: a
  device's **role** (core, distribution, access) and its **building and
  floor**; the switches' `sysLocation` is read (`infra.Device.Location`)
  but not split.
* Every view's states (loading, empty, partial data, stale) have the
  pieces they need; the live snapshot's age is known.
