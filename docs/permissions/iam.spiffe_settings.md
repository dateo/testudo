---
type: Permission
title: "iam.spiffe_settings"
description: "What a permission on SPIFFE settings (spiffe_settings) allows: its actions, field groups and scopes."
tags: [permissions, authorization, system]
status: stable
timestamp: "2026-12-19T10:53:08Z"
resource: "testudo:permission/iam.spiffe_settings"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-19T10:53:08Z }
---

# iam.spiffe_settings

The permission resource of [SPIFFE settings](../model/spiffe_settings.md) in the area `system`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
iam.spiffe_settings:view
iam.spiffe_settings:update[]@site:<uuid>
system.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `system:read` and `system:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
