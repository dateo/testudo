---
type: Permission
title: "cluster.site"
description: "What a permission on Site (site) allows: its actions, field groups and scopes."
tags: [permissions, authorization, cluster]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/cluster.site"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# cluster.site

The permission resource of [Site](../model/site.md) in the area `cluster`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
cluster.site:view
cluster.site:update[]@site:<uuid>
cluster.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `cluster:read` and `cluster:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
