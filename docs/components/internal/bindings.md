---
type: Component
title: "internal/bindings"
description: "Package bindings keeps who had an address when (§6.2 of docs/development/testing/journeys.md, ADR I6): the address ↔ device, host, user and MAC history that observations are resolved against, so traffic of an address that moved is still attributed to whoever had it at the time, never to whoever has it now."
resource: "testudo:go/internal/bindings"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/bindings/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/bindings

## Responsibility

Package bindings keeps who had an address when (§6.2 of docs/development/testing/journeys.md, ADR I6): the address ↔ device, host, user and MAC history that observations are resolved against, so traffic of an address that moved is still attributed to whoever had it at the time, never to whoever has it now.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/bindings` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/flowattr](flowattr.md)
- [internal/storage](storage.md)

[^package]: The package in the repository
