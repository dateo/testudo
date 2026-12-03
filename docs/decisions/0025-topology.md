---
type: Architecture Decision
title: "ADR: one topology, laid out in layers (prompt 12, step 2)"
description: "One topology page under Inventory with the Logical, Physical and Sites views in one toolbar, its state in the address and its layout in layers."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-24T17:19:51Z"
generated: { by: docs-agent/1, at: 2026-11-24T17:19:51Z }
---

# ADR: one topology, laid out in layers (prompt 12, step 2)

Status: **approved 2026-11-24** with T3 and T9 changed at approval (see
"Answers at approval"). Context: the gap list [gap.md](../references/audits/topology-gap.md) and the
drafts beside this file.

## T1. One page

**Decision.** Inventory › Topology (`#/live/topology`) is the only map,
with the views Logical, Physical and Sites in one toolbar and everything
in the address: `?view=physical&focus=<device>&q=<search>&show=traffic,problems,ports&group=<expanded,…>`.
The toolbar: View; Show (Traffic, Problems, Port names); search; As
table; zoom, fit, reset and the minimap on the canvas. The Network
devices tab "Physical topology" and every link to it go to
`?view=physical`, and `#/live/infrastructure` redirects there (with
`?q=` kept). "Where is it plugged in?" becomes the map's search (T6);
the devices table stays where it already is (Network devices › All
devices). `infra.js` keeps nothing of its map.

## T2. Own layout module, not a force layout and not a vendored engine

**Decision.** A small module `topolayout.js` (an ES module without DOM,
a few hundred lines) lays out a graph whose nodes already carry their
**rank** and **group**: the ranks are semantic (T4, T5), so what is left
is the classic layered work:

1. **Order within a rank**: by group (zone, building, floor), then by the
   barycenter of the connected nodes in the rank above, in a fixed
   number of down and up sweeps; ties by name. Same data, same order.
2. **Coordinates**: fixed sizes per kind (a node, a counted group, a
   collapsed group, a zone column), columns per group, ranks a fixed
   distance apart plus what a rank's tallest member needs; frames (HA
   pair, zone, building, the sites column) sized around their members.
3. **Orthogonal routing**: each edge goes down from its upper node to a
   channel between the two ranks, along the channel, and down into the
   lower node (vertical, horizontal, vertical) with rounded corners;
   edges sharing a channel get their own lane, parallel links between
   the same pair are offset; an edge that spans ranks takes a gap
   between the nodes of the ranks in between. Every segment is checked
   against every node box.

Rejected: **ELK** (elkjs, EPL-2.0, about 1.5 MB, a general engine we would
tune from outside), **dagre** (MIT, unmaintained, no orthogonal routing
that avoids nodes), and **Cytoscape's** `cose`, `breadthfirst` or preset
positions with `taxi` edges (taxi edges do not avoid nodes; frames and
columns as compound nodes do not size and order the way the drafts do).

**Costs / rules out.** We own the corner cases (very wide ranks, long
edges); the checks in T9 are what keeps them honest.

## T3. Renderer: Cytoscape, drawing the computed layout exactly

**Decision** (changed at approval: Cytoscape stays the renderer). Cytoscape
draws what `topolayout.js` computed and nothing else: the `preset` layout
with the computed positions (no layout of its own runs, ever), edges as
`round-segments` whose bend points are the computed route (converted to
Cytoscape's segment weights and distances), endpoints fixed to the
computed ports on the node's top or bottom, frames (HA pair, zone
column, building, floor, the sites column) as compound parents sized by
their members, labels styled from the design tokens and redrawn when the
theme changes. Edge labels are off except on focused or searched edges
and with Port names. The minimap is our own small canvas drawn from the
layout with Cytoscape's viewport over it. Cytoscape (3.30.2) stays in
`vendor/`.

