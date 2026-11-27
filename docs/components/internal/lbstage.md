---
type: Component
title: "internal/lbstage"
description: "Package lbstage applies the proxy configuration that internal/lbrender produces: it writes the proxy's files, keeps the proxy process running through the privileged side, and asks the proxy's own API whether it accepted what it was given."
resource: "testudo:go/internal/lbstage"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/lbstage/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/lbstage

## Responsibility

Package lbstage applies the proxy configuration that internal/lbrender produces: it writes the proxy's files, keeps the proxy process running through the privileged side, and asks the proxy's own API whether it accepted what it was given.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/lbstage` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/lbrender](lbrender.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
