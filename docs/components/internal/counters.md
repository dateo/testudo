---
type: Component
title: "internal/counters"
description: "Package counters turns cumulative counters into deltas (ADR flow counters C4)."
resource: "testudo:go/internal/counters"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/counters/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/counters

## Responsibility

Package counters turns cumulative counters into deltas (ADR flow counters C4).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/counters` |
| Files | 1 |

## Used by

- [internal/flows](flows.md)
- [internal/ipfix](ipfix.md)
- [internal/pam](pam.md)

[^package]: The package in the repository
