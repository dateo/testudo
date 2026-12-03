---
type: Component
title: "internal/pki"
description: "Package pki is the appliance's internal certificate authority: it issues server certificates for services that are published without a public certificate."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/pki"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/pki/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/pki

## Responsibility

Package pki is the appliance's internal certificate authority: it issues server certificates for services that are published without a public certificate.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/pki` |
| Files | 4 |

## Uses

- [internal/secrets](secrets.md)

## Used by

- [internal/cluster](cluster.md)
- [internal/engine](engine.md)

# Citations

- `package`: [internal/pki/](https://github.com/dateo/testudo/blob/main/internal/pki/)

[^package]: The package in the repository
