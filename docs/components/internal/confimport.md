---
type: Component
title: "internal/confimport"
description: "Package confimport translates the state Testudo kept before the configuration model existed (firewall.json, live WireGuard devices) into model objects."
resource: "testudo:go/internal/confimport"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/confimport/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/confimport

## Responsibility

Package confimport translates the state Testudo kept before the configuration model existed (firewall.json, live WireGuard devices) into model objects.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/confimport` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/firewall](firewall.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)

[^package]: The package in the repository
