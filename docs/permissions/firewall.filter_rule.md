---
type: Permission
title: "firewall.filter_rule"
description: "What a permission on Filter rule (filter_rule) allows: its actions, field groups and scopes."
resource: "testudo:permission/firewall.filter_rule"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# firewall.filter_rule

The permission resource of [Filter rule](../model/filter_rule.md) in the area `firewall`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
firewall.filter_rule:view
firewall.filter_rule:update[]@site:<uuid>
firewall.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `firewall:read` and `firewall:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
