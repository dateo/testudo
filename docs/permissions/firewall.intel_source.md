---
type: Permission
title: "firewall.intel_source"
description: "What a permission on Intelligence source (intel_source) allows: its actions, field groups and scopes."
resource: "testudo:permission/firewall.intel_source"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# firewall.intel_source

The permission resource of [Intelligence source](../model/intel_source.md) in the area `firewall`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `export` |
| Field groups | `` |
| Scopes | global |

# Examples

```
firewall.intel_source:view
firewall.intel_source:update[]@site:<uuid>
firewall.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `firewall:read` and `firewall:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
