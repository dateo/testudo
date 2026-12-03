---
type: Component
title: "internal/counters"
description: "Package counters turns cumulative counters into deltas (ADR flow counters C4)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/counters"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/counters/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/counters

## Responsibility

Package counters turns cumulative counters into deltas (ADR flow counters C4).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/counters` |
| Files | 1 |

## Used by

- [internal/flows](flows.md)
- [internal/ipfix](ipfix.md)
- [internal/pam](pam.md)

# Citations

- `package`: [internal/counters/](https://github.com/dateo/testudo/blob/main/internal/counters/)

[^package]: The package in the repository
