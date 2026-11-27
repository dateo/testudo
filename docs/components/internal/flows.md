---
type: Component
title: "internal/flows"
description: "Package flows aggregates packet-level updates into bidirectional 5-tuple summaries."
resource: "testudo:go/internal/flows"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/flows/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/flows

## Responsibility

Package flows aggregates packet-level updates into bidirectional 5-tuple summaries.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/flows` |
| Files | 5 |

## Uses

- [internal/counters](counters.md)
- [internal/services](services.md)

## Used by

- [internal/analyzers](analyzers.md)
- [internal/capture](capture.md)
- [internal/collectors](collectors.md)
- [internal/engine](engine.md)
- [internal/flowattr](flowattr.md)
- [internal/flowcorr](flowcorr.md)
- [internal/incidents](incidents.md)
- [internal/ipfix](ipfix.md)
- [internal/netops](netops.md)
- [internal/topology](topology.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

[^package]: The package in the repository
