---
type: Permission
title: "routing.policy_route"
description: "What a permission on Policy route (policy_route) allows: its actions, field groups and scopes."
tags: [permissions, authorization, routing]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/routing.policy_route"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# routing.policy_route

The permission resource of [Policy route](../model/policy_route.md) in the area `routing`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
routing.policy_route:view
routing.policy_route:update[]@site:<uuid>
routing.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `routing:read` and `routing:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
