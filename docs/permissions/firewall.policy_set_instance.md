---
type: Permission
title: "firewall.policy_set_instance"
description: "What a permission on Policy set instance (policy_set_instance) allows: its actions, field groups and scopes."
tags: [permissions, authorization, firewall]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/firewall.policy_set_instance"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# firewall.policy_set_instance

The permission resource of [Policy set instance](../model/policy_set_instance.md) in the area `firewall`; risk medium.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
firewall.policy_set_instance:view
firewall.policy_set_instance:update[]@site:<uuid>
firewall.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `firewall:read` and `firewall:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
