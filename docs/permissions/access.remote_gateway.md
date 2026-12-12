---
type: Permission
title: "access.remote_gateway"
description: "What a permission on Remote gateway (remote_gateway) allows: its actions, field groups and scopes."
tags: [permissions, authorization, access]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:permission/access.remote_gateway"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# access.remote_gateway

The permission resource of [Remote gateway](../model/remote_gateway.md) in the area `access`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
access.remote_gateway:view
access.remote_gateway:update[]@site:<uuid>
access.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `access:read` and `access:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
