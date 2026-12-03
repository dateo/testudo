---
type: Technology
title: "dhcpcd and dhclient"
description: "The DHCP clients of interfaces set to DHCP: dhclient for IPv4 (dhcpcd where dhclient is missing), dhcpcd for DHCPv6 and prefix delegation."
tech: deb:dhcpcd-base, deb:isc-dhcp-client
status: draft
tags: [dhcp, interfaces]
sources:
  - id: ifstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ifstage/stage.go"
    title: "The interface stage"
  - id: units
    resource: "https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo-dhcpcd@.service"
    title: "The client units"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# dhcpcd and dhclient

dhcpcd and ISC's dhclient are DHCP clients: they ask a DHCP server for an address, a gateway and DNS servers. dhcpcd also asks for IPv6 prefixes (prefix delegation).

## Why Testudo uses it

A WAN interface usually gets its address from the provider. Testudo manages that interface but does not implement a DHCP client itself.

## How Testudo uses it

An interface in DHCP mode gets an IPv4 client run as a unit per device: dhclient as `testudo-dhcp@<device>`, else dhcpcd as `testudo-dhcpcd@<device>`. A DHCPv6 client runs as `testudo-dhcpcd6@<device>` and can ask for a prefix to hand /64s of it to LAN interfaces. They are supervised from `/run/testudo-if`.[^ifstage][^units] The client's script sets the routes and name servers of the lease, and the lease is kept while Testudo restarts.

## Debugging

- `systemctl status testudo-dhcp@<device>` and `journalctl -u testudo-dhcp@<device>` show the client's exchanges (or the `testudo-dhcpcd@` unit).
- `tcpdump -ni <iface> port 67 or port 68` shows whether offers arrive.

## Upstream

- [dhcpcd](https://github.com/NetworkConfiguration/dhcpcd)
- [ISC DHCP (end of life)](https://www.isc.org/dhcp/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `dhcpcd-base` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `isc-dhcp-client` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `ifstage`: [The interface stage](https://github.com/dateo/testudo/blob/main/internal/ifstage/stage.go)
- `units`: [The client units](https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo-dhcpcd@.service)

[^ifstage]: The interface stage
[^units]: The client units
