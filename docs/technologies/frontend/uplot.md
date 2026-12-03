---
type: Technology
title: "uPlot"
description: "The live time series of the console."
tech: vendor:uplot
status: draft
tags: [console]
sources:
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md"
    title: "The vendored front-end libraries"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# uPlot

uPlot is a small, fast time-series chart library.

## Why Testudo uses it

Live charts redraw every second; uPlot draws thousands of points without stalling the page.

## How Testudo uses it

The files are vendored, embedded into the binary and served from `/static/vendor/` (fonts from `/static/fonts/`); asset URLs carry a content hash. Updating means replacing the file and the row in the vendor README.[^vendor] See the [design system](../../development/design-system/index.md).

## Debugging

- The browser's network panel shows whether the file was served; the Content-Security-Policy allows only the console's own origin.

## Upstream

- [uPlot](https://github.com/leeoniya/uPlot)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `uplot` | 1.6.31 | MIT | `internal/web/assets/vendor/README.md` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `vendor`: [The vendored front-end libraries](https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md)

[^vendor]: The vendored front-end libraries
