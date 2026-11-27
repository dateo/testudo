---
type: Component
title: "internal/health"
description: "Package health tracks the runtime state of each Testudo subsystem so the TUI, Web UI, and Network Quality grade can show a first-class \"which subsystems soft-failed\" surface instead of letting collectors no-op silently."
resource: "testudo:go/internal/health"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/health/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/health

## Responsibility

Package health tracks the runtime state of each Testudo subsystem so the TUI, Web UI, and Network Quality grade can show a first-class "which subsystems soft-failed" surface instead of letting collectors no-op silently.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/health` |
| Files | 1 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)
- [internal/tui](tui.md)

[^package]: The package in the repository
