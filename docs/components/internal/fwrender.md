---
type: Component
title: "internal/fwrender"
description: "Package fwrender turns the configuration model into one nftables ruleset for one node: zones as interface sets, aliases as address and port sets, ordered filter rules, the lock-out baseline, and NAT."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/fwrender"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/fwrender

## Responsibility

Package fwrender turns the configuration model into one nftables ruleset for one node: zones as interface sets, aliases as address and port sets, ordered filter rules, the lock-out baseline, and NAT.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/fwrender` |
| Files | 5 |

## Uses

- [internal/confstore](confstore.md)
- [internal/harender](harender.md)
- [internal/intel](intel.md)
- [internal/mesh](mesh.md)
- [internal/model](model.md)
- [internal/services](services.md)
- [internal/svcrender](svcrender.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/fwstage](fwstage.md)
- [internal/ipsstage](ipsstage.md)
- [internal/web](web.md)
- [internal/xdpstage](xdpstage.md)

# Citations

- `package`: [internal/fwrender/](https://github.com/dateo/testudo/blob/main/internal/fwrender/)

[^package]: The package in the repository
