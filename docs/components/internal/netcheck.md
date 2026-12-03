---
type: Component
title: "internal/netcheck"
description: "Package netcheck finds where the network devices and Testudo disagree, and what on a device needs a look (N8 of docs/development/design-system/network-devices/ adr-network-devices.md)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/netcheck"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/netcheck/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/netcheck

## Responsibility

Package netcheck finds where the network devices and Testudo disagree, and what on a device needs a look (N8 of docs/development/design-system/network-devices/ adr-network-devices.md).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/netcheck` |
| Files | 3 |

## Uses

- [internal/infra](infra.md)

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/netcheck/](https://github.com/dateo/testudo/blob/main/internal/netcheck/)

[^package]: The package in the repository
