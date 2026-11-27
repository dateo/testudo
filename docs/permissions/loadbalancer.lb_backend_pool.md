---
type: Permission
title: "loadbalancer.lb_backend_pool"
description: "What a permission on Backend pool (lb_backend_pool) allows: its actions, field groups and scopes."
resource: "testudo:permission/loadbalancer.lb_backend_pool"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# loadbalancer.lb_backend_pool

The permission resource of [Backend pool](../model/lb_backend_pool.md) in the area `loadbalancer`; risk medium.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `diagnose` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
loadbalancer.lb_backend_pool:view
loadbalancer.lb_backend_pool:update[]@site:<uuid>
loadbalancer.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `loadbalancer:read` and `loadbalancer:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
