---
type: Component
title: "internal/diagnose"
description: "Package diagnose answers \"why can't A reach B\": it follows one connection through the node as the kernel and the model see it, step by step, each with its evidence and where to look further (docs/references/history/webui-concept-3.md §9)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/diagnose"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/diagnose/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/diagnose

## Responsibility

Package diagnose answers "why can't A reach B": it follows one connection through the node as the kernel and the model see it, step by step, each with its evidence and where to look further (docs/references/history/webui-concept-3.md §9).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/diagnose` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/intel](intel.md)
- [internal/lanid](lanid.md)
- [internal/model](model.md)
- [internal/netops](netops.md)
- [internal/policylookup](policylookup.md)

## Used by

- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/confapi](confapi.md)
- [internal/engine](engine.md)

# Citations

- `package`: [internal/diagnose/](https://github.com/dateo/testudo/blob/main/internal/diagnose/)

[^package]: The package in the repository
