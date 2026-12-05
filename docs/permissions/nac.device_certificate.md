---
type: Permission
title: "nac.device_certificate"
description: "What a permission on Device certificate (device_certificate) allows: its actions, field groups and scopes."
tags: [permissions, authorization, nac]
status: stable
timestamp: "2026-12-05T17:13:37Z"
resource: "testudo:permission/nac.device_certificate"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-05T17:13:37Z }
---

# nac.device_certificate

The permission resource of [Device certificate](../model/device_certificate.md) in the area `nac`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `view.personal` |
| Field groups | `` |
| Scopes | global |

# Examples

```
nac.device_certificate:view
nac.device_certificate:update[]@site:<uuid>
nac.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `nac:read` and `nac:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
