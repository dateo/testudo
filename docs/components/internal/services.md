---
type: Component
title: "internal/services"
description: "Package services names L4 ports (ADR 0016): a small curated overlay of the protocols that carry most traffic, with friendly names and whether they are encrypted, over the IANA Service Name and Port Number Registry (embedded, rebuilt by go generate)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/services"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/services/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/services

## Responsibility

Package services names L4 ports (ADR 0016): a small curated overlay of the protocols that carry most traffic, with friendly names and whether they are encrypted, over the IANA Service Name and Port Number Registry (embedded, rebuilt by go generate).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/services` |
| Files | 1 |

## Used by

- [internal/confapi](confapi.md)
- [internal/confstore](confstore.md)
- [internal/flows](flows.md)
- [internal/fwrender](fwrender.md)
- [internal/policylookup](policylookup.md)

# Citations

- `package`: [internal/services/](https://github.com/dateo/testudo/blob/main/internal/services/)

[^package]: The package in the repository
