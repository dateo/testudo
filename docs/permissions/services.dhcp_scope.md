---
type: Permission
title: "services.dhcp_scope"
description: "What a permission on DHCP scope (dhcp_scope) allows: its actions, field groups and scopes."
tags: [permissions, authorization, services]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/services.dhcp_scope"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# services.dhcp_scope

The permission resource of [DHCP scope](../model/dhcp_scope.md) in the area `services`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | site, node |

# Examples

```
services.dhcp_scope:view
services.dhcp_scope:update[]@site:<uuid>
services.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `services:read` and `services:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
