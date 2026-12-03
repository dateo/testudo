---
type: Technology
title: "TanStack Table core"
description: "The row models of every console table: sorting, filtering, facets, selection and column state."
tech: vendor:@tanstack/table-core
status: draft
tags: [console]
sources:
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md"
    title: "The vendored front-end libraries"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# TanStack Table core

TanStack Table's core is a headless table engine: it computes rows, sorting and filtering, and leaves the markup to the page.

## Why Testudo uses it

Every list of the console behaves the same way; the engine is framework-free and the console has no build step.

## How Testudo uses it

The files are vendored, embedded into the binary and served from `/static/vendor/` (fonts from `/static/fonts/`); asset URLs carry a content hash. Updating means replacing the file and the row in the vendor README.[^vendor] See the [design system](../../development/design-system/index.md).

## Debugging

- The browser's network panel shows whether the file was served; the Content-Security-Policy allows only the console's own origin.

## Upstream

- [TanStack Table](https://tanstack.com/table)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `@tanstack/table-core` | 8.21.3 | MIT | `internal/web/assets/vendor/README.md` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `vendor`: [The vendored front-end libraries](https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md)

[^vendor]: The vendored front-end libraries
