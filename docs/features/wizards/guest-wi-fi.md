---
type: Feature
title: "Wizard: Guest Wi-Fi"
description: "A guest network on the node's card: its own zone that reaches the internet only, devices kept apart, and the captive portal with vouchers."
status: draft
tags: [console, wizard, wifi, guests]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md"
    title: "ADR: Wi-Fi access point on the appliance"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Wizard: Guest Wi-Fi

A guest network on the node's card: its own zone that reaches the internet only, devices kept apart, and the captive portal with vouchers.[^wizards]

# How it works

1. Start it from Wi-Fi radios or Wi-Fi networks on [Interfaces](../network/interfaces.md), from the captive portals or vouchers under [Guest access](../policy/guest-access.md), or from the search (Ctrl K).
2. Radio: the node and the card's device. The guest network is sent next to the card's other networks, up to eight per card. A card without a radio asks for the country and gets a radio on 2.4 GHz, channel 6.
3. Network: the name, and how guests join: with a passphrase posted for them (the default; the air is encrypted) or open, where the portal is the only door. Guests' devices are always apart.
4. Sign-in: the firewall's address for guests (default `192.168.60.1/24`) when the node has no guest zone yet; vouchers, the terms of use, an account (the sign-in of the console and the VPN, with its second factor), or a voucher or an account; how long a sign-in lasts; and how many vouchers to print now.
5. The review lists every object it creates or changes, with the impact, as one change set; create and apply, confirmed like any other.

The portal's page is on HTTPS (port 8009) with a certificate from the local authority, so phones warn until they trust it. Single sign-on needs the portal's host name, set on the portal afterwards ([ADR 0038](../../decisions/0038-portal-sign-in.md)).

The guest network is on a bridge of its own (`br-guest`), where its zone, address and DHCP are; hostapd joins the network's device to it ([ADR 0037](../../decisions/0037-wifi-access-point.md) W10). Guests reach the internet and nothing else: no other zone, no SSH, no console (W11).[^adr]

# What it makes

[zone](../../model/zone.md) `guest`, [bridge](../../model/bridge.md) `br-guest`, its [interface](../../model/interface.md), [dhcp_scope](../../model/dhcp_scope.md) and the [dns_resolver](../../model/dns_resolver.md) it answers on, when the node has no guest zone yet; [filter_rule](../../model/filter_rule.md) and [nat_rule](../../model/nat_rule.md) for the way out when there is none; [wifi_radio](../../model/wifi_radio.md) for a card without one; [credential](../../model/credential.md) for the passphrase; [wifi_network](../../model/wifi_network.md); [captive_portal](../../model/captive_portal.md) on the zone unless one holds it already; and a [voucher_batch](../../model/voucher_batch.md).

Every object of a run carries the wizard's name as a label and refers to the first one. The passphrase goes into the credential and the node's secret store, never into the model.

# Permissions

Creating each of them: [`firewall.zone`](../../permissions/firewall.zone.md), [`interfaces.bridge`](../../permissions/interfaces.bridge.md), [`interfaces.interface`](../../permissions/interfaces.interface.md), [`services.dhcp_scope`](../../permissions/services.dhcp_scope.md), [`services.dns_resolver`](../../permissions/services.dns_resolver.md), [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`firewall.nat_rule`](../../permissions/firewall.nat_rule.md), [`interfaces.wifi_radio`](../../permissions/interfaces.wifi_radio.md), [`objects.credential`](../../permissions/objects.credential.md), [`interfaces.wifi_network`](../../permissions/interfaces.wifi_network.md), [`access.captive_portal`](../../permissions/access.captive_portal.md), [`access.voucher_batch`](../../permissions/access.voucher_batch.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `adr`: [ADR: Wi-Fi access point on the appliance](https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md)

[^wizards]: The wizards
[^adr]: ADR: Wi-Fi access point on the appliance
