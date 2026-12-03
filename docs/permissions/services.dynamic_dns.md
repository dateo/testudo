---
type: Permission
title: "services.dynamic_dns"
description: "What a permission on Dynamic DNS (dynamic_dns) allows: its actions, field groups and scopes."
tags: [permissions, authorization, services]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/services.dynamic_dns"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# services.dynamic_dns

The permission resource of [Dynamic DNS](../model/dynamic_dns.md) in the area `services`; risk medium.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `dynamic_dns.update` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
services.dynamic_dns:view
services.dynamic_dns:update[]@site:<uuid>
services.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `services:read` and `services:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
