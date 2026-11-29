---
type: Component
title: "internal/namewatch"
description: "Package namewatch keeps DNS names resolved (ADR 0035, DD5): each name is asked again when its answer's TTL runs out, within bounds; a name that stops resolving keeps its last addresses for a while, then has none."
resource: "testudo:go/internal/namewatch"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/namewatch/"
generated: { by: process:docgen, at: 2026-11-28T10:48:27Z }
---

# internal/namewatch

## Responsibility

Package namewatch keeps DNS names resolved (ADR 0035, DD5): each name is asked again when its answer's TTL runs out, within bounds; a name that stops resolving keeps its last addresses for a while, then has none.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/namewatch` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
