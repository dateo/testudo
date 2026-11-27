---
type: Permission
title: "iam.oidc_provider"
description: "What a permission on OIDC provider (oidc_provider) allows: its actions, field groups and scopes."
resource: "testudo:permission/iam.oidc_provider"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# iam.oidc_provider

The permission resource of [OIDC provider](../model/oidc_provider.md) in the area `system`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
iam.oidc_provider:view
iam.oidc_provider:update[]@site:<uuid>
system.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `system:read` and `system:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
