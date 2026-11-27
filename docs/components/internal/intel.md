---
type: Component
title: "internal/intel"
description: "Package intel keeps network intelligence on the node: where addresses are (country), who runs them (autonomous system), which service they belong to (cloud and SaaS ranges), and which are known to be hostile (threat lists of addresses, domains and URLs)."
resource: "testudo:go/internal/intel"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/intel/"
generated: { by: process:docgen, at: 2026-11-27T07:04:29Z }
---

# internal/intel

## Responsibility

Package intel keeps network intelligence on the node: where addresses are (country), who runs them (autonomous system), which service they belong to (cloud and SaaS ranges), and which are known to be hostile (threat lists of addresses, domains and URLs).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/intel` |
| Files | 17 |

## Used by

- [internal/confapi](confapi.md)
- [internal/diagnose](diagnose.md)
- [internal/engine](engine.md)
- [internal/extdata](extdata.md)
- [internal/flowattr](flowattr.md)
- [internal/fwrender](fwrender.md)
- [internal/ips](ips.md)
- [internal/storage](storage.md)
- [internal/web](web.md)

## Technologies

- [maxmind](../../technologies/go/maxmind.md)

[^package]: The package in the repository
