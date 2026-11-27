---
type: Component
title: "internal/metrics"
description: "Package metrics maintains rolling per-target counters consumed by the TUI and persisted by the storage engine."
resource: "testudo:go/internal/metrics"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/metrics/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/metrics

## Responsibility

Package metrics maintains rolling per-target counters consumed by the TUI and persisted by the storage engine.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/metrics` |
| Files | 3 |

## Used by

- [internal/analyzers](analyzers.md)
- [internal/engine](engine.md)
- [internal/replay](replay.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

[^package]: The package in the repository
