---
type: Permission
title: "access.access_grant"
description: "What a permission on Access grant (access_grant) allows: its actions, field groups and scopes."
tags: [permissions, authorization, access]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/access.access_grant"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# access.access_grant

The permission resource of [Access grant](../model/access_grant.md) in the area `access`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `session.kill` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
access.access_grant:view
access.access_grant:update[]@site:<uuid>
access.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `access:read` and `access:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
