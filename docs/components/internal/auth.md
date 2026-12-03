---
type: Component
title: "internal/auth"
description: "Package auth stores Web UI users in a JSON file at ~/.testudo/users.json: bcrypt password hashes, a role, and an optional TOTP secret."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/auth"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/auth/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/auth

## Responsibility

Package auth stores Web UI users in a JSON file at ~/.testudo/users.json: bcrypt password hashes, a role, and an optional TOTP secret.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/auth` |
| Files | 2 |

## Used by

- [internal/engine](engine.md)
- [internal/identity](identity.md)
- [internal/localauth](localauth.md)
- [internal/pam](pam.md)
- [internal/web](web.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)

# Citations

- `package`: [internal/auth/](https://github.com/dateo/testudo/blob/main/internal/auth/)

[^package]: The package in the repository
