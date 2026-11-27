---
type: Component
title: "internal/diagnose"
description: "Package diagnose answers \"why can't A reach B\": it follows one connection through the node as the kernel and the model see it, step by step, each with its evidence and where to look further (docs/references/history/webui-concept-3.md §9)."
resource: "testudo:go/internal/diagnose"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/diagnose/"
generated: { by: process:docgen, at: 2026-11-27T13:58:14Z }
---

# internal/diagnose

## Responsibility

Package diagnose answers "why can't A reach B": it follows one connection through the node as the kernel and the model see it, step by step, each with its evidence and where to look further (docs/references/history/webui-concept-3.md §9).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/diagnose` |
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

[^package]: The package in the repository
