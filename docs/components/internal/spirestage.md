---
type: Component
title: "internal/spirestage"
description: "Package spirestage runs SPIRE on a node (docs/decisions/0052-spire-on-the-appliance.md): while the model's spiffe_settings are enabled, the agent on every node and the server on the cluster's leader, with the configuration internal/spirerender writes."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T11:03:16Z"
resource: "testudo:go/internal/spirestage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/spirestage/"
generated: { by: process:docgen, at: 2026-12-19T11:03:16Z }
---

# internal/spirestage

## Responsibility

Package spirestage runs SPIRE on a node (docs/decisions/0052-spire-on-the-appliance.md): while the model's spiffe_settings are enabled, the agent on every node and the server on the cluster's leader, with the configuration internal/spirerender writes.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/spirestage` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/netops](netops.md)
- [internal/spiffeids](spiffeids.md)
- [internal/spirectl](spirectl.md)
- [internal/spirerender](spirerender.md)

## Used by

- [internal/engine](engine.md)

## Technologies

- [go-spiffe](../../technologies/go/go-spiffe.md)

# Citations

- `package`: [internal/spirestage/](https://github.com/dateo/testudo/blob/main/internal/spirestage/)

[^package]: The package in the repository
