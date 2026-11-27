---
type: Permission
title: "iam.tacacs_server"
description: "What a permission on TACACS+ server (tacacs_server) allows: its actions, field groups and scopes."
resource: "testudo:permission/iam.tacacs_server"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# iam.tacacs_server

The permission resource of [TACACS+ server](../model/tacacs_server.md) in the area `system`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
iam.tacacs_server:view
iam.tacacs_server:update[]@site:<uuid>
system.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `system:read` and `system:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
