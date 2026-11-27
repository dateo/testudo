---
type: Component
title: "internal/mesh"
description: "Package mesh derives the network between the sites from the model: which tunnels a node has, their addresses, ports and keys, and the BGP sessions that run over them."
resource: "testudo:go/internal/mesh"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/mesh/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/mesh

## Responsibility

Package mesh derives the network between the sites from the model: which tunnels a node has, their addresses, ports and keys, and the BGP sessions that run over them.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/mesh` |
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

[^package]: The package in the repository
