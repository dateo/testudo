---
type: Permission
title: "access.access_resource"
description: "What a permission on Access resource (access_resource) allows: its actions, field groups and scopes."
resource: "testudo:permission/access.access_resource"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# access.access_resource

The permission resource of [Access resource](../model/access_resource.md) in the area `access`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
access.access_resource:view
access.access_resource:update[]@site:<uuid>
access.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `access:read` and `access:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
