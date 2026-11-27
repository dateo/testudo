---
type: Permission
title: "cluster.rollout_policy"
description: "What a permission on Rollout policy (rollout_policy) allows: its actions, field groups and scopes."
resource: "testudo:permission/cluster.rollout_policy"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# cluster.rollout_policy

The permission resource of [Rollout policy](../model/rollout_policy.md) in the area `cluster`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
cluster.rollout_policy:view
cluster.rollout_policy:update[]@site:<uuid>
cluster.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `cluster:read` and `cluster:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
