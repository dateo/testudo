---
type: Component
title: "internal/confimport"
description: "Package confimport translates the state Testudo kept before the configuration model existed (firewall.json, live WireGuard devices) into model objects."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/confimport"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/confimport/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/confimport

## Responsibility

Package confimport translates the state Testudo kept before the configuration model existed (firewall.json, live WireGuard devices) into model objects.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/confimport` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/firewall](firewall.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)

# Citations

- `package`: [internal/confimport/](https://github.com/dateo/testudo/blob/main/internal/confimport/)

[^package]: The package in the repository
