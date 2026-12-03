---
type: Permission
title: "vpn.wg_peer"
description: "What a permission on WireGuard peer (wg_peer) allows: its actions, field groups and scopes."
tags: [permissions, authorization, vpn]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/vpn.wg_peer"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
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

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
