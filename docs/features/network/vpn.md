---
type: Feature
title: "VPN"
description: "VPN: WireGuard tunnels and peers, IPsec tunnels, and the fabric between the sites."
status: draft
tags: [console, network]
resource: "testudo:console/live/wireguard"
sources:
  - id: nav
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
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
| Navigation | Network › VPN (`#/live/wireguard`) |
| Tabs | Overview |
| Kinds of the model | [wg_tunnel](../../model/wg_tunnel.md), [wg_peer](../../model/wg_peer.md), [ipsec_tunnel](../../model/ipsec_tunnel.md), [fabric](../../model/fabric.md) |
| Permissions | [`cluster.fabric`](../../permissions/cluster.fabric.md), [`vpn.ipsec_tunnel`](../../permissions/vpn.ipsec_tunnel.md), [`vpn.wg_peer`](../../permissions/vpn.wg_peer.md), [`vpn.wg_tunnel`](../../permissions/vpn.wg_tunnel.md) |
| Wizards | [Site-to-site VPN](../wizards/site-to-site-vpn.md), [Remote access VPN](../wizards/remote-access-vpn.md) |

# Limits and details

A peer's health is its last handshake; no handshake is shown as critical.

[^page]: The page
