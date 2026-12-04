---
type: How-to
title: "Interfaces and DHCP"
description: "The node's interfaces and VLANs as model objects with their zones, and DHCP scopes with their pools, routers and DNS servers, in the console."
status: draft
tags: [user-guide, interfaces, vlan, dhcp]
sources:
  - id: ifstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ifstage/"
    title: "The interface stage"
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "Rendering the services"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Interfaces and DHCP

## Interfaces

**Network › Interfaces** lists the interfaces the model configures:
device (`enp3s0`, a VLAN such as `enp3s0.20`, a bond or a bridge), zone,
addresses and the link state the kernel reports.[^ifstage] Testudo
changes only what an interface object sets, and undoes only what it did
itself.

![Interfaces: the uplink, the DMZ and one VLAN per zone, each with its zone and address](images/interfaces.png)

*On this node, not in the model* lists devices the model does not
configure yet; **Adopt** makes an interface object of one. **New network
segment…** makes a VLAN or an interface, its zone, a DHCP scope and the
rules in one go.
The tabs **Bonds**, **Bridges**, **VLANs**, **PPPoE**, **DHCPv6** and
**Wireless** hold the other kinds.

## DHCP

**Network › DHCP › Scopes** lists the DHCP scopes: interface, subnet,
pools, and whether the scope is applied on this node.[^svcrender]

![DHCP scopes: office, phones, things and visitors, each with its subnet and pool](images/dhcp.png)

A scope hands out addresses from its pools with the router, DNS servers
and domain it names. Reservations give a device a fixed address; one that
names a host follows the host. **Leases** shows who has which address
now.

Scopes belong to a site or a node, not to the whole cluster: each site
serves its own networks.

## Related

- [Configure interfaces](../how-to/configure-interfaces.md)
- [Serve DHCP, DNS and NTP](../how-to/serve-dhcp-dns-ntp.md)
- [A change to DHCP or DNS is refused with a check error: why?](../faq/a-change-to-dhcp-or-dns-is-refused-with-a-check-error-why.md)

# Citations

- `ifstage`: [The interface stage](https://github.com/dateo/testudo/blob/main/internal/ifstage/)
- `svcrender`: [Rendering the services](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)

[^ifstage]: The interface stage
[^svcrender]: Rendering the services
