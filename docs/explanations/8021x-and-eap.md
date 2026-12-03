---
type: Explanation
title: "802.1X, EAP and MAC authentication"
description: "How a switch port asks a RADIUS server whether a device may join, what EAP-TLS and PEAP are, why MAB is weaker, and how a VLAN is assigned."
status: draft
tags: [nac, 802.1x, radius, learning]
sources:
  - id: nac
    resource: "https://github.com/dateo/testudo/blob/main/internal/nac/"
    title: "Network access control"
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: ieee
    resource: "https://standards.ieee.org/ieee/802.1X/7345/"
    title: "IEEE 802.1X"
  - id: rfc5216
    resource: "https://www.rfc-editor.org/rfc/rfc5216"
    title: "RFC 5216: EAP-TLS"
  - id: rfc3580
    resource: "https://www.rfc-editor.org/rfc/rfc3580"
    title: "RFC 3580: 802.1X RADIUS usage guidelines"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# 802.1X, EAP and MAC authentication

## The idea

A network socket in a meeting room lets anyone in. **802.1X** keeps a
switch port (or a Wi-Fi association) closed until the device has proven
who it is.[^ieee] Three roles:

| Role | Who | Does |
| --- | --- | --- |
| Supplicant | the device | proves its identity |
| Authenticator | the switch or access point | passes messages, opens the port |
| Authentication server | a RADIUS server | decides |

The proof travels in **EAP** (Extensible Authentication Protocol):
between device and switch as EAPOL frames, between switch and server
inside RADIUS packets.

## The methods

- **EAP-TLS**: the device presents a certificate, the server presents its
  own, both check each other. No password to steal; the strongest common
  method.[^rfc5216]
- **PEAP with MSCHAPv2**: a username and password inside a TLS tunnel.
  If a device does not check the server's certificate, a fake access
  point can capture the exchange and crack the password offline. Testudo
  leaves it off unless turned on in the settings.[^wizards]
- **MAB** (MAC authentication bypass): for printers, phones and IoT
  devices that cannot do 802.1X, the switch sends the MAC address as the
  identity. A MAC address is easy to copy, so MAB devices belong in
  narrow roles.

## The answer: a role, a VLAN

The server answers Accept or Reject. An Accept can carry attributes that
put the port into a VLAN (`Tunnel-Type`, `Tunnel-Medium-Type`,
`Tunnel-Private-Group-ID`) or apply a filter.[^rfc3580] Later the server
can change its mind with a **Change of Authorization** (CoA), for example
to quarantine a device.

## In Testudo

FreeRADIUS does the protocol; Testudo decides.[^nac] A **role** names a
zone (and so a VLAN); **policies** map what is known about a device
(method, certificate issuer, its registration or quarantine state) to a
role; **scopes** say per site, zone, Wi-Fi network, switch or ports
whether Testudo is **off**, in **Monitor** (allow and record what would
happen) or **Enforce**. Unknown devices go to a registration role (a
captive portal), quarantined ones to a remediation page.

Next: [Network access with 802.1X](../tutorials/network-access-with-8021x.md) and
[Enable network access control in Monitor mode](../how-to/enable-nac-in-monitor-mode.md).

# Citations

- `nac`: [Network access control](https://github.com/dateo/testudo/blob/main/internal/nac/)
- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `ieee`: [IEEE 802.1X](https://standards.ieee.org/ieee/802.1X/7345/)
- `rfc5216`: [RFC 5216: EAP-TLS](https://www.rfc-editor.org/rfc/rfc5216)
- `rfc3580`: [RFC 3580: 802.1X RADIUS usage guidelines](https://www.rfc-editor.org/rfc/rfc3580)

[^ieee]: IEEE 802.1X
[^rfc5216]: RFC 5216: EAP-TLS
[^wizards]: The wizards
[^rfc3580]: RFC 3580: 802.1X RADIUS usage guidelines
[^nac]: Network access control
