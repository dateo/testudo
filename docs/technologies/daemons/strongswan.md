---
type: Technology
title: "strongSwan"
description: "IPsec: charon and swanctl run the site-to-site and remote-access tunnels, configured over the VICI interface."
tech: deb:strongswan-charon, deb:strongswan-swanctl, go:github.com/strongswan/govici
status: draft
tags: [vpn, ipsec]
sources:
  - id: ipsecstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ipsecstage/stage.go"
    title: "The IPsec stage"
  - id: confcore
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go"
    title: "Run directories and sockets"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# strongSwan

strongSwan is an IKEv1/IKEv2 and IPsec implementation for Linux. `charon` is its IKE daemon; `swanctl` and the VICI protocol control it.

## Why Testudo uses it

Site-to-site VPNs to other firewalls and cloud gateways are IPsec. strongSwan is the most complete IKEv2 implementation on Linux and can be driven completely over a socket.

## How Testudo uses it

The IPsec stage writes charon's `strongswan.conf` and loads connections, secrets and pools over VICI with govici; charon's socket is in `/run/testudo-ipsec`, the runtime directory of `testudo-ipsec.service`.[^ipsecstage][^confcore]

## Debugging

- `swanctl --list-conns`, `--list-sas` and `--log` (against the socket) show configuration, security associations and IKE live.
- `journalctl -u testudo-ipsec` and `/var/lib/testudo/ipsec/charon.log` show the negotiation.
- Only one charon can run: the distribution's `strongswan-starter` must be disabled (`systemctl disable --now strongswan-starter`).
- `ip xfrm state` and `ip xfrm policy` show what the kernel installed.
- A tunnel up without traffic: the traffic selectors on both ends, then the firewall's forward chain.

## Upstream

- [strongSwan](https://strongswan.org/)
- [strongSwan documentation](https://docs.strongswan.org/)
- [govici](https://github.com/strongswan/govici)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `strongswan-charon` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `strongswan-swanctl` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `github.com/strongswan/govici` | v0.8.2 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `ipsecstage`: [The IPsec stage](https://github.com/dateo/testudo/blob/main/internal/ipsecstage/stage.go)
- `confcore`: [Run directories and sockets](https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go)

[^ipsecstage]: The IPsec stage
[^confcore]: Run directories and sockets
