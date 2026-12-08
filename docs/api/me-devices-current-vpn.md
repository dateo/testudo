---
type: API Endpoint
title: "/api/v1/me/devices/current/vpn"
description: "DELETE Remove the calling phone's own VPN peer; works with VPN for phones off too; GET The calling phone's tunnel configuration: its own WireGuard peer, without any private key; PUT Register the calling phone's WireGuard public key: creates the phone's own peer (the phone's user's, removed when the phone is unpaired) on the tunnel for phones with a free address, or changes the key of the one it has."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/me/devices/current/vpn"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/me/devices/current/vpn

## DELETE

Remove the calling phone's own VPN peer; works with VPN for phones off too

| Status | Meaning |
| --- | --- |
| 204 | No peer |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not a device token. |

## GET

The calling phone's tunnel configuration: its own WireGuard peer, without any private key

| Status | Meaning |
| --- | --- |
| 200 | Tunnel configuration |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not a device token. |
| 404 | The phone has no VPN peer. |
| 409 | The tunnel has no public endpoint. |

## PUT

Register the calling phone's WireGuard public key: creates the phone's own peer (the phone's user's, removed when the phone is unpaired) on the tunnel for phones with a free address, or changes the key of the one it has. The private key stays on the phone; a body with private_key is refused. What the peer reaches is up to access grants and the filter rules

| Status | Meaning |
| --- | --- |
| 200 | Updated or unchanged |
| 201 | Created |
| 400 | Not a WireGuard public key, or a private key was sent. |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not a device token. |
| 409 | VPN for phones is off, no tunnel for phones, no free address, or the key belongs to another peer. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
