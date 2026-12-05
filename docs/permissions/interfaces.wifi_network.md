---
type: Permission
title: "interfaces.wifi_network"
description: "What a permission on Wi-Fi network (wifi_network) allows: its actions, field groups and scopes."
tags: [permissions, authorization, interfaces]
status: stable
timestamp: "2026-12-04T14:44:46Z"
resource: "testudo:permission/interfaces.wifi_network"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-04T14:44:46Z }
---

# interfaces.wifi_network

The permission resource of [Wi-Fi network](../model/wifi_network.md) in the area `interfaces`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | node |

# Examples

```
interfaces.wifi_network:view
interfaces.wifi_network:update[]@site:<uuid>
interfaces.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `interfaces:read` and `interfaces:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
