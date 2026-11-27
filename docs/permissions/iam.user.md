---
type: Permission
title: "iam.user"
description: "What a permission on User (user) allows: its actions, field groups and scopes."
resource: "testudo:permission/iam.user"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# iam.user

The permission resource of [User](../model/user.md) in the area `system`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `view.personal` |
| Field groups | `` |
| Scopes | global |

# Examples

```
iam.user:view
iam.user:update[]@site:<uuid>
system.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `system:read` and `system:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
