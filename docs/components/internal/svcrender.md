---
type: Component
title: "internal/svcrender"
description: "Package svcrender renders the network services a node offers on its interfaces: DHCPv4 and DHCPv6 (Kea), router advertisements (radvd), a caching DNS resolver (Unbound) and NTP (chrony)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/svcrender"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/svcrender

## Responsibility

Package svcrender renders the network services a node offers on its interfaces: DHCPv4 and DHCPv6 (Kea), router advertisements (radvd), a caching DNS resolver (Unbound) and NTP (chrony).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/svcrender` |
| Files | 7 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)

## Used by

- [internal/engine](engine.md)
- [internal/fwrender](fwrender.md)
- [internal/svcstage](svcstage.md)

# Citations

- `package`: [internal/svcrender/](https://github.com/dateo/testudo/blob/main/internal/svcrender/)

[^package]: The package in the repository
