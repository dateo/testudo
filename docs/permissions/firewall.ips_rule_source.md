---
type: Permission
title: "firewall.ips_rule_source"
description: "What a permission on IPS rule source (ips_rule_source) allows: its actions, field groups and scopes."
tags: [permissions, authorization, firewall]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/firewall.ips_rule_source"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# firewall.ips_rule_source

The permission resource of [IPS rule source](../model/ips_rule_source.md) in the area `firewall`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global |

# Examples

```
firewall.ips_rule_source:view
firewall.ips_rule_source:update[]@site:<uuid>
firewall.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `firewall:read` and `firewall:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
