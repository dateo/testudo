---
type: Component
title: "internal/guacstage"
description: "Package guacstage runs guacd for the node's managed remote gateway (docs/decisions/0046-managed-guacd.md): on loopback only, through the privileged side as testudo-guacd, started while the model has an enabled managed gateway for the node and stopped when it has none."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:go/internal/guacstage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/guacstage/"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# internal/guacstage

## Responsibility

Package guacstage runs guacd for the node's managed remote gateway (docs/decisions/0046-managed-guacd.md): on loopback only, through the privileged side as testudo-guacd, started while the model has an enabled managed gateway for the node and stopped when it has none.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/guacstage` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/guacstage/](https://github.com/dateo/testudo/blob/main/internal/guacstage/)

[^package]: The package in the repository
