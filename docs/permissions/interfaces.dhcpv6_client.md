---
type: Permission
title: "interfaces.dhcpv6_client"
description: "What a permission on DHCPv6 client (dhcpv6_client) allows: its actions, field groups and scopes."
resource: "testudo:permission/interfaces.dhcpv6_client"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
