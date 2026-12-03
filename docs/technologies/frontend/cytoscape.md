---
type: Technology
title: "Cytoscape.js"
description: "The topology graph of the console."
tech: vendor:cytoscape
status: draft
tags: [console]
sources:
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md"
    title: "The vendored front-end libraries"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Cytoscape.js

Cytoscape.js is a graph theory and network visualisation library for the browser.

## Why Testudo uses it

The topology has hundreds of nodes and layered edges; Cytoscape renders and lays them out in a canvas fast enough.

## How Testudo uses it

The files are vendored, embedded into the binary and served from `/static/vendor/` (fonts from `/static/fonts/`); asset URLs carry a content hash. Updating means replacing the file and the row in the vendor README.[^vendor] See the [design system](../../development/design-system/index.md).

## Debugging

- The browser's network panel shows whether the file was served; the Content-Security-Policy allows only the console's own origin.

## Upstream

- [Cytoscape.js](https://js.cytoscape.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `cytoscape` | 3.30.2 | MIT | `internal/web/assets/vendor/README.md` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `vendor`: [The vendored front-end libraries](https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md)

[^vendor]: The vendored front-end libraries
