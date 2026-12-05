---
type: Feature
title: "Wizard: Wi-Fi network"
description: "A Wi-Fi network on the node's card: its name and passphrase, the radio, and a zone that reaches the internet and nothing else unless you pick it."
status: draft
tags: [console, wizard, wifi]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md"
    title: "ADR: Wi-Fi access point on the appliance"
timestamp: "2026-12-05T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T18:00:00Z }
---

# Wizard: Wi-Fi network

A Wi-Fi network on the node's card: its name and passphrase, the radio, and a zone that reaches the internet and nothing else unless you pick it.[^wizards]

# How it works

1. Start it from Wi-Fi radios or Wi-Fi networks on [Interfaces](../network/interfaces.md), or from the search (Ctrl K).
2. Radio: the node, the card's device, the band and the channel; a device with a radio keeps it. A radio whose own device sends a network already is refused: a further network needs a bridge, which [Guest Wi-Fi](guest-wi-fi.md) makes.
3. Network: the name, WPA2 and WPA3, WPA3 or WPA2, a passphrase of 12 to 63 characters, the country, and whether devices are apart (the default).
4. Who may: the firewall's address on Wi-Fi when the card has no interface yet, the internet, and other zones; none is picked by default (need-to-know, [ADR 0037](../../decisions/0037-wifi-access-point.md) W7).[^adr]
5. The review lists every object it creates or changes, with the impact, as one change set; create and apply, confirmed like any other.

# What it makes

[wifi_radio](../../model/wifi_radio.md), [credential](../../model/credential.md), [wifi_network](../../model/wifi_network.md), and for a card without an interface: [zone](../../model/zone.md), [interface](../../model/interface.md), [dhcp_scope](../../model/dhcp_scope.md), the [dns_resolver](../../model/dns_resolver.md) it answers on; [filter_rule](../../model/filter_rule.md) and [nat_rule](../../model/nat_rule.md) for the way out when there is none.

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references. The passphrase goes into the credential and the node's secret store, never into the model.

# Permissions

Creating each of them: [`interfaces.wifi_radio`](../../permissions/interfaces.wifi_radio.md), [`interfaces.wifi_network`](../../permissions/interfaces.wifi_network.md), [`objects.credential`](../../permissions/objects.credential.md), [`firewall.zone`](../../permissions/firewall.zone.md), [`interfaces.interface`](../../permissions/interfaces.interface.md), [`services.dhcp_scope`](../../permissions/services.dhcp_scope.md), [`services.dns_resolver`](../../permissions/services.dns_resolver.md), [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`firewall.nat_rule`](../../permissions/firewall.nat_rule.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `adr`: [ADR: Wi-Fi access point on the appliance](https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md)

[^wizards]: The wizards
[^adr]: ADR: Wi-Fi access point on the appliance
