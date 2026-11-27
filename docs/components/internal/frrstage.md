---
type: Component
title: "internal/frrstage"
description: "Package frrstage applies the routing setup that internal/frrender produces: the routing daemon's configuration through FRR's own reload tool, and VRF devices and policy rules in the kernel."
resource: "testudo:go/internal/frrstage"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/frrstage/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/frrstage

## Responsibility

Package frrstage applies the routing setup that internal/frrender produces: the routing daemon's configuration through FRR's own reload tool, and VRF devices and policy rules in the kernel.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/frrstage` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/frrender](frrender.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
