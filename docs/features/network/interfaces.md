---
type: Feature
title: "Interfaces"
description: "Interfaces: physical, VLAN, bond, bridge, PPPoE, DHCPv6 client and Wi-Fi interfaces as model objects, with their zones."
status: draft
tags: [console, network]
resource: "testudo:console/live/ifaces"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Interfaces

Interfaces: physical, VLAN, bond, bridge, PPPoE, DHCPv6 client and Wi-Fi interfaces as model objects, with their zones.[^page]

# Why

Addresses and links are configured from the model, so they survive a reboot and replicate to the HA partner.

# How to use it

1. Create or adopt an interface; give it a zone and addresses or DHCP.
2. The Wireless tab shows Wi-Fi interfaces.
3. To send a Wi-Fi network: a Wi-Fi radio (device, band, channel, country), a Wi-Fi network on it (name, security, a credential of type psk with the passphrase), and an interface that puts the radio's device in a zone of its own ([ADR 0037](../../decisions/0037-wifi-access-point.md)). The Wi-Fi network wizard makes all of them; an appliance with a card has the zone wifi from its first start, and first setup asks for the network ([Wi-Fi guide](../../user/wifi.md)).
4. To let clients roam between two nodes: the same network on each node, and a Wi-Fi roaming group of the site over them, which turns on fast roaming (802.11r) and neighbor reports (802.11k/v) ([ADR 0039](../../decisions/0039-wifi-roaming.md)).

# Where

| | |
| --- | --- |
| Navigation | Network › Interfaces (`#/live/ifaces-overview`) |
| Tabs | Overview, Interfaces, Bonds, Bridges, VLANs, PPPoE, DHCPv6, Wi-Fi radios, Wi-Fi networks, Wi-Fi roaming, Wireless |
| Kinds of the model | [interface](../../model/interface.md), [bond](../../model/bond.md), [bridge](../../model/bridge.md), [vlan](../../model/vlan.md), [pppoe](../../model/pppoe.md), [dhcpv6_client](../../model/dhcpv6_client.md), [wifi_radio](../../model/wifi_radio.md), [wifi_network](../../model/wifi_network.md), [wifi_roaming_group](../../model/wifi_roaming_group.md) |
| Permissions | [`interfaces.bond`](../../permissions/interfaces.bond.md), [`interfaces.bridge`](../../permissions/interfaces.bridge.md), [`interfaces.dhcpv6_client`](../../permissions/interfaces.dhcpv6_client.md), [`interfaces.interface`](../../permissions/interfaces.interface.md), [`interfaces.pppoe`](../../permissions/interfaces.pppoe.md), [`interfaces.vlan`](../../permissions/interfaces.vlan.md), [`interfaces.wifi_network`](../../permissions/interfaces.wifi_network.md), [`interfaces.wifi_radio`](../../permissions/interfaces.wifi_radio.md), [`interfaces.wifi_roaming_group`](../../permissions/interfaces.wifi_roaming_group.md) |
| Wizards | [New network segment](../wizards/new-network-segment.md) |

# Limits and details

Testudo changes only what an interface object sets, and undoes only what it set itself.

A bridge marked **Filter between ports** hands the IP traffic between its ports to the firewall, so rules also hold between hosts on that segment ([Firewall rules](../policy/firewall-rules.md#hosts-on-one-segment), [ADR 0041](../../decisions/0041-access-from-zones-and-many-targets.md)).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
