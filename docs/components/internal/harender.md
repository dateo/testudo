---
type: Component
title: "internal/harender"
description: "Package harender turns an HA pair of the model into what the two nodes run: keepalived (VRRP: which node holds the virtual addresses) and conntrackd (the connection table, kept in step over the sync link), and the two scripts that hand the connection table over when a node becomes active or steps back."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/harender"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/harender/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/harender

## Responsibility

Package harender turns an HA pair of the model into what the two nodes run: keepalived (VRRP: which node holds the virtual addresses) and conntrackd (the connection table, kept in step over the sync link), and the two scripts that hand the connection table over when a node becomes active or steps back.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/harender` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)

## Used by

- [internal/engine](engine.md)
- [internal/fwrender](fwrender.md)
- [internal/hastage](hastage.md)

# Citations

- `package`: [internal/harender/](https://github.com/dateo/testudo/blob/main/internal/harender/)

[^package]: The package in the repository
