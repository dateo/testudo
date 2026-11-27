---
type: Permission
title: "routing.ospf_area"
description: "What a permission on OSPF area (ospf_area) allows: its actions, field groups and scopes."
resource: "testudo:permission/routing.ospf_area"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# routing.ospf_area

The permission resource of [OSPF area](../model/ospf_area.md) in the area `routing`; risk medium.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | site, node |

# Examples

```
routing.ospf_area:view
routing.ospf_area:update[]@site:<uuid>
routing.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `routing:read` and `routing:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
