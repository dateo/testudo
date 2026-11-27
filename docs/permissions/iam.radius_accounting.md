---
type: Permission
title: "iam.radius_accounting"
description: "What a permission on RADIUS accounting (radius_accounting) allows: its actions, field groups and scopes."
resource: "testudo:permission/iam.radius_accounting"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# iam.radius_accounting

The permission resource of [RADIUS accounting](../model/radius_accounting.md) in the area `system`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
iam.radius_accounting:view
iam.radius_accounting:update[]@site:<uuid>
system.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `system:read` and `system:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
