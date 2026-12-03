---
type: Permission
title: "cluster.fence_device"
description: "What a permission on Fence device (fence_device) allows: its actions, field groups and scopes."
tags: [permissions, authorization, cluster]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/cluster.fence_device"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# cluster.fence_device

The permission resource of [Fence device](../model/fence_device.md) in the area `cluster`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `fence` |
| Field groups | `` |
| Scopes | global |

# Examples

```
cluster.fence_device:view
cluster.fence_device:update[]@site:<uuid>
cluster.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `cluster:read` and `cluster:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
