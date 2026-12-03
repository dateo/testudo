---
type: Component
title: "internal/lbstage"
description: "Package lbstage applies the proxy configuration that internal/lbrender produces: it writes the proxy's files, keeps the proxy process running through the privileged side, and asks the proxy's own API whether it accepted what it was given."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/lbstage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbstage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/lbstage

## Responsibility

Package lbstage applies the proxy configuration that internal/lbrender produces: it writes the proxy's files, keeps the proxy process running through the privileged side, and asks the proxy's own API whether it accepted what it was given.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/lbstage` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/lbrender](lbrender.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/lbstage/](https://github.com/dateo/testudo/blob/main/internal/lbstage/)

[^package]: The package in the repository
