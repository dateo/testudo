---
type: Explanation
title: "VPNs: WireGuard and IPsec"
description: "What a VPN tunnel does, how WireGuard's keys and allowed IPs route traffic, how IKEv2 and IPsec security associations work, and when Testudo uses which."
status: draft
tags: [vpn, wireguard, ipsec, learning]
sources:
  - id: wg
    resource: "https://www.wireguard.com/protocol/"
    title: "WireGuard protocol"
  - id: rfc7296
    resource: "https://www.rfc-editor.org/rfc/rfc7296"
    title: "RFC 7296: IKEv2"
  - id: wgstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/wgstage/"
    title: "The WireGuard stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# VPNs: WireGuard and IPsec

## The idea

A VPN carries packets between two places inside encrypted packets over a
network neither trusts. To the networks on both ends the tunnel looks
like one more interface.

## WireGuard

Each peer has a key pair; a peer is known by its public key. A
**handshake** every two minutes, while there is traffic, makes fresh
session keys.[^wg] What may go through is **cryptokey routing**: each peer
has **allowed IPs**. A packet to one of them is sent to that peer, and a
packet from that peer is accepted only from those addresses. WireGuard
says nothing when nothing is sent, which is why the time of the **last
handshake** is the honest sign of a live tunnel; a keepalive keeps a peer
behind NAT reachable.

## IPsec with IKEv2

**IKEv2** authenticates the two gateways (a pre-shared key or
certificates) and negotiates **security associations** (SAs): the keys
and algorithms for each direction.[^rfc7296] **Traffic selectors** say
which networks on each side belong to the tunnel; they must match on both
ends, or the tunnel comes up and carries nothing. IPsec is the common
language of firewalls and cloud VPN gateways.

## In Testudo

- **WireGuard** for people (remote access, a peer per device that names
  its user) and for the fabric between sites. Tunnel keys are made on the
  node and stay in its secret store; peer configurations are made in the
  browser and shown once.[^wgstage]
- **IPsec** (strongSwan) for tunnels to other vendors' firewalls and
  cloud gateways.
- Either way, the tunnel's interface sits in a **zone**, and rules decide
  what may cross. See [VPN](../features/network/vpn.md),
  [Set up a remote access VPN](../how-to/remote-access-vpn.md) and
  [Connect a site with IPsec](../how-to/connect-a-site-with-ipsec.md).

# Citations

- `wg`: [WireGuard protocol](https://www.wireguard.com/protocol/)
- `rfc7296`: [RFC 7296: IKEv2](https://www.rfc-editor.org/rfc/rfc7296)
- `wgstage`: [The WireGuard stage](https://github.com/dateo/testudo/blob/main/internal/wgstage/)

[^wg]: WireGuard protocol
[^rfc7296]: RFC 7296: IKEv2
[^wgstage]: The WireGuard stage
