---
type: How-to
title: "Remote access VPN: tunnels and peers"
description: "WireGuard remote access in the console: the tunnel, a peer per device that belongs to a user, the configuration shown once, and how peers tie into firewall rules and privileged access."
status: draft
tags: [user-guide, vpn, wireguard, remote-access]
sources:
  - id: wgstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/wgstage/"
    title: "The WireGuard stage"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Remote access VPN: tunnels and peers

Staff on the road reach the company through a WireGuard tunnel. Each of
their devices is a **peer** that belongs to a user, so the firewall knows
whose laptop a connection comes from. In the console it is
**Network › VPN**.[^wgstage] Background: [WireGuard](../wireguard.md).

## Tunnels

**Tunnels** lists the WireGuard tunnels with their listen port, mode and
whether they run. A *road warrior* tunnel serves people; a site tunnel
connects another office. **Remote access VPN…** sets up a tunnel, its
zone and the rules in one go.

## Peers

**Peers** lists the devices: their tunnel, public key, last handshake and
traffic.

![VPN peers: the staff's laptops and phones on the tunnel remote-staff](images/vpn-peers.png)

**Create WireGuard peer** makes the key pair **in your browser** (a
browser that cannot falls back to the node, which keeps nothing) and
shows the client configuration and its QR code **once**. Testudo keeps
only the public key: private keys never reach its database, logs or
snapshots.

A peer names the **user** it belongs to. That ties it to:

- **firewall rules** that match the user's groups,
- **privileged access**: a grant opens rules for that user's peers only
  ([Privileged access](privileged-access.md)).

## Is the tunnel up?

A WireGuard interface can be *up* while the tunnel is dead. The health of
a peer is its **last handshake**: older than 3 minutes is a warning (for
a peer with keepalive), older than 5 an error, never is critical.

## Related

- [Set up a remote access VPN](../how-to/remote-access-vpn.md)
- [My WireGuard interface is up: why is the tunnel dead?](../faq/my-wireguard-interface-is-up-why-is-the-tunnel-dead.md)

# Citations

- `wgstage`: [The WireGuard stage](https://github.com/dateo/testudo/blob/main/internal/wgstage/)

[^wgstage]: The WireGuard stage
