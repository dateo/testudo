---
type: Permission
title: "settings.assistant"
description: "What a permission on Assistant allows: its actions, field groups and scopes."
resource: "testudo:permission/settings.assistant"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T12:10:35Z }
---

# settings.assistant

The permission resource of Assistant in the area `settings`; risk low.

| | |
| --- | --- |
| Actions | `view` |
| Field groups | `` |
| Scopes |  |

# Examples

```
settings.assistant:view
settings.assistant:update[]@site:<uuid>
settings.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `settings:read` and `settings:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
