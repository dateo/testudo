---
type: Component
title: "internal/firewall"
description: "Package firewall reads the policy file of the firewall manager Testudo had before the configuration model (firewall.json)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/firewall"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/firewall/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/firewall

## Responsibility

Package firewall reads the policy file of the firewall manager Testudo had before the configuration model (firewall.json).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/firewall` |
| Files | 1 |

## Uses

- [internal/netops](netops.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/confimport](confimport.md)
- [internal/engine](engine.md)

# Citations

- `package`: [internal/firewall/](https://github.com/dateo/testudo/blob/main/internal/firewall/)

[^package]: The package in the repository
