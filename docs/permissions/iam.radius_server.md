---
type: Permission
title: "iam.radius_server"
description: "What a permission on RADIUS server (radius_server) allows: its actions, field groups and scopes."
tags: [permissions, authorization, system]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/iam.radius_server"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# iam.radius_server

The permission resource of [RADIUS server](../model/radius_server.md) in the area `system`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
iam.radius_server:view
iam.radius_server:update[]@site:<uuid>
system.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `system:read` and `system:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
