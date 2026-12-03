---
type: How-to
title: "Serve DHCP, DNS and NTP"
description: "Turn the node into the DHCP server, resolver and time server of its networks, and run them as a pair."
status: draft
tags: [dhcp, dns, ntp]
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

# Serve DHCP, DNS and NTP

Where: Network › [DHCP](../features/network/dhcp.md), [DNS](../features/network/dns.md)
and [NTP](../features/network/ntp.md). Each object names the interfaces it serves; the
firewall opens its port on those interfaces only.[^svcrender]

## 1. Stop the distribution's units

```sh
systemctl disable --now kea-dhcp4-server kea-dhcp6-server unbound chrony radvd systemd-timesyncd
```

## 2. Give the interfaces their addresses

In the model ([Configure interfaces](configure-interfaces.md)). The defaults handed to
clients (gateway, DNS and NTP server) are derived from them, or from the
pair's virtual address.

## 3. The services

- **DHCP:** one scope per interface and family, with pools and
  reservations. Tick "Register client names in DNS" to make clients
  resolvable under the scope's domain (default: the resolver's local
  domain, `home.arpa`). Leases lists who has which address. Kea runs as
  `testudo-kea-dhcp4.service` and `testudo-kea-dhcp6.service`, started,
  reloaded and stopped by Testudo; the leases are in
  `/var/lib/testudo/services`.[^svcstage]
- **IPv6:** a router advertisement per interface. `slaac` for plain
  networks, `managed` with a DHCPv6 scope when addresses must be handed
  out and recorded.
- **DNS:** recursive by default, with DNSSEC; or forward to upstreams,
  over TLS as `9.9.9.9#dns.quad9.net`. Internal domains of a directory go
  into domain forwards. VPN clients that reach the resolver through
  another interface go into "Also answer".
- **NTP:** pools or servers to follow. The node sets its own clock unless
  "Leave the system clock alone" is on; with no source reachable it keeps
  serving its clock at stratum 10.
- **DHCP relay** passes requests on a LAN to a central DHCP server.

## On an HA pair

Put the scopes at the site: both nodes run DHCP hot-standby over the sync
link (ports 8000 and 8001), and the standby takes over within seconds.
Clients get the virtual address as gateway, DNS and NTP server.

## When it does not work

Daemon logs: `/var/lib/testudo/services/<daemon>.log`; configuration:
`/run/testudo-svc`. A refused check: [A service's configuration check is refused](../operations/runbooks/service-check-refused.md).
See [Kea](../technologies/daemons/kea.md), [Unbound](../technologies/daemons/unbound.md),
[chrony](../technologies/daemons/chrony.md).

# Citations

- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)
- `svcstage`: [The services stage](https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go)

[^svcrender]: The services renderer
[^svcstage]: The services stage
