---
type: How-to
title: "Interfaces and DHCP"
description: "The node's interfaces and VLANs as model objects with their zones, and DHCP scopes with their pools, gateway, DNS servers and reservations, in the console."
status: draft
tags: [user-guide, interfaces, vlan, dhcp]
sources:
  - id: ifstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ifstage/"
    title: "The interface stage"
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "Rendering the services"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "Interfaces and DHCP scopes in the model"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Interfaces and DHCP

Interfaces are objects of the configuration model: each names a kernel
device, its zone and its addresses. Testudo changes only what an
interface object sets, and undoes only what it did itself.[^ifstage]
DHCP scopes hand out addresses on those interfaces. In the console it is
**Network › Interfaces** and **Network › DHCP**.

## The page

**Network › Interfaces** has the tabs **Overview**, **Interfaces**,
**Bonds**, **Bridges**, **VLANs**, **PPPoE**, **DHCPv6** and
**Wireless**. **Interfaces** lists each interface with its device
(`enp3s0`, a VLAN such as `enp3s0.20`, a bond or a bridge), zone and
addresses, and what the kernel reports: **Link**, **Addresses now**,
**Received**, **Sent** and **Errors**.

![Interfaces: the uplink, the DMZ and one VLAN per zone, each with its zone and address](images/interfaces.png)

*On this node, not in the model* lists devices the model does not
configure yet, each with **Adopt**. On the demo node every interface
shows *no such device here*, because its devices do not exist there.

**Network › DHCP** has **Overview**, **DHCP service** (whether the
daemons run, and what serves each interface), **Scopes**, **Router
advertisements**, **Relays** and **Leases**. **Scopes** lists each scope
with its interface, subnet, pools and whether it is **Applied** on this
node.[^svcrender]

![DHCP scopes: office, phones, things and visitors, each with its subnet and pool](images/dhcp.png)

Scopes belong to a site or a node, not to the whole cluster: each site
serves its own networks. On the demo node they show *not on this node*.

## Add a network segment

1. On **Interfaces**, click **New network segment…**.
2. Follow the wizard: a VLAN or an interface, its zone, its addresses,
   DHCP and the way out. It makes them in one go.

## Configure an interface

1. On **Interfaces**, click **Adopt** next to a device the model does not
   configure yet, or **Create interface**.
2. Fill in the **Device**, the **Zone** and the **Addresses** (CIDR), or
   tick **DHCP client** to get an IPv4 address from the network.[^model]
3. Click **Apply**. The change applies with the 60 s confirmation: an
   interface that cuts you off rolls back by itself.

### Filter between the hosts of a bridge

Hosts on one bridge reach each other without passing the firewall. To
make the firewall's rules hold between them too, open the bridge on
**Bridges** and tick **Filter between ports**.

- Traffic between its hosts then goes from the bridge's zone to the same
  zone. The zone's **Allow traffic inside the zone** and the rules decide
  what passes.
- IPv6 neighbour discovery always passes.
- Hosts behind another switch on one port still reach each other there.

More: [Firewall rules](../features/policy/firewall-rules.md#hosts-on-one-segment).

## Hand out addresses with DHCP

1. On **Scopes**, click **Create DHCP scope**.
2. Pick the **Interface** and give the **Subnet** and the **Pools**
   (such as `192.168.1.100-192.168.1.199`; empty: reservations only).
3. **Default gateway**, **DNS servers** and **NTP servers** default to
   this node where it serves them; set **Domain** for the search domain.
4. Click **Apply**.

## Give a device a fixed address

1. Open the scope and add a **Reservation**.
2. Pick a **Host**: its hardware address, address and name are then the
   host's and follow it. Or give the **Hardware address**, **Address**
   and **Host name** by hand.
3. Click **Apply**. **Leases** shows who has which address now.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| **Link** says *down* | No cable or carrier, or **Link down** is set | Check the port and the object |
| **Errors** count up | Receive or send errors on the link | Check the cable and the switch port |
| A device sits under *On this node, not in the model* | The model does not configure it | **Adopt** it |
| A DHCP change rolls back with a refused check | Usually an AppArmor profile not reloaded | [Service check refused](../operations/runbooks/service-check-refused.md), [FAQ](../faq/a-change-to-dhcp-or-dns-is-refused-with-a-check-error-why.md) |
| A scope shows *not on this node* | It belongs to another site or node | Open it on that site's node |
| Clients get no address | The pool is full, or no scope on that interface | Check **Leases** and the scope's **Pools** |

More: [Troubleshooting](troubleshooting.md).

## Related

- [Configure interfaces](../how-to/configure-interfaces.md)
- [Serve DHCP, DNS and NTP](../how-to/serve-dhcp-dns-ntp.md)
- [Interfaces](../features/network/interfaces.md) and [DHCP](../features/network/dhcp.md), the features
- [DHCP and SLAAC](../explanations/dhcp-and-slaac.md), background
- [DNS and NTP](dns-and-ntp.md), [Routing](routing.md)

# Citations

- `ifstage`: [The interface stage](https://github.com/dateo/testudo/blob/main/internal/ifstage/)
- `svcrender`: [Rendering the services](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)
- `model`: [Interfaces and DHCP scopes in the model](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)

[^ifstage]: The interface stage
[^svcrender]: Rendering the services
[^model]: Interfaces and DHCP scopes in the model
