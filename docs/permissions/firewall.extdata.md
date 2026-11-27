---
type: Permission
title: "firewall.extdata"
description: "What a permission on External data allows: its actions, field groups and scopes."
resource: "testudo:permission/firewall.extdata"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T06:47:56Z }
---

# firewall.extdata

The permission resource of External data in the area `firewall`; risk low.

| | |
| --- | --- |
| Actions | `view`, `export` |
| Field groups | `` |
| Scopes |  |

# Examples

```
firewall.extdata:view
firewall.extdata:update[]@site:<uuid>
firewall.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `firewall:read` and `firewall:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
