---
type: Component
title: "internal/auth"
description: "Package auth stores Web UI users in a JSON file at ~/.testudo/users.json: bcrypt password hashes, a role, and an optional TOTP secret."
resource: "testudo:go/internal/auth"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/auth/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/auth

## Responsibility

Package auth stores Web UI users in a JSON file at ~/.testudo/users.json: bcrypt password hashes, a role, and an optional TOTP secret.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/auth` |
| Files | 2 |

## Used by

- [internal/engine](engine.md)
- [internal/identity](identity.md)
- [internal/localauth](localauth.md)
- [internal/pam](pam.md)
- [internal/web](web.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)

[^package]: The package in the repository