**Costs / rules out.** A route is drawn as computed only as long as
Cytoscape's segment edges follow their points; the checks in T9 measure
the drawn edges (from Cytoscape's rendered positions), not only the
computed ones.

## T4. The views' data: one endpoint, built on the server

**Decision.** `GET /api/v1/topology?view=logical|physical|sites` answers
a graph the layout can take as it is: nodes with id, kind, label, one
identifying line, **rank**, **group** (and its parent group), state
(ok, degraded, down, partial, stale) with why, counts; edges with both
ends, the ports or interfaces at each end, speed or throughput, state,
STP state. A new package `internal/topograph` builds it **only from the annotated
data model** (zones, interfaces, gateways, HA pairs, sites, cluster
nodes, tunnels, hosts, network devices with their overrides) and the
observed records (infra devices, the live figures): the map keeps no
data of its own, and the response is described in the generated
OpenAPI document like every other route. The rules are Go and tested
with Go fixtures.

* **Logical**: rank 0 the WAN uplinks (gateways with the monitor's
  latency and loss; amber past the anomaly thresholds), rank 1 the
  firewalls (an HA pair framed as one unit with its sync link), rank 2
  the zones as columns with their segments (an interface or VLAN with its
  subnet and device count) and, in the DMZ, its hosts (at most four, then
  "N more"); the sites and tunnels as a right-hand column. Edge width
  from the interface's throughput.
* **Sites**: sites as columns, their firewalls inside, tunnels between.
* **Physical**: see T5; access points and clients are counted per
  switch, never drawn one by one.

## T5. Physical ranks from the roles

**Decision.** Ranks are Firewalls, Core, Distribution, Access, Edge:

* **Firewall**: Testudo's own nodes (an HA pair as one node) and devices
  classed as firewalls.
* Switches by their distance from a firewall over the links LLDP and CDP
  report, following the uplink ports N7 already finds (the path to
  Testudo): one hop is **core**; two hops is **distribution** when it has
  switches below it, else **access**; further down is **access**.
* **Edge**: access points, phones, cameras, servers and clients, as one
  counted group per switch and floor ("4 APs · 46 clients").
* A device without SNMP (only named by its neighbours) takes the rank
  below what it hangs from, drawn grey and dashed with "no SNMP".
* An adopted device may pin its role: `network_device.role` (one of
  firewall, core, distribution, access, edge), an annotated field of the
  model like any other (form, schema, OpenAPI), which wins over the
  derivation; the derivation is said on the inspector
  ("core: its uplinks go to the firewall").

A down uplink is drawn red dashed with its time; a link the spanning
tree unblocked as its backup is solid with "backup since 11:02".

## T6. Groups, budget, focus, search

**Decision.**

* **Groups**: Physical by building and floor from the switch's
  `sysLocation`, split by convention (`Building B / Floor 2 / IDF`; also
  `,` and `;`, and floor words such as Floor, OG, Etage, Level); an
  adopted device may set `network_device.building` and `.floor`
  (annotated model fields), which win. Logical by
  zone; Sites by site.
* **Budget**: about 60 shapes. Beyond it, groups stay collapsed with
  counts and problem badges, largest first, except the groups on the
  focus or the search path; a group with more than eight members shows
  eight and "N more devices".
* **Focus**: selecting keeps the node, its links and its direct
  neighbours at full strength and fades the rest to a third; port names
  show on the focused links; Esc or a click on empty space ends it.
* **Search** (name, address, MAC, port) uses the existing locate logic
  (`GET /api/v1/infra-locate`, which takes users and devices too since
  prompt 11), expands only the groups on the path, highlights its edges
  and shows a result line with Open port.

## T7. Stable positions

**Decision.** The layout is a function of the data: refreshing never moves
anything. A node the user drags keeps its place per user and view
(`/api/v1/preferences/topology.<view>`), and the layout routes around it;
"Re-layout" forgets the user's places.

## T8. Inspector, table, keyboard, states

**Decision.** Selecting opens the SideSheet beside the map (no scrim) in
the layout of `Topology-Physical`. As table lists the nodes and links
with the same facts, following the filters and the search. Tab walks the
nodes in rank order, Enter selects or expands, Esc leaves focus. Every
state has a second signal besides colour (dash, width, badge, icon).
States: a skeleton in the shape of the layers while loading; the empty
state with its next action; partial data grey and dashed; paused or
stale shown in the toolbar with the time.

## T9. Checks that fail on drift

**Decision.**

* **Layout** (node tests in `internal/web/jstest`, on fixture graphs):
  determinism (twice the same positions), layer order (Physical: every
  firewall above every core above every access switch above every edge
  group; Logical: WAN above firewalls above zones), no overlapping
  boxes, no label over a node or another label, no edge segment through
  a node other than its ends, the shape budget (40 switches and 400
  clients draw at most 60 shapes until a group is expanded), search
  expands only the groups on the path and highlights exactly its edges,
  focus fades every non-neighbour.
* **Roles and groups** (Go tests in `internal/topograph`): the ranks of a
  core with five access switches, the STP backup, devices without SNMP,
  the location parser.
* **No force layout**: a lint fails on `cose`, `fcose`, `cola`, `euler`,
  `spread`, `d3-force` or `forceSimulation` in topology code.
* **Screens** (changed at approval: a fixture mode in the binary): the
  console started with `--topology-fixtures` answers
  `GET /api/v1/topology?…&fixture=<name>` from scenarios built into the
  binary. A scenario is **data-model content**: model objects written as
  values of the model's types and checked by `model.Validate` and the
  store's consistency checks, plus observed device records and live
  figures; the graph is built from it by the same `internal/topograph`
  code as from the live store, so a fixture exercises the model and the
  derivation, not only the drawing. The page passes `?fixture=` through;
  without the flag the parameter is refused. `scripts/ui-topology.mjs`
  loads the drafts' scenarios that way: two WANs with one
  degraded, an HA pair, five zones, three sites with one down; a core
  with five access switches, one uplink down with an STP backup; three
  buildings with a searched client. Screenshots of the three views at
  1440 × 900 in light and dark go next to the drafts, with the focus,
  the inspector open and the search result.

## Order of work (after approval)

1. One page and toolbar, the endpoint skeleton, the redirect.
2. Layout: logical, then physical with the roles, then orthogonal
   routing, each with its checks.
3. Grouping and collapse, focus, search path, minimap.
4. Inspector, As table, keyboard; `infra.js`'s map and Cytoscape out.
5. Fixtures, the screen walk, screenshots next to the drafts, the
   remaining differences listed.

## Answers at approval (2026-11-24)

1. The approach (T1, T2, T4–T8) approved; own layout module.
2. T3: Cytoscape stays as the renderer of the computed layout.
3. T5/T6: roles and locations derived, with `role`, `building` and
   `floor` as optional overrides on the adopted device.
4. T9: the scenarios as a fixture mode in the binary.
5. Added by the owner: the detailed annotated data model must be used:
   the graph is built only from model objects and observed records, the
   overrides are annotated model fields, and the fixtures are model
   content (T4, T5, T6, T9).

## As built (2026-11-24)

Screenshots of the built views, light and dark, are in
[screenshots/](../development/design-system/topology/screenshots) as `built-*.png` next to the drafts; they come
from `scripts/ui-topology.mjs` against a console started with
`--topology-fixtures`. The walk checks 33 things, among them that
Cytoscape draws every node box and every edge route exactly as
`topolayout.js` computed them (measured from Cytoscape's rendered
geometry) and that the drawn picture passes the layout's own checks.

**What is where.**

* `internal/topograph`: the graph of each view, built only from model
  objects (sites, cluster nodes, HA pairs, zones, interfaces, gateways,
  hosts, IPsec tunnels, network devices with `role`, `building` and
  `floor`) and observed records (`Observed`: the infra devices and the
  LLDP/CDP map, gateway state, HA sync, interface rates and carrier,
  devices per segment, tunnels, devices that stopped answering). `Search`
  resolves a name, address or MAC to a node and the path up to the top.
  The fixtures (`fixtures.go`) are model content written through the store,
  so `model.Validate` and the consistency checks run on them (the IPsec
  tunnel of the Logical draft needed a node scope and a PSK credential,
  as in a real model). Go tests: roles, groups, the location parser,
  search, and golden graphs in `internal/web/jstest/testdata`.
* `GET /api/v1/topology?view=&q=&fixture=`, served by `internal/confapi`
  (`topology.go`: the view, the reader's areas, Physical needing
  discovery read) with the graph from `internal/web/topology.go` and
  `engine.TopologyObserved`; in the generated OpenAPI document; without
  `--topology-fixtures` a `fixture` parameter answers 404.
* `topolayout.js`: collapse to the budget, ordering, placement, ranks,
  routing, labels, focus and the search path; `TopoLayout.check` is the
  geometry check the node tests and the walk share.
* `topology.js`: the page, the toolbar and the address, Cytoscape, the
  inspector, As table, the minimap, the keyboard.
* `infra.js` keeps only the device and host sheets with classification
  (`InfraSheet.device`, `InfraSheet.host`); its map, locator and tables
  are gone. `#/live/infrastructure` redirects to
  `#/live/topology?view=physical` with `?q=`; the Network devices tab
  "Physical topology" links there. The port page also takes a port name.

**Differences from the decisions above.**

1. **T2:** `topolayout.js` is a classic script that also exports for Node
   (like `table.js`), not an ES module, so the node tests can `require`
   it. Placement within a row is a least-squares fit under the row's
   order and gaps (pool adjacent violators), which centres parents over
   their children. Edges from one source (or into one target) share one
   lane as a bus, as the drafts draw them; different buses get their own
   lanes.
2. **T3:** frames are drawn as plain Cytoscape nodes sized and placed from
   the layout, not compound parents: a compound node sizes itself from
   its children, which would undo the computed frame. Node text, port
   labels, frame and rank headers are label-only shapes at the computed
   places. Edges are `round-segments` with `edge-distances: endpoints`, or
   `straight` for two-point routes.
3. **T4:** search runs on the server (`?q=`), so fixtures and live data take
   the same way: the graph's own names, addresses and MACs, then the MAC
   tables, then the engine's locate (ARP and inventory) for live data.
4. **T5:** the existing `network_device.role` values are kept (`core`,
   `distribution`, `access`, `access-point`, `router`, `firewall`,
   `other`); `access-point` stands for the ADR's `edge`. An HA pair of the
   model is one firewall node in Physical too.
5. **T6:** besides the 60 shapes, a rank holds at most 12 shapes before
   groups collapse: 51 shapes in one row would fit the budget and still
   be 4,700 px wide. A building frame is drawn only when there is more
   than one building, a floor frame only around more than one switch.
   The minimap shows only while part of the map is out of view.
6. **T7 is not built:** nodes cannot be dragged, so there is no per-user
   place and no Re-layout. Positions are stable because the layout is a
   function of the data.
7. **T8:** the inspector is the console's SideSheet, which lies over the
   map's right side; the selection pans into the part that stays visible.

**What still differs from the drafts.**

* No site picker and no time range (1 h, 24 h, 7 d) above the map: the
  views show this node's site now.
* Gateways are named `WAN-1` and `WAN-2`: object names have no spaces.
* The Scale draft draws the searched client as a node with "23 more
  devices"; clients are never drawn one by one (T4), so the path ends at
  the switch's counted group, and the client, its port and VLAN are in the
  result line and on that link's label.
* The Scale draft lists other floors as "2 more floors collapsed"; the
  built map shows each collapsed floor as a box with its counts.
* The Physical draft shows the two firewalls side by side; the built view
  shows the HA pair as one node, as the Scale draft and T5 do.
* Rank labels are shown in Physical only, as in the drafts.
