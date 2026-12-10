---
type: Permission
title: "access.voucher_batch"
description: "What a permission on Guest vouchers (voucher_batch) allows: its actions, field groups and scopes."
tags: [permissions, authorization, access]
status: stable
timestamp: "2026-12-10T12:40:40Z"
resource: "testudo:permission/access.voucher_batch"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-10T12:40:40Z }
---

# access.voucher_batch

The permission resource of [Guest vouchers](../model/voucher_batch.md) in the area `access`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `export` |
| Field groups | `` |
| Scopes | global, site |

# Examples

```
access.voucher_batch:view
access.voucher_batch:update[]@site:<uuid>
access.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `access:read` and `access:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
