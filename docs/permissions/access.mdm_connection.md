---
type: Permission
title: "access.mdm_connection"
description: "What a permission on MDM connection (mdm_connection) allows: its actions, field groups and scopes."
tags: [permissions, authorization, access]
status: stable
timestamp: "2026-12-07T14:36:25Z"
resource: "testudo:permission/access.mdm_connection"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-07T14:36:25Z }
---

# access.mdm_connection

The permission resource of [MDM connection](../model/mdm_connection.md) in the area `access`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
access.mdm_connection:view
access.mdm_connection:update[]@site:<uuid>
access.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `access:read` and `access:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
