---
type: Permission
title: "interfaces.wifi_roaming_group"
description: "What a permission on Wi-Fi roaming group (wifi_roaming_group) allows: its actions, field groups and scopes."
tags: [permissions, authorization, interfaces]
status: stable
timestamp: "2026-12-05T20:25:02Z"
resource: "testudo:permission/interfaces.wifi_roaming_group"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-05T20:25:02Z }
---

# interfaces.wifi_roaming_group

The permission resource of [Wi-Fi roaming group](../model/wifi_roaming_group.md) in the area `interfaces`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | site |

# Examples

```
interfaces.wifi_roaming_group:view
interfaces.wifi_roaming_group:update[]@site:<uuid>
interfaces.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `interfaces:read` and `interfaces:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
