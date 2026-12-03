---
type: Component
title: "internal/fence"
description: "Package fence powers off (or resets) a node through its management controller or its power: STONITH, \"shoot the other node in the head\", so that a node that takes over an HA pair's addresses knows the partner it lost contact with is really down and cannot hold them too."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/fence"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/fence/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/fence

## Responsibility

Package fence powers off (or resets) a node through its management controller or its power: STONITH, "shoot the other node in the head", so that a node that takes over an HA pair's addresses knows the partner it lost contact with is really down and cannot hold them too.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/fence` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/fence/](https://github.com/dateo/testudo/blob/main/internal/fence/)

[^package]: The package in the repository
