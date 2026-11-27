---
type: Component
title: "internal/ipsecstage"
description: "Package ipsecstage applies the model's IPsec tunnels: strongSwan's charon runs as a managed daemon, and the tunnels are loaded into it over its control socket (vici) by the privileged side."
resource: "testudo:go/internal/ipsecstage"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/ipsecstage/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/ipsecstage

## Responsibility

Package ipsecstage applies the model's IPsec tunnels: strongSwan's charon runs as a managed daemon, and the tunnels are loaded into it over its control socket (vici) by the privileged side.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/ipsecstage` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
