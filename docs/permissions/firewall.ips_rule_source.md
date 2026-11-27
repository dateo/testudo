---
type: Permission
title: "firewall.ips_rule_source"
description: "What a permission on IPS rule source (ips_rule_source) allows: its actions, field groups and scopes."
resource: "testudo:permission/firewall.ips_rule_source"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
