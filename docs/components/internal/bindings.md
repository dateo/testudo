---
type: Component
title: "internal/bindings"
description: "Package bindings keeps who had an address when (§6.2 of docs/development/testing/journeys.md, ADR I6): the address ↔ device, host, user and MAC history that observations are resolved against, so traffic of an address that moved is still attributed to whoever had it at the time, never to whoever has it now."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/bindings"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/bindings/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/bindings

## Responsibility

Package bindings keeps who had an address when (§6.2 of docs/development/testing/journeys.md, ADR I6): the address ↔ device, host, user and MAC history that observations are resolved against, so traffic of an address that moved is still attributed to whoever had it at the time, never to whoever has it now.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/bindings` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/flowattr](flowattr.md)
- [internal/storage](storage.md)

# Citations

- `package`: [internal/bindings/](https://github.com/dateo/testudo/blob/main/internal/bindings/)

[^package]: The package in the repository
