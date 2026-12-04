---
type: How-to
title: "Network access control: who joins which network"
description: "Network access control (NAC, 802.1X and MAB) in the console: roles that put a device in a zone and VLAN, policies that pick the role, scopes in Monitor or Enforce mode, and the overview."
status: draft
tags: [user-guide, nac, 802.1x, mab, radius]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/nac.js"
    title: "The Network access page"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/"
    title: "The configuration model"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Network access control: who joins which network

With network access control (NAC), switches and Wi-Fi access points ask
Testudo, over RADIUS, before they let a device onto a port or an SSID.
Testudo answers with the network the device belongs on: a staff laptop
with its certificate goes to the office VLAN, a desk phone to the voice
VLAN, an unknown device to the guest network. In the console it is
**Policy › Network access**.[^page] Background:
[802.1X and EAP](../explanations/8021x-and-eap.md).

## The overview

**Overview** shows the authenticated devices, rejects, quarantined
devices and how much of the network is enforced, then where
network access applies and in which mode. **Monitor: what would have
happened** lists the decisions a Monitor scope would have enforced.

![Network access overview: sessions, rejects, quarantine, and the scopes with their mode](images/network-access.png)

## Roles: what a device gets

A **role** names a **zone** and the **VLAN** for it, per switch or site
where they differ, and optionally session and idle timeouts. The zone
decides which firewall rules apply to the device.[^model]

![Network access roles: staff, phones, things, cameras and visitor, each with its zone](images/network-access-roles.png)

## Policies: which role

**Policies** are checked in order; the first that matches decides.[^page]
A policy matches on the method (`eap-tls` with a certificate, `mab` by
MAC address), groups or users, the certificate's issuer or template,
the vendor part of the MAC address (OUI), the device kind, the switch,
the port, the SSID, the site or a schedule. Its result is a **role**,
**reject**, **registration** (a portal where the device is registered)
or **quarantine**.

![Network access policies in order: staff certificates, phones, printers, cameras, and everything else to the guest role](images/network-access-policies.png)

Brightwater gives staff laptops with a certificate from the NAC CA the
`staff` role, recognises phones, printers and cameras by their vendor,
and sends everything else to `visitor`.

## Scopes: Monitor before Enforce

A **scope** says where network access applies (a site, a zone, an SSID,
a switch or some of its ports) and its **mode**:

| Mode | What happens |
| --- | --- |
| Off | every device gets on, without checks |
| Monitor | every device gets on; Testudo records what it *would* have decided |
| Enforce | the decision is applied |

Start a new scope in **Monitor**, read *what would have happened* until
it is right, then switch to **Enforce**. Brightwater's office switches
are enforced; the warehouse's are still in Monitor.

## Switches and access points

**RADIUS clients** are the switches and access points that ask, each
with its shared secret. **Endpoints** are the devices Testudo knows, with
their state; **Sessions** are who is connected where, now.

## Start with the wizard

**Set up network access** walks through a RADIUS client, the roles, the
policies and a scope in Monitor mode
([the wizard](../features/wizards/set-up-network-access.md)).

## Related

- [Enable network access control in Monitor mode](../how-to/enable-nac-in-monitor-mode.md)
- [Network access with 802.1X](../tutorials/network-access-with-8021x.md), a tutorial
- [What does Monitor mode do in network access?](../faq/what-does-monitor-mode-do-in-network-access.md)
- [Why is PEAP off for network access?](../faq/why-is-peap-off-for-network-access.md)

# Citations

- `page`: [The Network access page](https://github.com/dateo/testudo/blob/main/internal/web/assets/nac.js)
- `model`: [The configuration model](https://github.com/dateo/testudo/blob/main/internal/model/)

[^page]: The Network access page
[^model]: The configuration model
