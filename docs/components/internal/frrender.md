---
type: Component
title: "internal/frrender"
description: "Package frrender turns the configuration model into the routing setup of one node: an FRRouting configuration (static routes, OSPF, BGP, BFD), the kernel VRF devices, and the policy-routing rules that send marked traffic through a chosen gateway."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/frrender"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/frrender/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/frrender

## Responsibility

Package frrender turns the configuration model into the routing setup of one node: an FRRouting configuration (static routes, OSPF, BGP, BFD), the kernel VRF devices, and the policy-routing rules that send marked traffic through a chosen gateway.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/frrender` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/mesh](mesh.md)
- [internal/model](model.md)

## Used by

- [internal/engine](engine.md)
- [internal/frrstage](frrstage.md)

# Citations

- `package`: [internal/frrender/](https://github.com/dateo/testudo/blob/main/internal/frrender/)

[^package]: The package in the repository
