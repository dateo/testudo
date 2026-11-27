---
type: Component
title: "internal/netlabel"
description: "Package netlabel classifies an IP address into an operator-facing scope bucket (public / private / internal / multicast) and, for IPv4, the historical classful network (A-E)."
resource: "testudo:go/internal/netlabel"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/netlabel/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/netlabel

## Responsibility

Package netlabel classifies an IP address into an operator-facing scope bucket (public / private / internal / multicast) and, for IPv4, the historical classful network (A-E).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/netlabel` |
| Files | 1 |

## Used by

- [internal/tui](tui.md)
- [internal/web](web.md)

[^package]: The package in the repository
