---
type: Component
title: "internal/anomaly"
description: "Package anomaly finds and keeps the anomalies the overviews show (ADR O2, docs/decisions/0021-overview-dashboards.md)."
resource: "testudo:go/internal/anomaly"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/anomaly/"
generated: { by: process:docgen, at: 2026-11-27T13:58:14Z }
---

# internal/anomaly

## Responsibility

Package anomaly finds and keeps the anomalies the overviews show (ADR O2, docs/decisions/0021-overview-dashboards.md).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/anomaly` |
| Files | 2 |

## Uses

- [internal/tsdb](tsdb.md)

## Used by

- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

[^package]: The package in the repository
