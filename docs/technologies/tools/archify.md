---
type: Technology
title: "Archify"
description: "The architecture diagrams: JSON sources rendered to deterministic HTML, validated and compared by make docs-check."
tech: tool:archify
status: draft
tags: [documentation, diagrams]
sources:
  - id: deps
    resource: "https://github.com/dateo/testudo/blob/main/scripts/docs-deps.sh"
    title: "Fetching Archify"
  - id: diagrams
    resource: "https://github.com/dateo/testudo/blob/main/scripts/diagrams.sh"
    title: "Validating and rendering diagrams"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Archify

Archify renders architecture diagrams from a JSON description into a standalone HTML file with SVG.

## Why Testudo uses it

Diagram sources reviewable as text, renders that do not change unless the source does, and a delta view of what a branch changed.

## How Testudo uses it

`scripts/docs-deps.sh` fetches the pinned commit into `tests/docs/archify`; `scripts/diagrams.sh` validates every `docs/diagrams/*.json`, renders it and fails when the committed render differs.[^deps][^diagrams]

## Debugging

- `make diagrams` renders again; `make diagram-delta` shows what this branch changed.

## Upstream

- [Archify](https://github.com/tt-a1i/archify)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `Archify` | d6b0f71f25a3 | Apache-2.0 | `scripts/docs-deps.sh` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `deps`: [Fetching Archify](https://github.com/dateo/testudo/blob/main/scripts/docs-deps.sh)
- `diagrams`: [Validating and rendering diagrams](https://github.com/dateo/testudo/blob/main/scripts/diagrams.sh)

[^deps]: Fetching Archify
[^diagrams]: Validating and rendering diagrams
