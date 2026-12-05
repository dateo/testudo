---
type: Technology
title: "WireGuard"
description: "The VPN of remote access and of the cluster mesh: tunnels and peers are model objects configured over generic netlink."
tech: deb:wireguard-tools, go:golang.zx2c4.com/wireguard/wgctrl
status: draft
tags: [vpn, wireguard]
sources:
  - id: wgstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/wgstage/"
    title: "The WireGuard stage"
  - id: wgnetops
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/wireguard.go"
    title: "WireGuard through the privileged helper"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# WireGuard

WireGuard is a VPN built into the Linux kernel: a few thousand lines, modern cryptography (Curve25519, ChaCha20-Poly1305), a peer per public key.

## Why Testudo uses it

Testudo's privileged access is built on WireGuard: a grant opens firewall rules for a user's peers (or, for a policy used from zones, their devices in those zones). Its state (the last handshake of each peer) is the most honest health signal of a tunnel, which an interface's up state is not.

## How Testudo uses it

Tunnels (`wg_tunnel`) and peers (`wg_peer`) are model objects; the WireGuard stage configures them with wgctrl over generic netlink, never by running `wg` or `wg-quick`.[^wgstage][^wgnetops] Private keys stay in the node's secret store. `wireguard-tools` is recommended for the operator's `wg show`. See [WireGuard](../../architecture/wireguard.md).

## Debugging

- `wg show` lists peers, endpoints, the last handshake and bytes; a handshake older than 180 s is a WARN, never is CRITICAL.
- No handshake: check UDP reachability of the listen port with `tcpdump -ni any udp port <port>`, then the allowed IPs on both ends.
- Handshakes but no traffic: the firewall rules or access grants for that peer.

## Upstream

- [WireGuard](https://www.wireguard.com/)
- [wgctrl-go](https://github.com/WireGuard/wgctrl-go)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `wireguard-tools` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `golang.zx2c4.com/wireguard/wgctrl` | v0.0.0-20241231184526-a9ab2273dd10 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `wgstage`: [The WireGuard stage](https://github.com/dateo/testudo/blob/main/internal/wgstage/)
- `wgnetops`: [WireGuard through the privileged helper](https://github.com/dateo/testudo/blob/main/internal/netops/wireguard.go)

[^wgstage]: The WireGuard stage
[^wgnetops]: WireGuard through the privileged helper
