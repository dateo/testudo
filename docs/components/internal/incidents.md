---
type: Component
title: "internal/incidents"
description: "Package incidents listens for CRITICAL anomalies and bundles a JSON snapshot of the surrounding flow / metric context onto disk."
resource: "testudo:go/internal/incidents"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/incidents/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/incidents

## Responsibility

Package incidents listens for CRITICAL anomalies and bundles a JSON snapshot of the surrounding flow / metric context onto disk.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/incidents` |
| Files | 1 |

## Uses

- [internal/events](events.md)
- [internal/flows](flows.md)
- [internal/storage](storage.md)

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
