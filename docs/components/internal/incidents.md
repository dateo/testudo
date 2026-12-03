---
type: Component
title: "internal/incidents"
description: "Package incidents listens for CRITICAL anomalies and bundles a JSON snapshot of the surrounding flow / metric context onto disk."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/incidents"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/incidents/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/incidents

## Responsibility

Package incidents listens for CRITICAL anomalies and bundles a JSON snapshot of the surrounding flow / metric context onto disk.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/incidents` |
| Files | 1 |

## Uses

- [internal/events](events.md)
- [internal/flows](flows.md)
- [internal/storage](storage.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/incidents/](https://github.com/dateo/testudo/blob/main/internal/incidents/)

[^package]: The package in the repository
