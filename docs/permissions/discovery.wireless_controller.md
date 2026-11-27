---
type: Permission
title: "discovery.wireless_controller"
description: "What a permission on Wireless controller (wireless_controller) allows: its actions, field groups and scopes."
resource: "testudo:permission/discovery.wireless_controller"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# discovery.wireless_controller

The permission resource of [Wireless controller](../model/wireless_controller.md) in the area `discovery`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
discovery.wireless_controller:view
discovery.wireless_controller:update[]@site:<uuid>
discovery.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `discovery:read` and `discovery:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
