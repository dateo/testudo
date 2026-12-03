---
type: How-to
title: "Configure interfaces"
description: "Addresses, DHCP clients, MTU and link state of the node's devices, and bonds, bridges, VLANs, PPPoE and DHCPv6, as model objects."
status: draft
tags: [interfaces]
sources:
  - id: ifstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ifstage/stage.go"
    title: "The interface stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Configure interfaces

An interface of the model configures the device it names, on its node, as
the first stage of every apply.[^ifstage] Where: Network › [Interfaces](../features/network/interfaces.md).

## What is configured

- addresses; a DHCP client for IPv4 (dhclient, else dhcpcd, as the unit
  `testudo-dhcp@<device>` or `testudo-dhcpcd@<device>`); the MTU; whether
  the link is down.
- Only what is set is configured, and only what Testudo did is undone. An
  interface that only names a zone changes nothing; addresses from a DHCP
  lease, the HA pair, WireGuard and router advertisements stay.
- Switching an interface off (enabled unchecked) undoes what Testudo did
  to the device. What it did is recorded in
  `/var/lib/testudo/interfaces/managed.json`.
- A device the node does not have is skipped.

Like every change, an interface change rolls back after 60 seconds unless
confirmed, which covers an address change that cuts the console off.

## Bonds, bridges, VLANs, PPPoE, DHCPv6

These create devices on a node; an interface of the model then gives them
addresses and a zone. Testudo changes or removes only devices it made: a
device of the same name made by the distribution is refused. PPPoE
sessions run as `testudo-pppoe@<device>`, DHCPv6 clients as
`testudo-dhcpcd6@<device>`. A DHCPv6 client can ask the provider for a
prefix and give /64s of it to LAN interfaces; a router advertisement there
announces it.

The [New network segment](../features/wizards/new-network-segment.md) wizard makes a
VLAN (or uses a device), its zone, the interface with its address, a DHCP
scope for .100 to .199 and a rule for each zone the segment may reach.

## Debugging

`systemctl status testudo-dhcp@eth0` and `journalctl -u testudo-dhcp@eth0`
show the DHCP client; the lease is kept while Testudo restarts. If the
distribution's network configuration (ifupdown, netplan, NetworkManager)
also manages a device, let only one of them set its addresses.

# Citations

- `ifstage`: [The interface stage](https://github.com/dateo/testudo/blob/main/internal/ifstage/stage.go)

[^ifstage]: The interface stage
