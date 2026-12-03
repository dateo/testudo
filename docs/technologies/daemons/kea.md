---
type: Technology
title: "Kea DHCP"
description: "The DHCPv4 and DHCPv6 servers: scopes, reservations and HA rendered from the model, leases read back over the control socket."
tech: deb:kea-dhcp4-server, deb:kea-dhcp6-server
status: draft
tags: [dhcp, ipam]
sources:
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "The services renderer"
  - id: svcstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go"
    title: "The services stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Kea DHCP

Kea is ISC's DHCP server, the successor of ISC DHCP: JSON configuration, a control socket, a lease database and a high-availability hook.

## Why Testudo uses it

Leases are evidence: they tie an address to a MAC address and a host name at a time. Kea answers lease queries over its control socket and does HA between two servers itself, so Testudo does not have to parse lease files or build failover.

## How Testudo uses it

The services renderer writes `kea-dhcp4.conf` and `kea-dhcp6.conf` into `/run/testudo-svc`; the stage checks each with `kea-dhcp4 -t` before it reloads.[^svcrender][^svcstage] Leases come back over the control socket (`kea/kea4.sock`, `kea/kea6.sock` in that directory) and become bindings. Kea 2.6.3 and later (Debian 13) open control sockets and lease files only in the directories their environment names, and refuse to start otherwise: Testudo starts Kea, and runs its check, with `KEA_CONTROL_SOCKET_DIR=/run/testudo-svc/kea` (mode 0750, as Kea asks) and `KEA_DHCP_DATA_DIR` set to where it keeps the leases (`/var/lib/testudo/services`). An HA pair runs Kea's HA hook on both members over the sync link. Reservations follow their host object: see [discovery and inventory](../../architecture/discovery-and-inventory.md).

## Debugging

- `kea-dhcp4 -t /run/testudo-svc/kea-dhcp4.conf` repeats the stage's check.
- `echo '{"command":"lease4-get-all"}' | socat - UNIX:/run/testudo-svc/kea/kea4.sock` shows the leases Testudo reads.
- Kea runs as `testudo-kea-dhcp4.service` and `testudo-kea-dhcp6.service`; its log is `/var/lib/testudo/services/kea-dhcp4.log` and the leases are in `/var/lib/testudo/services`.
- A refused check naming a file under `/run/testudo-svc` usually means an AppArmor profile was not reloaded: `dmesg | grep DENIED`.
- No offer reaching a client on another network: the relay (see [dnsmasq](dnsmasq.md)) and the firewall's UDP 67/68.

## Upstream

- [Kea](https://www.isc.org/kea/)
- [Kea documentation](https://kea.readthedocs.io/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `kea-dhcp4-server` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `kea-dhcp6-server` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)
- `svcstage`: [The services stage](https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go)

[^svcrender]: The services renderer
[^svcstage]: The services stage
