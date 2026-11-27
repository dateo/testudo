---
type: Permission
title: "routing.path_policy"
description: "What a permission on Path policy (path_policy) allows: its actions, field groups and scopes."
resource: "testudo:permission/routing.path_policy"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# routing.path_policy

The permission resource of [Path policy](../model/path_policy.md) in the area `routing`; risk medium.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
routing.path_policy:view
routing.path_policy:update[]@site:<uuid>
routing.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `routing:read` and `routing:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
