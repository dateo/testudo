---
type: Feature
title: "Wizard: First setup"
description: "A new appliance: how its uplink reaches the internet (DHCP, a fixed address or PPPoE) and where its LAN is."
status: draft
tags: [console, wizard, appliance]
sources:
  - id: wizards
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: setup
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/engine/setupcode.go"
    title: "The setup code"
generated: { by: docs-agent/1, at: 2026-11-30T19:00:00Z }
---

# Wizard: First setup

A new appliance: how its uplink reaches the internet (DHCP, a fixed address or PPPoE) and where its LAN is.[^wizards]

# How it starts

An appliance makes no user with a password (`--first-admin=code`). Its
screen shows a **setup code**; the sign-in page asks for it with the name
and password of the first administrator, and this wizard then opens by
itself.[^setup] It can also be started from the search (Ctrl K).

# The steps

1. **Uplink:** by DHCP (a cable modem or a router in front), a fixed
   address from the provider, or PPPoE (a DSL or fibre modem in bridge
   mode).
2. **Details:** for a fixed address, the address with its prefix and the
   gateway; for PPPoE, the user name, the password and, when the modem
   does not tag, the VLAN (Deutsche Telekom: 7).
3. **LAN:** where the LAN is. Its address is changed on the box's screen
   (`testudo console`, key a): changed from the browser, it would cut the
   browser off before the change could be confirmed.
4. **Review:** every object it creates or changes, as one change set,
   applied and confirmed like any other change.

# What it makes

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
