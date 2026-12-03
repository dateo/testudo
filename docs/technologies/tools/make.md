---
type: Technology
title: "GNU Make"
description: "The entry point of the tests and the documentation: make ci is the gate before a push."
tech: tool:make
status: draft
tags: [build, ci]
sources:
  - id: makefile
    resource: "https://github.com/dateo/testudo/blob/main/Makefile"
    title: "The Makefile"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# GNU Make

GNU Make runs targets and their dependencies.

## Why Testudo uses it

The repository has no hosted CI runners; `make ci` is what a change must pass, run locally.

## How Testudo uses it

`make ci` runs vet, the documentation check, the real-kernel suite with coverage and the browser tests; `make docs` regenerates the generated concepts and these facts.[^makefile]

## Debugging

- `make -n <target>` prints what a target would run.

## Upstream

- [GNU Make](https://www.gnu.org/software/make/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `GNU Make` | the host's | GPL-3.0-or-later | `Makefile` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `makefile`: [The Makefile](https://github.com/dateo/testudo/blob/main/Makefile)

[^makefile]: The Makefile
