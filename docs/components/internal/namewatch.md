---
type: Component
title: "internal/namewatch"
description: "Package namewatch keeps DNS names resolved (ADR 0035, DD5): each name is asked again when its answer's TTL runs out, within bounds; a name that stops resolving keeps its last addresses for a while, then has none."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/namewatch"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/namewatch/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/namewatch

## Responsibility

Package namewatch keeps DNS names resolved (ADR 0035, DD5): each name is asked again when its answer's TTL runs out, within bounds; a name that stops resolving keeps its last addresses for a while, then has none.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/namewatch` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/namewatch/](https://github.com/dateo/testudo/blob/main/internal/namewatch/)

[^package]: The package in the repository
