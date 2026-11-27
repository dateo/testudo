---
type: Permission
title: "objects.service"
description: "What a permission on Service (service) allows: its actions, field groups and scopes."
resource: "testudo:permission/objects.service"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# objects.service

The permission resource of [Service](../model/service.md) in the area `objects`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
objects.service:view
objects.service:update[]@site:<uuid>
objects.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `objects:read` and `objects:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
