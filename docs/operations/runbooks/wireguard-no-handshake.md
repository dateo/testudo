---
type: Runbook
title: "A WireGuard peer has no handshake"
description: "A remote access or site-to-site WireGuard peer shows WARN, ERROR or CRITICAL for its handshake: reachability, keys and allowed IPs, then the rules."
status: draft
tags: [runbook, wireguard, vpn]
sources:
  - id: wireguard
    resource: "https://github.com/dateo/testudo/blob/main/internal/wireguard/"
    title: "The handshake anomaly"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# A WireGuard peer has no handshake

## Symptom

| Condition | Severity |
| --- | --- |
| last handshake > 180 s (peer with keepalive) | WARN |
| last handshake > 300 s | ERROR |
| never established | CRITICAL |

The interface can be `UP` while the tunnel is dead: the handshake is the
signal.[^wireguard]

## Steps

1. **Never established:** does the peer reach the listen port?
   `tcpdump -ni any udp port <listen port>` on the node while the peer
   connects. Nothing arrives: the path or a firewall in front.
2. **Packets arrive, no handshake:** the public keys on both ends and the
   endpoint the peer was given; a peer config is shown only once, so make a
   new one if in doubt.
3. **Handshake, but no traffic:** the peer's allowed IPs, then the rules
   and access grants that open zones for the peer's user.
4. **Stale after working:** a peer behind NAT needs a keepalive (25 s is
   usual).

`wg show` on the node shows endpoints, handshakes and bytes. See
[WireGuard](../../technologies/daemons/wireguard.md).

# Citations

- `wireguard`: [The handshake anomaly](https://github.com/dateo/testudo/blob/main/internal/wireguard/)

[^wireguard]: The handshake anomaly
