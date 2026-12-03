---
type: Explanation
title: "DHCP, router advertisements and SLAAC"
description: "How devices get addresses: the DHCP exchange, relays, reservations and leases, and IPv6's router advertisements, SLAAC, DHCPv6 and prefix delegation."
status: draft
tags: [dhcp, ipv6, learning]
sources:
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "The services renderer"
  - id: rfc2131
    resource: "https://www.rfc-editor.org/rfc/rfc2131"
    title: "RFC 2131: DHCP"
  - id: rfc4862
    resource: "https://www.rfc-editor.org/rfc/rfc4862"
    title: "RFC 4862: IPv6 stateless address autoconfiguration"
  - id: rfc8415
    resource: "https://www.rfc-editor.org/rfc/rfc8415"
    title: "RFC 8415: DHCPv6"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# DHCP, router advertisements and SLAAC

## DHCP for IPv4

A new device broadcasts a **Discover**; a server **Offers** an address;
the device **Requests** it; the server **Acknowledges** (DORA).[^rfc2131]
The answer carries the address and its lifetime (the **lease**), the
gateway, DNS and NTP servers and the domain. The device renews before the
lease ends.

- A **reservation** always gives one device (by MAC address or client
  ID) the same address.
- Broadcasts do not cross routers. A **relay** on the device's network
  forwards requests to a server elsewhere.
- What a device sends tells something about it: its host name (option
  12), the list of options it asks for (option 55, a fingerprint of the
  operating system) and its vendor class.

## IPv6: router advertisements

Routers announce themselves and their prefixes in **router
advertisements**. With **SLAAC** a device forms its own address from the
prefix; no server records it.[^rfc4862] When addresses must be handed out
and recorded, the advertisement says "managed" and devices ask a
**DHCPv6** server.[^rfc8415] A provider can delegate a whole prefix (for
example a /56) to a router, which gives /64s of it to its LANs (**prefix
delegation**).

## In Testudo

Kea serves DHCPv4 and DHCPv6 scopes per interface; radvd sends the
advertisements (`slaac` or `managed`); a dnsmasq relay forwards to other
servers.[^svcrender] Leases are **evidence**: a new lease creates or
updates a device with its MAC, vendor, name and fingerprint. A
reservation can name a **host** and follows it. On an HA pair both nodes
run DHCP hot-standby. See [Serve DHCP, DNS and NTP](../how-to/serve-dhcp-dns-ntp.md)
and [From discovery to policy](../tutorials/from-discovery-to-policy.md).

# Citations

- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)
- `rfc2131`: [RFC 2131: DHCP](https://www.rfc-editor.org/rfc/rfc2131)
- `rfc4862`: [RFC 4862: IPv6 stateless address autoconfiguration](https://www.rfc-editor.org/rfc/rfc4862)
- `rfc8415`: [RFC 8415: DHCPv6](https://www.rfc-editor.org/rfc/rfc8415)

[^rfc2131]: RFC 2131: DHCP
[^rfc4862]: RFC 4862: IPv6 stateless address autoconfiguration
[^rfc8415]: RFC 8415: DHCPv6
[^svcrender]: The services renderer
