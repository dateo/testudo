---
type: Technology
title: "dhcpcd and dhclient"
description: "The DHCP clients of interfaces set to DHCP: dhcpcd for IPv4 and IPv6 prefix delegation, dhclient where dhcpcd is not installed."
tech: deb:dhcpcd-base, deb:isc-dhcp-client
status: draft
tags: [dhcp, interfaces]
sources:
  - id: ifstage
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/ifstage/stage.go"
    title: "The interface stage"
  - id: units
    resource: "https://github.com/noahzmr/testudo/blob/main/packaging/systemd/testudo-dhcpcd@.service"
    title: "The client units"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# dhcpcd and dhclient

dhcpcd and ISC's dhclient are DHCP clients: they ask a DHCP server for an address, a gateway and DNS servers. dhcpcd also asks for IPv6 prefixes (prefix delegation).

## Why Testudo uses it

A WAN interface usually gets its address from the provider. Testudo manages that interface but does not implement a DHCP client itself.

## How Testudo uses it

An interface in DHCP mode gets a client run as a unit per interface (`testudo-dhcpcd@`, `testudo-dhcpcd6@` or `testudo-dhcp@`), supervised from `/run/testudo-if`.[^ifstage][^units] The addresses it sets show up like any other.

## Debugging

- `systemctl status testudo-dhcpcd@<iface>` and its journal show the client's exchanges.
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

[^ifstage]: The interface stage
[^units]: The client units
