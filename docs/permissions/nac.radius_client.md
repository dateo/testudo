---
type: Permission
title: "nac.radius_client"
description: "What a permission on RADIUS client (radius_client) allows: its actions, field groups and scopes."
resource: "testudo:permission/nac.radius_client"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# nac.radius_client

The permission resource of [RADIUS client](../model/radius_client.md) in the area `nac`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
nac.radius_client:view
nac.radius_client:update[]@site:<uuid>
nac.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `nac:read` and `nac:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
