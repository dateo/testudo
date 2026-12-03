---
type: Component
title: "internal/health"
description: "Package health tracks the runtime state of each Testudo subsystem so the TUI, Web UI, and Network Quality grade can show a first-class \"which subsystems soft-failed\" surface instead of letting collectors no-op silently."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/health"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/health/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/health

## Responsibility

Package health tracks the runtime state of each Testudo subsystem so the TUI, Web UI, and Network Quality grade can show a first-class "which subsystems soft-failed" surface instead of letting collectors no-op silently.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/health` |
| Files | 1 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)
- [internal/tui](tui.md)

# Citations

- `package`: [internal/health/](https://github.com/dateo/testudo/blob/main/internal/health/)

[^package]: The package in the repository
