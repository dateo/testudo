---
type: Technology
title: "IBM Plex"
description: "The console's typefaces: IBM Plex Sans and IBM Plex Mono."
tech: vendor:ibm-plex
status: draft
tags: [console]
sources:
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md"
    title: "The vendored front-end libraries"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# IBM Plex

IBM Plex is an open typeface family; Fontsource packages it as web fonts.

## Why Testudo uses it

Plex Sans reads well at small sizes in dense tables; Plex Mono keeps addresses and IDs aligned.

## How Testudo uses it

The files are vendored, embedded into the binary and served from `/static/vendor/` (fonts from `/static/fonts/`); asset URLs carry a content hash. Updating means replacing the file and the row in the vendor README.[^vendor] See the [design system](../../development/design-system/index.md).

## Debugging

- The browser's network panel shows whether the file was served; the Content-Security-Policy allows only the console's own origin.

## Upstream

- [IBM Plex](https://github.com/IBM/plex)
- [Fontsource](https://fontsource.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `IBM Plex Sans and Mono` | Fontsource | OFL-1.1 | `internal/web/assets/fonts/LICENSE-ibm-plex.txt` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `vendor`: [The vendored front-end libraries](https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md)

[^vendor]: The vendored front-end libraries
