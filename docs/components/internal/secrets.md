---
type: Component
title: "internal/secrets"
description: "Package secrets is the node-local store for key material: WireGuard private and preshared keys, later certificate keys."
resource: "testudo:go/internal/secrets"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/secrets/"
generated: { by: process:docgen, at: 2026-11-30T09:40:30Z }
---

# internal/secrets

## Responsibility

Package secrets is the node-local store for key material: WireGuard private and preshared keys, later certificate keys.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/secrets` |
| Files | 1 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/cluster](cluster.md)
- [internal/engine](engine.md)
- [internal/netops](netops.md)
- [internal/pki](pki.md)
- [internal/sshca](sshca.md)
- [internal/wgstage](wgstage.md)

[^package]: The package in the repository
