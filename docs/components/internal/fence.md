---
type: Component
title: "internal/fence"
description: "Package fence powers off (or resets) a node through its management controller or its power: STONITH, \"shoot the other node in the head\", so that a node that takes over an HA pair's addresses knows the partner it lost contact with is really down and cannot hold them too."
resource: "testudo:go/internal/fence"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/fence/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/fence

## Responsibility

Package fence powers off (or resets) a node through its management controller or its power: STONITH, "shoot the other node in the head", so that a node that takes over an HA pair's addresses knows the partner it lost contact with is really down and cannot hold them too.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/fence` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
