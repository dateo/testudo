---
type: Component
title: "internal/invsnap"
description: "Package invsnap keeps hourly snapshots of the inventory-like state the overviews compare over time (ADR O4, docs/development/design-system/dashboards/ adr-overviews.md): devices, neighbours, tunnels, intel feeds, certificates, listening services, destination countries and networks."
resource: "testudo:go/internal/invsnap"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/invsnap/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/invsnap

## Responsibility

Package invsnap keeps hourly snapshots of the inventory-like state the overviews compare over time (ADR O4, docs/development/design-system/dashboards/ adr-overviews.md): devices, neighbours, tunnels, intel feeds, certificates, listening services, destination countries and networks.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/invsnap` |
| Files | 1 |

## Used by

- [internal/web](web.md)

[^package]: The package in the repository
