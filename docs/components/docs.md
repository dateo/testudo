---
type: Component
title: "docs"
description: "Package docs embeds the documentation bundle's Markdown, which the assistant reads and cites (ADR 0034): the concepts and their indexes, without the drafts, diagrams and fonts beside them."
resource: "testudo:go/docs"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/docs/"
generated: { by: process:docgen, at: 2026-11-27T12:25:21Z }
---

# docs

## Responsibility

Package docs embeds the documentation bundle's Markdown, which the assistant reads and cites (ADR 0034): the concepts and their indexes, without the drafts, diagrams and fonts beside them.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/docs` |
| Files | 1 |

## Used by

- [internal/engine](internal/engine.md)

[^package]: The package in the repository
