---
type: Component
title: "internal/pathmon"
description: "Package pathmon measures the fabric's tunnels (latency, jitter, loss) and decides, per peer node, which color traffic should prefer."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/pathmon"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/pathmon/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/pathmon

## Responsibility

Package pathmon measures the fabric's tunnels (latency, jitter, loss) and decides, per peer node, which color traffic should prefer.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/pathmon` |
| Files | 1 |

## Uses

- [internal/icmpecho](icmpecho.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/pathmon/](https://github.com/dateo/testudo/blob/main/internal/pathmon/)

[^package]: The package in the repository
