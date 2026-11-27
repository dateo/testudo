---
type: Permission
title: "vpn.wg_peer"
description: "What a permission on WireGuard peer (wg_peer) allows: its actions, field groups and scopes."
resource: "testudo:permission/vpn.wg_peer"
sources:
  - id: catalogue
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# vpn.wg_peer

The permission resource of [WireGuard peer](../model/wg_peer.md) in the area `vpn`; risk high.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `export` |
| Field groups | `` |
| Scopes | global, site, node |

# Examples

```
vpn.wg_peer:view
vpn.wg_peer:update[]@site:<uuid>
vpn.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `vpn:read` and `vpn:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).
