---
type: Component
title: "internal/tsdb"
description: "Package tsdb keeps the series the overview dashboards draw (ADR O1, docs/decisions/0021-overview-dashboards.md)."
resource: "testudo:go/internal/tsdb"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/tsdb/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/tsdb

## Responsibility

Package tsdb keeps the series the overview dashboards draw (ADR O1, docs/decisions/0021-overview-dashboards.md).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/tsdb` |
| Files | 1 |

## Used by

- [internal/anomaly](anomaly.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

[^package]: The package in the repository
