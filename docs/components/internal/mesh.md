---
type: Component
title: "internal/mesh"
description: "Package mesh derives the network between the sites from the model: which tunnels a node has, their addresses, ports and keys, and the BGP sessions that run over them."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/mesh"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/mesh/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/mesh

## Responsibility

Package mesh derives the network between the sites from the model: which tunnels a node has, their addresses, ports and keys, and the BGP sessions that run over them.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/mesh` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)

## Used by

- [internal/engine](engine.md)
- [internal/flowattr](flowattr.md)
- [internal/frrender](frrender.md)
- [internal/fwrender](fwrender.md)
- [internal/wgrender](wgrender.md)

# Citations

- `package`: [internal/mesh/](https://github.com/dateo/testudo/blob/main/internal/mesh/)

[^package]: The package in the repository
