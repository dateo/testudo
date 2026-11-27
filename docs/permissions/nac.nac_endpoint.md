---
type: Permission
title: "nac.nac_endpoint"
description: "What a permission on Endpoint (nac_endpoint) allows: its actions, field groups and scopes."
resource: "testudo:permission/nac.nac_endpoint"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# nac.nac_endpoint

The permission resource of [Endpoint](../model/nac_endpoint.md) in the area `nac`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `view.personal` |
| Field groups | `` |
| Scopes | global |

# Examples

```
nac.nac_endpoint:view
nac.nac_endpoint:update[]@site:<uuid>
nac.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `nac:read` and `nac:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
