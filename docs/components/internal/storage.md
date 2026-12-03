---
type: Component
title: "internal/storage"
description: "Package storage persists sessions, metric samples, and operational events to SQLite."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/storage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/storage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/storage

## Responsibility

Package storage persists sessions, metric samples, and operational events to SQLite.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/storage` |
| Files | 18 |

## Uses

- [internal/bindings](bindings.md)
- [internal/infra](infra.md)
- [internal/intel](intel.md)
- [internal/jobs](jobs.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/incidents](incidents.md)
- [internal/pam](pam.md)
- [internal/replay](replay.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

## Technologies

- [sqlite](../../technologies/go/sqlite.md)

# Citations

- `package`: [internal/storage/](https://github.com/dateo/testudo/blob/main/internal/storage/)

[^package]: The package in the repository
