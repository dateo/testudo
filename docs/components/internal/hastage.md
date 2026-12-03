---
type: Component
title: "internal/hastage"
description: "Package hastage applies an HA pair on a node: it writes the files that internal/harender produces and keeps keepalived and conntrackd running through the privileged side."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/hastage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/hastage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/hastage

## Responsibility

Package hastage applies an HA pair on a node: it writes the files that internal/harender produces and keeps keepalived and conntrackd running through the privileged side.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/hastage` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/harender](harender.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/hastage/](https://github.com/dateo/testudo/blob/main/internal/hastage/)

[^package]: The package in the repository
