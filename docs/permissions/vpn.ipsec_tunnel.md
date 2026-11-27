---
type: Permission
title: "vpn.ipsec_tunnel"
description: "What a permission on IPsec tunnel (ipsec_tunnel) allows: its actions, field groups and scopes."
resource: "testudo:permission/vpn.ipsec_tunnel"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# vpn.ipsec_tunnel

The permission resource of [IPsec tunnel](../model/ipsec_tunnel.md) in the area `vpn`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback` |
| Field groups | `` |
| Scopes | node |

# Examples

```
vpn.ipsec_tunnel:view
vpn.ipsec_tunnel:update[]@site:<uuid>
vpn.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `vpn:read` and `vpn:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
