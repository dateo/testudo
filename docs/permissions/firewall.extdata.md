---
type: Permission
title: "firewall.extdata"
description: "What a permission on External data allows: its actions, field groups and scopes."
tags: [permissions, authorization, firewall]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/firewall.extdata"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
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

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
