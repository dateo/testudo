---
type: Component
title: "internal/ipsecstage"
description: "Package ipsecstage applies the model's IPsec tunnels: strongSwan's charon runs as a managed daemon, and the tunnels are loaded into it over its control socket (vici) by the privileged side."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/ipsecstage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/ipsecstage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/ipsecstage

## Responsibility

Package ipsecstage applies the model's IPsec tunnels: strongSwan's charon runs as a managed daemon, and the tunnels are loaded into it over its control socket (vici) by the privileged side.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/ipsecstage` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/ipsecstage/](https://github.com/dateo/testudo/blob/main/internal/ipsecstage/)

[^package]: The package in the repository
