---
type: Permission
title: "services.dns_resolver"
description: "What a permission on DNS resolver (dns_resolver) allows: its actions, field groups and scopes."
resource: "testudo:permission/services.dns_resolver"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# services.dns_resolver

The permission resource of [DNS resolver](../model/dns_resolver.md) in the area `services`; risk medium.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
services.dns_resolver:view
services.dns_resolver:update[]@site:<uuid>
services.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `services:read` and `services:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
