---
type: Component
title: "internal/svcstage"
description: "Package svcstage applies the node's network services: it writes what internal/svcrender produces, checks it with each daemon's own checker, and keeps Kea, Unbound, chronyd and radvd running through the privileged side."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/svcstage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcstage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/svcstage

## Responsibility

Package svcstage applies the node's network services: it writes what internal/svcrender produces, checks it with each daemon's own checker, and keeps Kea, Unbound, chronyd and radvd running through the privileged side.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/svcstage` |
| Files | 3 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/netops](netops.md)
- [internal/svcrender](svcrender.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/svcstage/](https://github.com/dateo/testudo/blob/main/internal/svcstage/)

[^package]: The package in the repository
