---
type: Permission
title: "cluster.cluster_node"
description: "What a permission on Cluster node (cluster_node) allows: its actions, field groups and scopes."
tags: [permissions, authorization, cluster]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/cluster.cluster_node"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# cluster.cluster_node

The permission resource of [Cluster node](../model/cluster_node.md) in the area `cluster`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `diagnose` |
| Field groups | `` |
| Scopes | global |

# Examples

```
cluster.cluster_node:view
cluster.cluster_node:update[]@site:<uuid>
cluster.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `cluster:read` and `cluster:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
