---
type: Component
title: "internal/confapply"
description: "Package confapply turns a change to the configuration model into a change of the running system, and takes it back unless the operator confirms."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-06T10:19:25Z"
resource: "testudo:go/internal/confapply"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapply/"
generated: { by: process:docgen, at: 2026-12-06T10:19:25Z }
---

# internal/confapply

## Responsibility

Package confapply turns a change to the configuration model into a change of the running system, and takes it back unless the operator confirms.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/confapply` |
| Files | 3 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)

## Used by

- [internal/cluster](cluster.md)
- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/confapply/](https://github.com/dateo/testudo/blob/main/internal/confapply/)

[^package]: The package in the repository
