---
type: Feature
title: "Wizard: First setup"
description: "A new appliance: how its uplink reaches the internet (behind a home router, DHCP, a fixed address or PPPoE) and where its LAN is."
status: draft
tags: [console, wizard, appliance]
sources:
  - id: wizards
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: setup
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/engine/setupcode.go"
    title: "The setup code"
  - id: uplink
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/uplink/uplink.go"
    title: "The uplink's clash check"
generated: { by: docs-agent/1, at: 2026-11-30T19:00:00Z }
---

# Wizard: First setup

A new appliance: how its uplink reaches the internet (behind a home router, DHCP, a fixed address or PPPoE) and where its LAN is.[^wizards]

# How it starts

An appliance makes no user with a password (`--first-admin=code`). Its
screen shows a **setup code**; the sign-in page asks for it with the name
and password of the first administrator, and this wizard then opens by
itself.[^setup] It can also be started from the search (Ctrl K).

# The steps

1. **Uplink:** behind a home router (a FRITZ!Box, Speedport, Vodafone
   Station: the default), by DHCP straight from the provider (a cable
   modem in bridge mode), a fixed address from the provider, or PPPoE (a
   DSL or fibre modem in bridge mode).
2. **Details:** behind a home router, the address the uplink got from it
   and whether that is in the LAN's network (see below), and whether the
   LAN gets IPv6 from the router; for a fixed address, the address with its prefix and the
   gateway; for PPPoE, the user name, the password and, when the modem
   does not tag, the VLAN (Deutsche Telekom: 7).
3. **LAN:** where the LAN is. Its address is changed on the box's screen
   (`testudo console`, key a): changed from the browser, it would cut the
   browser off before the change could be confirmed.
4. **In front:** behind a home router, what to set on it (see below);
   for PPPoE, that the modem stays in bridge mode.
5. **Review:** every object it creates or changes, as one change set,
   applied and confirmed like any other change.

# Behind a home router

Most homes in Germany have the provider's router in front (a FRITZ!Box).
The node sits behind it: its uplink takes an address from the router by
DHCP, its LAN is its own network, and the LAN goes out through both (two
address translations, which is fine for going out).

- **The same network twice.** A FRITZ!Box uses 192.168.178.0/24, which
  the factory LAN (192.168.1.0/24) does not touch. Other routers use
  192.168.1.0/24 themselves; then nothing gets through. The wizard stops
  at the details step and names a free network for the LAN, such as
  192.168.10.1/24, to set on the box's screen (key a) first. The box's
  screen shows the clash too, under *Uplink*, and the engine raises a
  warning while it lasts.[^uplink]
- **IPv6.** The node asks the router for a prefix (a /62) by DHCPv6 and
  announces its first /64 on the LAN (SLAAC). The router has to hand
  prefixes to routers behind it.
- **On the router** (the FRITZ!Box's menus):
  - Heimnetz › Netzwerk › the node › "Diesem Netzwerkgerät immer die
    gleiche IPv4-Adresse zuweisen": a fixed address, which port sharing
    needs.
  - Heimnetz › Netzwerk › Netzwerkeinstellungen › IPv6-Einstellungen ›
    DHCPv6-Server: "DNS-Server, Präfix (IA_PD) und IPv6-Adresse (IA_NA)
    zuweisen", for IPv6 on the LAN.
  - Internet › Freigaben › Portfreigaben: single ports for what is served
    from inside, such as UDP 51820 for WireGuard. Not "Exposed Host",
    which hands the node every port.
- The router's network is the zone `wan`: the Web UI and SSH stay closed
  from there, as from the internet.

# What it makes

- **Behind a home router:** the uplink by DHCP; with IPv6, a
  [DHCPv6 client](../../model/dhcpv6_client.md) on the uplink that asks
  for an address and a /62 and gives the LAN its first /64, and a
  [router advertisement](../../model/router_advert.md) on the LAN.
- **Fixed address:** the uplink's address, a [gateway](../../model/gateway.md)
  and the default [route](../../model/route.md) through it.
- **PPPoE:** the uplink without an address; with a tag, a
  [VLAN](../../model/vlan.md) and an [interface](../../model/interface.md)
  on it; the [credential](../../model/credential.md) with the password
  (in the secret store, never in the model); the [PPPoE link](../../model/pppoe.md)
  `ppp0` with the default route; and an interface that puts `ppp0` into
  the uplink's zone, so its address translation and rules apply.

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

[^wizards]: The wizards
[^setup]: The setup code
[^uplink]: The uplink's clash check
