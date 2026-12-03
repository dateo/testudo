---
type: Component
title: "internal/dirauth"
description: "Package dirauth proves a user name and password against a directory: an LDAP server or Active Directory, or a RADIUS server."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/dirauth"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/dirauth/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/dirauth

## Responsibility

Package dirauth proves a user name and password against a directory: an LDAP server or Active Directory, or a RADIUS server.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/dirauth` |
| Files | 6 |

## Uses

- [internal/model](model.md)

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

## Technologies

- [freeradius](../../technologies/daemons/freeradius.md)
- [ldap](../../technologies/go/ldap.md)
- [tacacs](../../technologies/go/tacacs.md)

# Citations

- `package`: [internal/dirauth/](https://github.com/dateo/testudo/blob/main/internal/dirauth/)

[^package]: The package in the repository
