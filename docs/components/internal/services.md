---
type: Component
title: "internal/services"
description: "Package services names L4 ports (ADR 0016): a small curated overlay of the protocols that carry most traffic, with friendly names and whether they are encrypted, over the IANA Service Name and Port Number Registry (embedded, rebuilt by go generate)."
resource: "testudo:go/internal/services"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/services/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/services

## Responsibility

Package services names L4 ports (ADR 0016): a small curated overlay of the protocols that carry most traffic, with friendly names and whether they are encrypted, over the IANA Service Name and Port Number Registry (embedded, rebuilt by go generate).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/services` |
| Files | 1 |

## Used by

- [internal/confapi](confapi.md)
- [internal/confstore](confstore.md)
- [internal/flows](flows.md)
- [internal/fwrender](fwrender.md)
- [internal/policylookup](policylookup.md)

[^package]: The package in the repository
