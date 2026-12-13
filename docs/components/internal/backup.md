---
type: Component
title: "internal/backup"
description: "Package backup writes and restores an encrypted copy of what a node needs to come back after it is lost: the configuration model with its history, the secrets the model refers to (tunnel keys, certificate keys, the cluster's key and authority), the console's users, settings, the SSH user CA, TLS material and the ACME account."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-12T20:24:14Z"
resource: "testudo:go/internal/backup"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/backup/"
generated: { by: process:docgen, at: 2026-12-12T20:24:14Z }
---

# internal/backup

## Responsibility

Package backup writes and restores an encrypted copy of what a node needs to come back after it is lost: the configuration model with its history, the secrets the model refers to (tunnel keys, certificate keys, the cluster's key and authority), the console's users, settings, the SSH user CA, TLS material and the ACME account.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/backup` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/update](update.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)

# Citations

- `package`: [internal/backup/](https://github.com/dateo/testudo/blob/main/internal/backup/)

[^package]: The package in the repository
