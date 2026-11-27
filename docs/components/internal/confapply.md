---
type: Component
title: "internal/confapply"
description: "Package confapply turns a change to the configuration model into a change of the running system, and takes it back unless the operator confirms."
resource: "testudo:go/internal/confapply"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/confapply/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/confapply

## Responsibility

Package confapply turns a change to the configuration model into a change of the running system, and takes it back unless the operator confirms.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/confapply` |
| Files | 3 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)

## Used by

- [internal/cluster](cluster.md)
- [internal/confapi](confapi.md)
- [internal/engine](engine.md)

[^package]: The package in the repository
