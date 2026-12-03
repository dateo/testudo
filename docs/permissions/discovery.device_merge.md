---
type: Permission
title: "discovery.device_merge"
description: "What a permission on Device merge (device_merge) allows: its actions, field groups and scopes."
tags: [permissions, authorization, inventory]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/discovery.device_merge"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# discovery.device_merge

The permission resource of [Device merge](../model/device_merge.md) in the area `inventory`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
discovery.device_merge:view
discovery.device_merge:update[]@site:<uuid>
inventory.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `inventory:read` and `inventory:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
