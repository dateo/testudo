---
type: Permission
title: "discovery.device_merge"
description: "What a permission on Device merge (device_merge) allows: its actions, field groups and scopes."
resource: "testudo:permission/discovery.device_merge"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
