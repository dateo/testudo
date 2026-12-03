---
type: Permission
title: "discovery.infra_discovery"
description: "What a permission on Infrastructure discovery (infra_discovery) allows: its actions, field groups and scopes."
tags: [permissions, authorization, discovery]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/discovery.infra_discovery"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# discovery.infra_discovery

The permission resource of [Infrastructure discovery](../model/infra_discovery.md) in the area `discovery`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
discovery.infra_discovery:view
discovery.infra_discovery:update[]@site:<uuid>
discovery.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `discovery:read` and `discovery:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
