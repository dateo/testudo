---
type: Component
title: "internal/netcheck"
description: "Package netcheck finds where the network devices and Testudo disagree, and what on a device needs a look (N8 of docs/development/design-system/network-devices/ adr-network-devices.md)."
resource: "testudo:go/internal/netcheck"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/netcheck/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/netcheck

## Responsibility

Package netcheck finds where the network devices and Testudo disagree, and what on a device needs a look (N8 of docs/development/design-system/network-devices/ adr-network-devices.md).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/netcheck` |
| Files | 3 |

## Uses

- [internal/infra](infra.md)

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

[^package]: The package in the repository
