---
type: Component
title: "internal/extdata"
description: "Package extdata makes the node's external data readable (ADR 0032): one catalogue of every data object, whatever store holds its data (threat lists and reference sources in the intel store, URL-table aliases in the alias feed, IPS rule sources in the IPS rule store), each addressed by a key and described by the same entry."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/extdata"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/extdata/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/extdata

## Responsibility

Package extdata makes the node's external data readable (ADR 0032): one catalogue of every data object, whatever store holds its data (threat lists and reference sources in the intel store, URL-table aliases in the alias feed, IPS rule sources in the IPS rule store), each addressed by a key and described by the same entry.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/extdata` |
| Files | 4 |

## Uses

- [internal/aliasfeed](aliasfeed.md)
- [internal/dnstap](dnstap.md)
- [internal/intel](intel.md)
- [internal/ips](ips.md)
- [internal/model](model.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)

# Citations

- `package`: [internal/extdata/](https://github.com/dateo/testudo/blob/main/internal/extdata/)

[^package]: The package in the repository
