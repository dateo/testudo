---
type: Permission
title: "firewall.ips_policy"
description: "What a permission on Intrusion prevention (ips_policy) allows: its actions, field groups and scopes."
resource: "testudo:permission/firewall.ips_policy"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# firewall.ips_policy

The permission resource of [Intrusion prevention](../model/ips_policy.md) in the area `firewall`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
firewall.ips_policy:view
firewall.ips_policy:update[]@site:<uuid>
firewall.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `firewall:read` and `firewall:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
