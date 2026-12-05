---
type: Feature
title: "VPN"
description: "VPN: WireGuard tunnels and peers, IPsec tunnels, and the fabric between the sites."
status: draft
tags: [console, network]
resource: "testudo:console/live/wireguard"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
  - id: sync
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/wg_sync_linux.go"
    title: "The WireGuard sync"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# VPN

VPN: WireGuard tunnels and peers, IPsec tunnels, and the fabric between the sites.[^page]

# Why

People on the road and other sites reach the network through tunnels whose health is visible.

# How to use it

1. Create a tunnel; add peers (their keys are made in the browser, the configuration and QR code shown once).
2. Or use the wizards Remote access VPN and Site-to-site VPN.

# Where

| | |
| --- | --- |
| Navigation | Network › VPN (`#/live/vpn-overview`) |
| Tabs | Overview, Tunnels, Peers, IPsec, Fabric |
| Kinds of the model | [wg_tunnel](../../model/wg_tunnel.md), [wg_peer](../../model/wg_peer.md), [ipsec_tunnel](../../model/ipsec_tunnel.md), [fabric](../../model/fabric.md) |
| Permissions | [`cluster.fabric`](../../permissions/cluster.fabric.md), [`vpn.ipsec_tunnel`](../../permissions/vpn.ipsec_tunnel.md), [`vpn.wg_peer`](../../permissions/vpn.wg_peer.md), [`vpn.wg_tunnel`](../../permissions/vpn.wg_tunnel.md) |
| Wizards | [Site-to-site VPN](../wizards/site-to-site-vpn.md), [Remote access VPN](../wizards/remote-access-vpn.md) |

# Limits and details

A peer's health is its last handshake; no handshake is shown as critical.

A peer's endpoint may be a DNS name (another site on a home line with
[dynamic DNS](dynamic-dns.md)). Testudo asks it again by its TTL (1 minute
to 1 hour) and, when its address changed and the peer has had no
handshake for more than 135 s, sets the endpoint to the new address; a
live session that roamed is left alone.[^sync]

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `sync`: [The WireGuard sync](https://github.com/dateo/testudo/blob/main/internal/netops/wg_sync_linux.go)

[^page]: The page
[^sync]: The WireGuard sync
