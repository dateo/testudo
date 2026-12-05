---
type: How-to
title: "Network access control: who joins which network"
description: "Network access control (NAC, 802.1X and MAB) in the console: roles that put a device in a zone and VLAN, policies that pick the role, scopes in Monitor or Enforce mode, RADIUS clients, endpoints and sessions."
status: draft
tags: [user-guide, nac, 802.1x, mab, radius]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/nac.js"
    title: "The Network access page"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/nac.go"
    title: "The network access kinds of the model"
  - id: radius
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall rules for RADIUS clients"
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

## The page

| Tab | What it is for |
| --- | --- |
| **Overview** | Authenticated sessions, rejects, quarantined endpoints, how much is enforced; where network access applies; what Monitor would have done; recent rejects with the reason |
| **Policies** | The rules that pick a role, in order, next to the roles |
| **Roles** | What a device gets: a zone, its VLAN, timeouts |
| **Endpoints** | The devices Testudo has decided something about: owner, registration, quarantine, certificate |
| **RADIUS clients** | The switches and access points that ask, with their shared secret |
| **Device certificates** | The certificates of devices people set up at the guest portal for Enterprise Wi-Fi; delete one to revoke it ([Wi-Fi](wifi.md#enterprise-wi-fi)) |
| **Sessions** | Who is connected where now, on this node |
| **Settings** | The scopes and their mode, the methods, and the FreeRADIUS engine |

![Network access overview: sessions, rejects, quarantine, and the scopes with their mode](images/network-access.png)

**Endpoints** and **RADIUS clients** start empty, each with a create
button; **Set up network access…** on RADIUS clients starts the wizard,
**Enterprise Wi-Fi…** the one for the firewall's own access point
([Wi-Fi](wifi.md#enterprise-wi-fi)).

![Endpoints: no endpoints yet, with Create endpoint](images/network-access-endpoints.png)

![RADIUS clients: no clients yet, with Create RADIUS client and the wizards Set up network access and Enterprise Wi-Fi](images/network-access-clients.png)

**Settings** shows where network access applies, the methods switches
and access points may use, and the FreeRADIUS engine. **Edit settings**
turns methods on and off and names the **certificate authorities**
whose client certificates count (EAP-TLS). In the demo the engine is
not installed, so the card says so in red.

![Network access settings: the scopes office-switches (Enforce) and warehouse-switches (Monitor), the methods EAP-TLS, MAB and EAP-TTLS on, PEAP off, unprotected methods not offered, and the FreeRADIUS engine](images/network-access-settings.png)

## Set up network access with the wizard

1. Click **Set up network access** (Overview) or **Set up network
   access…** (RADIUS clients).
2. Follow the steps: the switches and access points as RADIUS clients
   with one shared secret, the methods, registration and quarantine.
3. Every switch starts in **Monitor**
   ([the wizard](../features/wizards/set-up-network-access.md)).

## Add a switch or access point

1. On **RADIUS clients**, click **Create RADIUS client**.
2. Enter the **Source addresses** its requests come from, the **Shared
   secret** and the **Vendor**.
3. Optionally: **Change of authorization** (Testudo re-authenticates and
   disconnects sessions when policy or quarantine changes; **CoA port**
   empty is 3799) and **RADIUS over TLS** (2083/TCP).[^model]
4. Click **Apply**. The firewall then accepts RADIUS from those addresses
   only.[^radius]

## Define what a device gets: roles

A **role** names a **zone**; sessions arrive in that zone and Testudo
resolves its VLAN per site and switch. **VLAN choices** are only needed
where the zone has several VLANs on a switch. A role can also set
session and idle timeouts and a **Switch filter**.[^model]

![Network access roles: staff, phones, things, cameras and visitor, each with its zone](images/network-access-roles.png)

1. On **Roles**, create a role and pick its **Zone**.
2. Click **Apply**.

## Decide which role: policies

**Policies** are checked in order; the first that matches decides.[^page]
A policy matches on the method (`eap-tls` with a certificate, `mab` by
MAC address), groups or users, the certificate's issuer, name or
template, hosts or device kinds, the vendor prefix (OUI), the endpoint's
state, the switch or access point, the ports, the Wi-Fi network, the
site or a schedule. Its result is a **role**, **reject**,
**registration** (a portal where the device is registered) or
**quarantine**.

![Network access policies in order: staff certificates, phones, printers, cameras, and everything else to the guest role](images/network-access-policies.png)

1. On **Policies**, click **New policy**.
2. Fill in **When** and **Then** (and the **Role**).
3. Set its **Order**, then click **Apply**.

Brightwater gives staff laptops with a certificate from the NAC CA the
`staff` role, recognises phones, printers and cameras by their vendor,
and sends everything else to `visitor`.

## Move a scope from Monitor to Enforce

A **scope** says where network access applies (a site, a zone, a Wi-Fi
network, a switch or some of its ports) and its **mode**:

| Mode | What happens |
| --- | --- |
| Off | no checks; the firewall still applies |
| Monitor | every device gets on; Testudo records what Enforce *would* have done |
| Enforce | policies, registration and quarantine apply |

1. Start a new scope in **Monitor** (**Settings › Add scope**).
2. Read **Monitor: what would have happened** on the Overview until it is
   right.
3. On **Settings**, under **Where network access applies**, switch the
   scope to **Enforce**.

Nothing switches by itself; **Monitor until** is a reminder. Brightwater's
office switches are enforced; the warehouse's are still in Monitor.

## Act on one device

1. On **Sessions**, click a session.
2. **Why this role** shows the policies evaluated and the one that
   matched; the sheet shows the port, the scope and the zone.
3. **Re-authenticate** makes the switch ask again, **Quarantine** puts
   the endpoint in quarantine, **Disconnect** ends the session.
4. **Every decision for this endpoint in Logs** opens its history.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| A device lands in the wrong VLAN | An earlier policy matched, or the role's zone has no VLAN on that switch | Open the session: **Why this role**; fix the policy order or the zone's VLANs |
| Everyone gets on despite a reject policy | The scope is in **Monitor** or **Off** | Switch it to **Enforce** ([FAQ](../faq/what-does-monitor-mode-do-in-network-access.md)) |
| The switch gets no answer | Its address is not in **Source addresses**, the secret differs, no Message-Authenticator, or it asks the standby node of an HA pair | Fix the client; on a pair use the shared address |
| *network access (FreeRADIUS)* failed in Health | The engine does not run | Read `/var/log/testudo-radius/radius.log` |
| A device without a certificate cannot use PEAP | PEAP is off by default | [Why is PEAP off?](../faq/why-is-peap-off-for-network-access.md) |

More: [Troubleshooting](troubleshooting.md).

## Related

- [Enable network access control in Monitor mode](../how-to/enable-nac-in-monitor-mode.md)
- [Network access with 802.1X](../tutorials/network-access-with-8021x.md), a tutorial
- [Network access](../features/policy/network-access.md), the feature
- [What does Monitor mode do in network access?](../faq/what-does-monitor-mode-do-in-network-access.md)

# Citations

- `page`: [The Network access page](https://github.com/dateo/testudo/blob/main/internal/web/assets/nac.js)
- `model`: [The network access kinds of the model](https://github.com/dateo/testudo/blob/main/internal/model/nac.go)
- `radius`: [The firewall rules for RADIUS clients](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)

[^page]: The Network access page
[^model]: The network access kinds of the model
[^radius]: The firewall rules for RADIUS clients
