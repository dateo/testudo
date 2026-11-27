---
type: Permission
title: "settings.ai_endpoint"
description: "What a permission on AI model endpoint (ai_endpoint) allows: its actions, field groups and scopes."
resource: "testudo:permission/settings.ai_endpoint"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T12:10:35Z }
---

# settings.ai_endpoint

The permission resource of [AI model endpoint](../model/ai_endpoint.md) in the area `system`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site |

# Examples

```
settings.ai_endpoint:view
settings.ai_endpoint:update[]@site:<uuid>
system.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `system:read` and `system:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
