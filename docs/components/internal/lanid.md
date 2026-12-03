---
type: Component
title: "internal/lanid"
description: "Package lanid knows which user is behind an address of the LAN: the switches and access points that authenticate users with 802.1X, and VPN concentrators, report sessions over RADIUS accounting; WireGuard peers name their user in the model."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/lanid"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/lanid/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/lanid

## Responsibility

Package lanid knows which user is behind an address of the LAN: the switches and access points that authenticate users with 802.1X, and VPN concentrators, report sessions over RADIUS accounting; WireGuard peers name their user in the model.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/lanid` |
| Files | 4 |

## Uses

- [internal/confstore](confstore.md)
- [internal/identity](identity.md)
- [internal/model](model.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/diagnose](diagnose.md)
- [internal/engine](engine.md)
- [internal/policylookup](policylookup.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/lanid/](https://github.com/dateo/testudo/blob/main/internal/lanid/)

[^package]: The package in the repository
