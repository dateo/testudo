---
type: Component
title: "docs"
description: "Package docs embeds the documentation bundle's Markdown, which the assistant reads and cites (ADR 0034): the concepts and their indexes, without the drafts, diagrams and fonts beside them."
tags: [components, go]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/docs"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/docs/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# docs

## Responsibility

Package docs embeds the documentation bundle's Markdown, which the assistant reads and cites (ADR 0034): the concepts and their indexes, without the drafts, diagrams and fonts beside them.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/docs` |
| Files | 1 |

## Used by

- [internal/engine](internal/engine.md)

# Citations

- `package`: [docs/](https://github.com/dateo/testudo/blob/main/docs/)

[^package]: The package in the repository
