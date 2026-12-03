---
type: Feature
title: "Topology"
description: "Topology: a map of the network as layers (sites, zones, devices, links) built from the model and the network devices."
status: draft
tags: [console, inventory]
resource: "testudo:console/live/topology"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/topology.js"
    title: "The page"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Topology

Topology: the network as layers (sites, zones, devices, links) built from the model and the network devices.[^page]

# Why

How things connect should be seen, from the site down to a port.

# How to use it

1. Open Topology; switch between the logical and physical views.
2. Select a node to see its details and paths.

# Where

| | |
| --- | --- |
| Navigation | Inventory › Topology (`#/live/topology`) |
| Permissions | view on discovery |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/topology.js)

[^page]: The page
