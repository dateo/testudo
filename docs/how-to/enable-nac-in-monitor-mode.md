---
type: How-to
title: "Enable network access control in Monitor mode"
description: "Switches and access points ask Testudo who may join; start every switch in Monitor, read what Enforce would do, then enforce."
status: draft
tags: [nac, 802.1x, radius]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: nac
    resource: "https://github.com/dateo/testudo/blob/main/internal/nac/"
    title: "Network access control"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Enable network access control in Monitor mode

Network access control decides, per device and port, which role (and so
which zone and VLAN) a device gets. Background: [NAC](../architecture/nac.md).

## 1. Set it up, with the wizard

Start **Set up network access** from Policy › [Network access](../features/policy/network-access.md).[^wizards]

1. **Switches:** the [network devices](../features/inventory/network-devices.md) that will ask
   (their management address is where requests come from), other
   switches or controllers by address or network with their kind, and a
   shared secret of at least 16 characters. The secret is kept as a
   credential and never shown again; set the same on the switches.
2. **Methods:** EAP-TLS (certificates; recommended) with the server
   certificate devices check and the authority whose client certificates
   are trusted; MAC authentication (MAB) for printers, phones and IoT.
   PEAP stays off: MSCHAPv2 can be cracked offline if a client trusts the
   wrong server.
3. **Zones:** where unknown devices go (registration: the captive portal
   only), where quarantined devices go (a remediation page only), and
   where devices with a valid certificate go (the Corporate role).
4. **Start:** what happens if Testudo cannot decide: FreeRADIUS answers
   from its fallback table, reject, or no answer (switches use their
   critical VLAN).

The wizard makes the [RADIUS clients](../model/radius_client.md), the roles, the
[settings](../model/nac_settings.md), four [policies](../model/nac_policy.md) (quarantined endpoints;
company certificates; registered endpoints; everything else to
registration) and one [scope](../model/nac_scope.md) per switch in **Monitor**.

## 2. Monitor

In Monitor, devices are allowed and Testudo records what Enforce would
have done.[^nac] Point a switch port's 802.1X or MAB at this firewall with
the shared secret and connect a device: it appears under Sessions. Read
the would-have list for days, not minutes; a scope can carry
`monitor_until` as a reminder (nothing switches by itself).

## 3. Enforce

When the would-have list looks right, move the scope to **Enforce** in
the Settings tab of Network access. Scopes go from the most specific
(ports, then switch, Wi-Fi network, zone, site); move one switch first.

## When a device is refused

The NAC log shows the decision and the policy that made it. See
[FreeRADIUS](../technologies/daemons/freeradius.md) for the server's side.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `nac`: [Network access control](https://github.com/dateo/testudo/blob/main/internal/nac/)

[^wizards]: The wizards
[^nac]: Network access control
