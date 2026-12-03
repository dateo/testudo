---
type: Component
title: "internal/tsdb"
description: "Package tsdb keeps the series the overview dashboards draw (ADR O1, docs/decisions/0021-overview-dashboards.md)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/tsdb"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/tsdb/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/tsdb

## Responsibility

Package tsdb keeps the series the overview dashboards draw (ADR O1, docs/decisions/0021-overview-dashboards.md).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/tsdb` |
| Files | 1 |

## Used by

- [internal/anomaly](anomaly.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/tsdb/](https://github.com/dateo/testudo/blob/main/internal/tsdb/)

[^package]: The package in the repository
