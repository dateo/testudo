---
type: Component
title: "internal/firewall"
description: "Package firewall reads the policy file of the firewall manager Testudo had before the configuration model (firewall.json)."
resource: "testudo:go/internal/firewall"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/firewall/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/firewall

## Responsibility

Package firewall reads the policy file of the firewall manager Testudo had before the configuration model (firewall.json).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/firewall` |
| Files | 1 |

## Uses

- [internal/netops](netops.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/confimport](confimport.md)
- [internal/engine](engine.md)

[^package]: The package in the repository
