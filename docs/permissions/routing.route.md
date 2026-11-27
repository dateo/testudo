---
type: Permission
title: "routing.route"
description: "What a permission on Static route (route) allows: its actions, field groups and scopes."
resource: "testudo:permission/routing.route"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# routing.route

The permission resource of [Static route](../model/route.md) in the area `routing`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
routing.route:view
routing.route:update[]@site:<uuid>
routing.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `routing:read` and `routing:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
