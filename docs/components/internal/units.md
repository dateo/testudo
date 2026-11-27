---
type: Component
title: "internal/units"
description: "Package units formats traffic the one way Testudo shows it (ADR flow counters C6, QC1): volumes in bytes and rates in bits per second, both with decimal prefixes (kB, MB, GB; kbit/s, Mbit/s, Gbit/s)."
resource: "testudo:go/internal/units"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/units/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/units

## Responsibility

Package units formats traffic the one way Testudo shows it (ADR flow counters C6, QC1): volumes in bytes and rates in bits per second, both with decimal prefixes (kB, MB, GB; kbit/s, Mbit/s, Gbit/s).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/units` |
| Files | 1 |

## Used by

- [internal/tui](tui.md)
- [internal/web](web.md)

[^package]: The package in the repository
