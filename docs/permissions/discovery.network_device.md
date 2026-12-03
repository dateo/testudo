---
type: Permission
title: "discovery.network_device"
description: "What a permission on Network device (network_device) allows: its actions, field groups and scopes."
tags: [permissions, authorization, discovery]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/discovery.network_device"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# discovery.network_device

The permission resource of [Network device](../model/network_device.md) in the area `discovery`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
discovery.network_device:view
discovery.network_device:update[]@site:<uuid>
discovery.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `discovery:read` and `discovery:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
