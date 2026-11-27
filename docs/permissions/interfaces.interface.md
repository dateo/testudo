---
type: Permission
title: "interfaces.interface"
description: "What a permission on Interface (interface) allows: its actions, field groups and scopes."
resource: "testudo:permission/interfaces.interface"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# interfaces.interface

The permission resource of [Interface](../model/interface.md) in the area `interfaces`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
interfaces.interface:view
interfaces.interface:update[]@site:<uuid>
interfaces.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `interfaces:read` and `interfaces:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
