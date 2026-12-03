---
type: Permission
title: "interfaces.dhcpv6_client"
description: "What a permission on DHCPv6 client (dhcpv6_client) allows: its actions, field groups and scopes."
tags: [permissions, authorization, interfaces]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/interfaces.dhcpv6_client"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# interfaces.dhcpv6_client

The permission resource of [DHCPv6 client](../model/dhcpv6_client.md) in the area `interfaces`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | node |

# Examples

```
interfaces.dhcpv6_client:view
interfaces.dhcpv6_client:update[]@site:<uuid>
interfaces.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `interfaces:read` and `interfaces:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
