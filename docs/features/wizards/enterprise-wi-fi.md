---
type: Feature
title: "Wizard: Enterprise Wi-Fi"
description: "A network where each user signs in with their account or certificate: network access decides who gets in, and the role's VLAN puts them on a bridge of its zone."
status: draft
tags: [console, wizard, wifi, nac]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md"
    title: "ADR: Wi-Fi access point on the appliance"
timestamp: "2026-12-05T20:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T20:00:00Z }
---

# Wizard: Enterprise Wi-Fi

A network where each user signs in with their account or certificate: network access decides who gets in, and the role's VLAN puts them on a bridge of its zone.[^wizards]

# How it works

1. Start it from Wi-Fi radios or Wi-Fi networks on [Interfaces](../network/interfaces.md), from RADIUS clients under Network access, or from the search (Ctrl K). Network access must be set up first ([Set up network access](set-up-network-access.md)).
2. Radio: the node and the card's device. A card without a radio asks for the country and gets a radio on 2.4 GHz, channel 6.
3. Network: the name, WPA2/WPA3-Enterprise or WPA3-Enterprise only, and whether devices are kept apart.
4. Sign-in: the methods network access offers. Turning on account sign-in enables EAP-TTLS: the same sources as the console's and the VPN's sign-in. An account that needs a one-time code can't sign in this way and uses a certificate. Then Monitor (whoever signs in gets the default role, Testudo records what Enforce would do) or Enforce (the policies decide), and the default role.
5. VLANs: for each access role, the bridge its sessions arrive on (an existing bridge of this node in the role's zone, or a new one with the firewall's address and DHCP) and the VLAN ID the role hands out on this access point. Roles not on the network are refused there.
   ![The Enterprise Wi-Fi wizard, step VLANs: the role staff (zone lan) on a new bridge with VLAN 20 and the firewall's address 10.20.0.1/24](../../user/images/wifi-enterprise-wizard.png)
6. The review lists every object it creates or changes, with the impact, as one change set; create and apply, confirmed like any other.

The access point asks the node's own FreeRADIUS from 127.0.0.1 as a RADIUS client of its own, sends accounting there, and takes Disconnect from Testudo when a role, a policy or a quarantine changes ([ADR 0037](../../decisions/0037-wifi-access-point.md) W12).[^adr]

# What it makes

[credential](../../model/credential.md) for the shared secret, made in the browser; [radius_client](../../model/radius_client.md) `wifi-<name>` (vendor hostapd, 127.0.0.1, CoA on); per new bridge a [bridge](../../model/bridge.md) `br-v<VID>`, its [interface](../../model/interface.md) in the role's zone and a [dhcp_scope](../../model/dhcp_scope.md), added to the [dns_resolver](../../model/dns_resolver.md); the roles' VLAN choices for this access point ([nac_role](../../model/nac_role.md)); [wifi_radio](../../model/wifi_radio.md) for a card without one; the [wifi_network](../../model/wifi_network.md) with its VLANs; EAP-TTLS in [nac_settings](../../model/nac_settings.md) when asked; and a [nac_scope](../../model/nac_scope.md) for the access point in the mode chosen.

Apple devices join with a profile the network's page offers once it exists (**Download the profile**, [ADR 0037](../../decisions/0037-wifi-access-point.md) W13).

People can set their own devices up without the console: a captive portal that names the network under **Set up devices for** gives a person who signed in there with an account a certificate for the device (EAP-TLS), as an Apple profile or a file for Android. Each one is a device certificate under Network access; deleting it revokes it and disconnects the device ([ADR 0037](../../decisions/0037-wifi-access-point.md) W14, [Wi-Fi](../../user/wifi.md#enterprise-wi-fi)).

Every object of a run carries the wizard's name as a label and refers to the first one. The shared secret goes into the credential and the node's secret store, never into the model.

# Permissions

Creating each of them: [`objects.credential`](../../permissions/objects.credential.md), [`nac.radius_client`](../../permissions/nac.radius_client.md), [`interfaces.bridge`](../../permissions/interfaces.bridge.md), [`interfaces.interface`](../../permissions/interfaces.interface.md), [`services.dhcp_scope`](../../permissions/services.dhcp_scope.md), [`services.dns_resolver`](../../permissions/services.dns_resolver.md), [`nac.nac_role`](../../permissions/nac.nac_role.md), [`interfaces.wifi_radio`](../../permissions/interfaces.wifi_radio.md), [`interfaces.wifi_network`](../../permissions/interfaces.wifi_network.md), [`nac.nac_settings`](../../permissions/nac.nac_settings.md), [`nac.nac_scope`](../../permissions/nac.nac_scope.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `adr`: [ADR: Wi-Fi access point on the appliance](https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md)

[^wizards]: The wizards
[^adr]: ADR: Wi-Fi access point on the appliance
