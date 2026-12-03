---
type: Component
title: "internal/sshca"
description: "Package sshca is a minimal SSH user certificate authority for brokered shell access: instead of handing a user a standing key for a target, Testudo signs the user's own public key with a certificate that is valid exactly for the grant window, for exactly the login the resource allows, and only from the user's tunnel addresses."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/sshca"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/sshca/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/sshca

## Responsibility

Package sshca is a minimal SSH user certificate authority for brokered shell access: instead of handing a user a standing key for a target, Testudo signs the user's own public key with a certificate that is valid exactly for the grant window, for exactly the login the resource allows, and only from the user's tunnel addresses.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/sshca` |
| Files | 1 |

## Uses

- [internal/secrets](secrets.md)

## Used by

- [internal/engine](engine.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)

# Citations

- `package`: [internal/sshca/](https://github.com/dateo/testudo/blob/main/internal/sshca/)

[^package]: The package in the repository
