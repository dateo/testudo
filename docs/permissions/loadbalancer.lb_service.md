---
type: Permission
title: "loadbalancer.lb_service"
description: "What a permission on Load balancer service (lb_service) allows: its actions, field groups and scopes."
tags: [permissions, authorization, loadbalancer]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/loadbalancer.lb_service"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# loadbalancer.lb_service

The permission resource of [Load balancer service](../model/lb_service.md) in the area `loadbalancer`; risk medium.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
loadbalancer.lb_service:view
loadbalancer.lb_service:update[]@site:<uuid>
loadbalancer.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `loadbalancer:read` and `loadbalancer:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
