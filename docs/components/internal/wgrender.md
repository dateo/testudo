---
type: Component
title: "internal/wgrender"
description: "Package wgrender turns the configuration model into the WireGuard devices of one node, and into the configuration a client needs to connect."
resource: "testudo:go/internal/wgrender"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/wgrender/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/wgrender

## Responsibility

Package wgrender turns the configuration model into the WireGuard devices of one node, and into the configuration a client needs to connect.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/wgrender` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/mesh](mesh.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/wgstage](wgstage.md)

[^package]: The package in the repository
