---
type: Component
title: "internal/netlabel"
description: "Package netlabel classifies an IP address into an operator-facing scope bucket (public / private / internal / multicast) and, for IPv4, the historical classful network (A-E)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/netlabel"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/netlabel/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/netlabel

## Responsibility

Package netlabel classifies an IP address into an operator-facing scope bucket (public / private / internal / multicast) and, for IPv4, the historical classful network (A-E).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/netlabel` |
| Files | 1 |

## Used by

- [internal/tui](tui.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/netlabel/](https://github.com/dateo/testudo/blob/main/internal/netlabel/)

[^package]: The package in the repository
