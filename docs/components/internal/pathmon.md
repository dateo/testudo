---
type: Component
title: "internal/pathmon"
description: "Package pathmon measures the fabric's tunnels (latency, jitter, loss) and decides, per peer node, which color traffic should prefer."
resource: "testudo:go/internal/pathmon"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/pathmon/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/pathmon

## Responsibility

Package pathmon measures the fabric's tunnels (latency, jitter, loss) and decides, per peer node, which color traffic should prefer.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/pathmon` |
| Files | 1 |

## Uses

- [internal/icmpecho](icmpecho.md)

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
