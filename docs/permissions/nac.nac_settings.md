---
type: Permission
title: "nac.nac_settings"
description: "What a permission on Network access settings (nac_settings) allows: its actions, field groups and scopes."
tags: [permissions, authorization, nac]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/nac.nac_settings"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# nac.nac_settings

The permission resource of [Network access settings](../model/nac_settings.md) in the area `nac`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site |

# Examples

```
nac.nac_settings:view
nac.nac_settings:update[]@site:<uuid>
nac.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `nac:read` and `nac:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
