---
type: Technology
title: "LDAP"
description: "Directory sign-in and group lookup against Active Directory and other LDAP servers."
tech: go:github.com/go-ldap/ldap/v3, go:github.com/jimlambrt/gldap
status: draft
tags: [directory, ldap]
sources:
  - id: ldap
    resource: "https://github.com/dateo/testudo/blob/main/internal/dirauth/ldap.go"
    title: "LDAP authentication"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# LDAP

LDAP is the protocol of directories such as Active Directory and OpenLDAP. go-ldap is the client; gldap is an LDAP server library the tests run as a fake directory.

## Why Testudo uses it

Many networks already keep their people and groups in a directory.

## How Testudo uses it

Directory authentication binds as the user (or searches with a service account, then binds), then reads the groups for the role mapping.[^ldap]

## Debugging

- `ldapsearch -H ldaps://<server> -D <bind dn> -W -b <base> '(sAMAccountName=<user>)' memberOf` repeats the lookup.
- LDAPS failures are almost always the CA: the server's chain must be trusted by the node.

## Upstream

- [go-ldap](https://github.com/go-ldap/ldap)
- [gldap](https://github.com/jimlambrt/gldap)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/go-ldap/ldap/v3` | v3.4.14 | MIT | `go.mod` |
| `github.com/jimlambrt/gldap` | v0.1.14 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `ldap`: [LDAP authentication](https://github.com/dateo/testudo/blob/main/internal/dirauth/ldap.go)

[^ldap]: LDAP authentication
