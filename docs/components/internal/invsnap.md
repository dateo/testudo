---
type: Component
title: "internal/invsnap"
description: "Package invsnap keeps hourly snapshots of the inventory-like state the overviews compare over time (ADR O4, docs/development/design-system/dashboards/ adr-overviews.md): devices, neighbours, tunnels, intel feeds, certificates, listening services, destination countries and networks."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/invsnap"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/invsnap/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/invsnap

## Responsibility

Package invsnap keeps hourly snapshots of the inventory-like state the overviews compare over time (ADR O4, docs/development/design-system/dashboards/ adr-overviews.md): devices, neighbours, tunnels, intel feeds, certificates, listening services, destination countries and networks.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/invsnap` |
| Files | 1 |

## Used by

- [internal/web](web.md)

# Citations

- `package`: [internal/invsnap/](https://github.com/dateo/testudo/blob/main/internal/invsnap/)

[^package]: The package in the repository
