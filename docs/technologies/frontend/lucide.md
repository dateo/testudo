---
type: Technology
title: "Lucide icons"
description: "Every icon of the console, from one SVG sprite."
tech: vendor:lucide-static
status: draft
tags: [console]
sources:
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md"
    title: "The vendored front-end libraries"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Lucide icons

Lucide is an open-source icon set with consistent strokes.

## Why Testudo uses it

One coherent icon set across the console; only the icons in use are built into the sprite.

## How Testudo uses it

The files are vendored, embedded into the binary and served from `/static/vendor/` (fonts from `/static/fonts/`); asset URLs carry a content hash. Updating means replacing the file and the row in the vendor README.[^vendor] See the [design system](../../development/design-system/index.md).

## Debugging

- The browser's network panel shows whether the file was served; the Content-Security-Policy allows only the console's own origin.

## Upstream

- [Lucide](https://lucide.dev/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `lucide-static` | 1.70.0 | ISC | `internal/web/assets/vendor/README.md` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `vendor`: [The vendored front-end libraries](https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md)

[^vendor]: The vendored front-end libraries
