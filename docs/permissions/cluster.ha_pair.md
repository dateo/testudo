---
type: Permission
title: "cluster.ha_pair"
description: "What a permission on HA pair (ha_pair) allows: its actions, field groups and scopes."
tags: [permissions, authorization, cluster]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/cluster.ha_pair"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# cluster.ha_pair

The permission resource of [HA pair](../model/ha_pair.md) in the area `cluster`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | site |

# Examples

```
cluster.ha_pair:view
cluster.ha_pair:update[]@site:<uuid>
cluster.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `cluster:read` and `cluster:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
