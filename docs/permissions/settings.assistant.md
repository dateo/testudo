---
type: Permission
title: "settings.assistant"
description: "What a permission on Assistant allows: its actions, field groups and scopes."
tags: [permissions, authorization, settings]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/settings.assistant"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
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

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
