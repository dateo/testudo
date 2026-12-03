---
type: Component
title: "internal/anomaly"
description: "Package anomaly finds and keeps the anomalies the overviews show (ADR O2, docs/decisions/0021-overview-dashboards.md)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/anomaly"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/anomaly/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/anomaly

## Responsibility

Package anomaly finds and keeps the anomalies the overviews show (ADR O2, docs/decisions/0021-overview-dashboards.md).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/anomaly` |
| Files | 2 |

## Uses

- [internal/tsdb](tsdb.md)

## Used by

- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/anomaly/](https://github.com/dateo/testudo/blob/main/internal/anomaly/)

[^package]: The package in the repository
