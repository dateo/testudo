---
type: Feature
title: "Wizard: First setup"
description: "A new appliance: what it is for (home, small office, enterprise), how its uplink reaches the internet (behind a home router, DHCP, a fixed address or PPPoE), where its LAN is, and the best practices for its purpose."
status: draft
tags: [console, wizard, appliance]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: setup
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/setupcode.go"
    title: "The setup code"
  - id: uplink
    resource: "https://github.com/dateo/testudo/blob/main/internal/uplink/uplink.go"
    title: "The uplink's clash check"
timestamp: "2026-11-30T19:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-30T19:00:00Z }
---

# Wizard: First setup

A new appliance: what it is for (home, small office, enterprise), how its uplink reaches the internet (behind a home router, DHCP, a fixed address or PPPoE), where its LAN is, and the best practices for its purpose.[^wizards]

# How it starts

An appliance makes no user with a password (`--first-admin=code`). Its
screen shows a **setup code**; the sign-in page asks for it with the name
and password of the first administrator, and this wizard then opens by
itself.[^setup] It can also be started from the search (Ctrl K).

# The steps

1. **Purpose:** home (a household, perhaps a home office), small office
   (a few to some dozen people) or enterprise (a site of a larger
   organisation, with its own IT). It preselects the best practices (step
   6); for an enterprise the uplink starts at a fixed address.
2. **Uplink:** behind a home router (a FRITZ!Box, Speedport, Vodafone
   Station: the default), by DHCP straight from the provider (a cable
   modem in bridge mode), a fixed address from the provider, or PPPoE (a
   DSL or fibre modem in bridge mode).
3. **Details:** behind a home router, the address the uplink got from it
   and whether that is in the LAN's network (see below), and whether the
   LAN gets IPv6 from the router; for a fixed address, the address with its prefix and the
   gateway; for PPPoE, the user name, the password and, when the modem
   does not tag, the VLAN (Deutsche Telekom: 7).
4. **LAN:** where the LAN is. Its address is changed on the box's screen
   (`testudo console`, key a): changed from the browser, it would cut the
   browser off before the change could be confirmed.
5. **In front:** behind a home router, what to set on it (see below);
   for PPPoE, that the modem stays in bridge mode.
6. **Best practices:** checkboxes, ticked for the purpose, each saying
   why (see below); untick what is not wanted. Below them, what the
   wizard only recommends.
7. **Review:** every object it creates or changes, as one change set,
   applied and confirmed like any other change. When everything is as
   asked already, the wizard says so and ends: a second run changes
   nothing.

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

# Best practices

What the wizard makes or changes when ticked; each leaves alone what is in
place already.

| Practice | Ticked for | What it does |
| --- | --- | --- |
| A stricter packet filter | all | the [firewall policy](../../model/firewall_policy.md) drops invalid packets and guards against SYN floods; for an enterprise it logs its drops |
| Threat lists, dropped on the uplink | all | the free [intel sources](../../model/intel_source.md) of the catalog, an [alias](../../model/alias.md) `threat-sources` (c2, botnet, attacker) and an [XDP filter](../../model/xdp_filter.md) `early-drop` on the uplink |
| DNS filtering | all | every [resolver](../../model/dns_resolver.md) blocks malware, phishing and c2 names and keeps DNSSEC on |
| Time for the LAN | all | an [NTP service](../../model/ntp_service.md) `lan-time` on the LAN (Debian pool), or the LAN added to the one there is |
| Intrusion detection (IPS) | small office, enterprise | an [IPS policy](../../model/ips_policy.md) `lan-ips` on the LAN's zone: detection only (`ids`) for a small office, inline (`ips`) for an enterprise |

A practice the node cannot have (no firewall policy, no resolver, no
threat lists in the catalog) is shown greyed out, with why.

Recommended, set up separately (the wizard makes none of them):

- all: a second factor (TOTP) for every administrator; management over
  the VPN only; the break-glass access on the box's screen (key h).
- home and small office: untrusted devices (IoT, guests) in a zone of
  their own.
- enterprise: logs to the SIEM (Log export), a management zone of its
  own, the organisation's identity sources, and a second node (Cluster &
  HA).

Default-deny stays on, and the Web UI and SSH stay reachable from the LAN
only, whatever is ticked.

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

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `setup`: [The setup code](https://github.com/dateo/testudo/blob/main/internal/engine/setupcode.go)
- `uplink`: [The uplink's clash check](https://github.com/dateo/testudo/blob/main/internal/uplink/uplink.go)

[^wizards]: The wizards
[^setup]: The setup code
[^uplink]: The uplink's clash check
