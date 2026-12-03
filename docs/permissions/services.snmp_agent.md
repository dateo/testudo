---
type: Permission
title: "services.snmp_agent"
description: "What a permission on SNMP agent (snmp_agent) allows: its actions, field groups and scopes."
tags: [permissions, authorization, services]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/services.snmp_agent"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# services.snmp_agent

The permission resource of [SNMP agent](../model/snmp_agent.md) in the area `services`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
services.snmp_agent:view
services.snmp_agent:update[]@site:<uuid>
services.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `services:read` and `services:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
