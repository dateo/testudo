---
type: Permission
title: "loadbalancer.middleware"
description: "What a permission on Middleware (middleware) allows: its actions, field groups and scopes."
tags: [permissions, authorization, loadbalancer]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/loadbalancer.middleware"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# loadbalancer.middleware

The permission resource of [Middleware](../model/middleware.md) in the area `loadbalancer`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
loadbalancer.middleware:view
loadbalancer.middleware:update[]@site:<uuid>
loadbalancer.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `loadbalancer:read` and `loadbalancer:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
