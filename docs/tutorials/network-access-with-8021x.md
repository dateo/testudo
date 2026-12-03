---
type: Tutorial
title: "Network access with 802.1X"
description: "A learning path for network access control: certificates, the RADIUS clients, a switch port in Monitor, reading the would-have decisions, then Enforce."
status: draft
tags: [learning-path, nac, 802.1x]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: nac
    resource: "https://github.com/dateo/testudo/blob/main/internal/nac/"
    title: "Network access control"
  - id: eapol
    resource: "https://w1.fi/wpa_supplicant/"
    title: "wpa_supplicant and eapol_test"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Network access with 802.1X

**Prerequisites:** [802.1X, EAP and MAC authentication](../explanations/8021x-and-eap.md),
[Zones and policies](../explanations/zones-and-policies.md).
**You need:** a switch (or access point) that does 802.1X and MAB, a test
device, and a Testudo node the switch can reach on UDP 1812/1813.
**At the end** a switch port asks Testudo, devices get roles, and you
know how to move from Monitor to Enforce safely.

## 1. Certificates

EAP-TLS needs a **server certificate** (what devices check FreeRADIUS
against) and an **authority** whose client certificates are trusted: the
local authority or your enterprise CA, in System ›
[Certificates & credentials](../features/system/certificates.md). Devices managed by an MDM
can enrol over SCEP ([SCEP](../technologies/go/scep.md)).

## 2. Zones for the roles

Make zones for registration (captive portal only), quarantine
(remediation page only) and the devices you trust, each with its VLAN on
the switches.

## 3. Run the wizard

[Enable network access control in Monitor mode](../how-to/enable-nac-in-monitor-mode.md)
walks through **Set up network access**: the switches and a shared
secret, the methods, the zones, and what happens when Testudo cannot
decide.[^wizards]

## 4. Configure the switch

On the switch: Testudo's address as RADIUS server with the shared secret,
accounting on, Change of Authorization allowed from Testudo, and 802.1X
with MAB fallback on one test port. Each vendor's syntax differs; the
RADIUS client's vendor in Testudo sets the attributes it sends.

## 5. Watch Monitor

Connect the test device. It appears under Sessions with its method,
identity and the role **Enforce would have given**; in Monitor the port
is allowed whatever the decision.[^nac] Without a device at hand,
`eapol_test` from wpa_supplicant sends an EAP-TLS exchange from any
Linux host.[^eapol]

## 6. Enforce, one scope at a time

When the would-have decisions are right for days, move the switch's
scope to Enforce (Policy › Network access › Settings). Then the next
switch. Keep MAB devices in narrow roles.

## Check yourself

What does Monitor protect you from? (Locking out every device on a
switch because one policy or certificate was wrong.)

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `nac`: [Network access control](https://github.com/dateo/testudo/blob/main/internal/nac/)
- `eapol`: [wpa_supplicant and eapol_test](https://w1.fi/wpa_supplicant/)

[^wizards]: The wizards
[^nac]: Network access control
[^eapol]: wpa_supplicant and eapol_test
