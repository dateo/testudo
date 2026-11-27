---
type: Component
title: "internal/extdata"
description: "Package extdata makes the node's external data readable (ADR 0032): one catalogue of every data object, whatever store holds its data (threat lists and reference sources in the intel store, URL-table aliases in the alias feed, IPS rule sources in the IPS rule store), each addressed by a key and described by the same entry."
resource: "testudo:go/internal/extdata"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/extdata/"
generated: { by: process:docgen, at: 2026-11-27T07:42:15Z }
---

# internal/extdata

## Responsibility

Package extdata makes the node's external data readable (ADR 0032): one catalogue of every data object, whatever store holds its data (threat lists and reference sources in the intel store, URL-table aliases in the alias feed, IPS rule sources in the IPS rule store), each addressed by a key and described by the same entry.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/extdata` |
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

[^package]: The package in the repository
