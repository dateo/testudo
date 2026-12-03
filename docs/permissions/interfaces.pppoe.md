---
type: Permission
title: "interfaces.pppoe"
description: "What a permission on PPPoE link (pppoe) allows: its actions, field groups and scopes."
tags: [permissions, authorization, interfaces]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/interfaces.pppoe"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# interfaces.pppoe

The permission resource of [PPPoE link](../model/pppoe.md) in the area `interfaces`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | node |

# Examples

```
interfaces.pppoe:view
interfaces.pppoe:update[]@site:<uuid>
interfaces.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `interfaces:read` and `interfaces:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
