---
type: Permission
title: "interfaces.bond"
description: "What a permission on Bond (bond) allows: its actions, field groups and scopes."
resource: "testudo:permission/interfaces.bond"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# interfaces.bond

The permission resource of [Bond](../model/bond.md) in the area `interfaces`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | node |

# Examples

```
interfaces.bond:view
interfaces.bond:update[]@site:<uuid>
interfaces.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `interfaces:read` and `interfaces:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
