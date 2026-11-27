---
type: Permission
title: "objects.credential"
description: "What a permission on Credential (credential) allows: its actions, field groups and scopes."
resource: "testudo:permission/objects.credential"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# objects.credential

The permission resource of [Credential](../model/credential.md) in the area `objects`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `credential.use`, `credential.test` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
objects.credential:view
objects.credential:update[]@site:<uuid>
objects.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `objects:read` and `objects:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
