---
type: Component
title: "internal/intel"
description: "Package intel keeps network intelligence on the node: where addresses are (country), who runs them (autonomous system), which service they belong to (cloud and SaaS ranges), and which are known to be hostile (threat lists of addresses, domains and URLs)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/intel"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/intel/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/intel

## Responsibility

Package intel keeps network intelligence on the node: where addresses are (country), who runs them (autonomous system), which service they belong to (cloud and SaaS ranges), and which are known to be hostile (threat lists of addresses, domains and URLs).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/intel` |
| Files | 18 |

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

# Citations

- `package`: [internal/intel/](https://github.com/dateo/testudo/blob/main/internal/intel/)

[^package]: The package in the repository
