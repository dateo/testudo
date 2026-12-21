---
type: Component
title: "internal/spirerender"
description: "Package spirerender writes the configuration of Testudo's SPIRE server and agent (docs/decisions/0051-spiffe-spire-design.md §8.2) from what the model and the node say."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T11:09:19Z"
resource: "testudo:go/internal/spirerender"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/spirerender/"
generated: { by: process:docgen, at: 2026-12-19T11:09:19Z }
---

# internal/spirerender

## Responsibility

Package spirerender writes the configuration of Testudo's SPIRE server and agent (docs/decisions/0051-spiffe-spire-design.md §8.2) from what the model and the node say.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/spirerender` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/spirestage](spirestage.md)

## Technologies

- [go-spiffe](../../technologies/go/go-spiffe.md)

# Citations

- `package`: [internal/spirerender/](https://github.com/dateo/testudo/blob/main/internal/spirerender/)

[^package]: The package in the repository
