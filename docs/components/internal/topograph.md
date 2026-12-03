---
type: Component
title: "internal/topograph"
description: "Package topograph builds the topology's graphs (ADR T4-T6 in docs/decisions/0025-topology.md) from the annotated data model and what is observed: the Logical view (WAN uplinks, the firewalls with their HA pair, zones with their segments, sites and tunnels), the Sites view, and the Physical view (firewalls, core, distribution, access and edge from LLDP, grouped by building and floor)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/topograph"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/topograph/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/topograph

## Responsibility

Package topograph builds the topology's graphs (ADR T4-T6 in docs/decisions/0025-topology.md) from the annotated data model and what is observed: the Logical view (WAN uplinks, the firewalls with their HA pair, zones with their segments, sites and tunnels), the Sites view, and the Physical view (firewalls, core, distribution, access and edge from LLDP, grouped by building and floor).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/topograph` |
| Files | 3 |

## Uses

- [internal/confstore](confstore.md)
- [internal/infra](infra.md)
- [internal/model](model.md)

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/topograph/](https://github.com/dateo/testudo/blob/main/internal/topograph/)

[^package]: The package in the repository
