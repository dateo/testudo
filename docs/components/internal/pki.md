---
type: Component
title: "internal/pki"
description: "Package pki is the appliance's internal certificate authority: it issues server certificates for services that are published without a public certificate."
resource: "testudo:go/internal/pki"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/pki/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/pki

## Responsibility

Package pki is the appliance's internal certificate authority: it issues server certificates for services that are published without a public certificate.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/pki` |
| Files | 4 |

## Uses

- [internal/secrets](secrets.md)

## Used by

- [internal/cluster](cluster.md)
- [internal/engine](engine.md)

[^package]: The package in the repository
