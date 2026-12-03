---
type: Permission
title: "iam.sign_in_settings"
description: "What a permission on Sign-in settings (sign_in_settings) allows: its actions, field groups and scopes."
tags: [permissions, authorization, system]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/iam.sign_in_settings"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# iam.sign_in_settings

The permission resource of [Sign-in settings](../model/sign_in_settings.md) in the area `system`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
iam.sign_in_settings:view
iam.sign_in_settings:update[]@site:<uuid>
system.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `system:read` and `system:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
