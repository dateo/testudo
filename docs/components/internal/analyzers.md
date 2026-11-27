---
type: Component
title: "internal/analyzers"
description: "Package analyzers consumes events and emits AnomalyEvents on the bus."
resource: "testudo:go/internal/analyzers"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/analyzers/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/analyzers

## Responsibility

Package analyzers consumes events and emits AnomalyEvents on the bus.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/analyzers` |
| Files | 4 |

## Uses

- [internal/config](config.md)
- [internal/events](events.md)
- [internal/flows](flows.md)
- [internal/metrics](metrics.md)
- [internal/wireguard](wireguard.md)

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
