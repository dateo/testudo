---
type: How-to
title: "Set up a remote access VPN"
description: "A WireGuard tunnel for people on the road, the zones they may reach, and a peer per device with its configuration shown once."
status: draft
tags: [vpn, wireguard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: wgstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/wgstage/"
    title: "The WireGuard stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Set up a remote access VPN

## 1. The tunnel, with the wizard

Start **Remote access VPN** from Network › [VPN](../features/network/vpn.md).[^wizards]

1. **Tunnel:** a name, the node, where devices connect (`host:port`, for
   example `vpn.example.com:51820`; written into every device's
   configuration) and the addresses for the devices (the tunnel's own
   address and its network, default `10.99.0.1/24`).
2. **Who may:** the zones devices may reach, and whether the internet goes
   through the tunnel too (full tunnel) or not (split tunnel).
3. **Review**, create and apply.

The tunnel's key pair is made on the node; the private key stays in its
secret store.[^wgstage] The wizard makes a zone for the tunnel (default
drop), the [tunnel](../model/wg_tunnel.md), a rule to each zone, and for a full tunnel
a rule and source NAT to the uplink.

## 2. A peer per device

Under Peers, add each device: the person it belongs to and its allowed
IPs. Its key pair is made in the browser; the client configuration and its
QR code are shown there **once**. A [peer](../model/wg_peer.md) can expire, can
send all traffic through the tunnel, and its user's access grants open
for it.

## 3. Check it

The VPN page shows each peer's last handshake. No handshake: [A WireGuard peer has no handshake](../operations/runbooks/wireguard-no-handshake.md).

For access that is granted for a time and approved by someone else, see
[Grant just-in-time access](grant-just-in-time-access.md).

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `wgstage`: [The WireGuard stage](https://github.com/dateo/testudo/blob/main/internal/wgstage/)

[^wizards]: The wizards
[^wgstage]: The WireGuard stage
