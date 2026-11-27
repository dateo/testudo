---
type: Component
title: "internal/replay"
description: "Package replay reconstructs a historical session by reading its persisted samples back into the metrics aggregator."
resource: "testudo:go/internal/replay"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/replay/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/replay

## Responsibility

Package replay reconstructs a historical session by reading its persisted samples back into the metrics aggregator.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/replay` |
| Files | 1 |

## Uses

- [internal/metrics](metrics.md)
- [internal/storage](storage.md)

## Used by

- [internal/tui](tui.md)
- [internal/web](web.md)

[^package]: The package in the repository
