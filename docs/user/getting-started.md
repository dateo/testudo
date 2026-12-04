---
type: Tutorial
title: "Getting started with the console"
description: "A first tour of the Testudo console: signing in, the menu, the Overview page, and how a change is applied, confirmed or rolled back."
status: draft
tags: [user-guide, console, getting-started]
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: confirm
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "Applying and confirming a change"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Getting started with the console

Testudo is a firewall, a network access control (NAC) server, a
privileged access manager (PAM) and an observability tool in one Linux
appliance. You run all of it from one browser console. The screenshots
in these guides show *Brightwater Logistics*, a made-up company with a
head office, a branch and a warehouse; every name and address in them is
invented ([how they are made](../development/docs-demo.md)).

## Sign in

Open `https://<firewall>:8443/` and sign in. A new node creates the
user `testudo` on its first start and prints the password once; change
it under **System › Settings › My account**. The appliance makes no user:
its screen shows a one-time setup code, and the login page takes it to
make the first administrator. Your administrator may require a second factor:
then the console asks you to set one up before it shows anything else
([Users, groups and roles](users-groups-and-roles.md)).

## The menu

The menu on the left groups the console's pages:[^nav]

| Group | Pages | Guide |
| --- | --- | --- |
| Policy | Firewall rules, NAT & port forwarding, Threat prevention, Network access, Zero-trust access, Guest access | [Firewall rules and NAT](firewall-rules-and-nat.md), [Network access control](network-access-control.md), [Privileged access](privileged-access.md) |
| Objects | Hosts & groups, Services & groups, Dynamic lists | [Devices, hosts and groups](devices-and-hosts.md) |
| Logs & monitoring | Logs, Traffic, Sessions, Replay | [Traffic and flows](traffic-and-flows.md) |
| Network | Interfaces, Routing, DHCP, DNS, NTP, VPN, Load balancing | [Interfaces and DHCP](interfaces-and-dhcp.md), [Remote access VPN](remote-access-vpn.md) |
| Inventory | Devices, Network devices, Topology | [Devices, hosts and groups](devices-and-hosts.md) |
| System | Users & authentication, Health, Diagnostics, Changes, Cluster & HA, Certificates & credentials, Settings | [Users, groups and roles](users-groups-and-roles.md) |

You see only the pages your role allows. **Search** (`Ctrl K`) finds any
page, object, address or device. The pin next to a page's title keeps it
at the top of the menu.

## The Overview page

**Overview** answers "is everything all right?" for every site: the
network health grade, throughput, what the policy blocked, and
**Needs you**, the most urgent open alerts first. Each alert opens the
page that explains it.

![Overview: health, throughput, the alerts that need you and the sites](images/overview.png)

## How a change is applied

Everything you configure (a rule, a user, a DHCP scope, a NAC policy) is
an object of one configuration model, kept on every member of a cluster.
Saving an object applies it at once:[^confirm]

1. A change that only touches the model (a host's description) applies
   directly.
2. A change that alters what runs (rules, interfaces, who may sign in)
   applies **with a 60 s confirmation**. A bar shows the countdown and a
   **Roll back now** button. When the page still reaches the firewall
   after a few seconds, that proves you have not locked yourself out, and
   the console confirms the change. If nothing confirms it, the firewall
   rolls it back by itself after 60 seconds.

Several related changes can go together as a **change set**
(System › Changes › Change sets) and be applied as one.

## See and undo what changed

**System › Changes › Change history** lists every commit with who made
it and what it changed. **Revert** takes one back; the revert applies with
the same confirmation.

![Changes: the history of commits, each with a Revert button](images/changes.png)

## Next

- [Firewall rules and NAT](firewall-rules-and-nat.md)
- [Privileged access](privileged-access.md)
- [Network access control](network-access-control.md)
- The full feature reference: [features](../features/index.md); the steps
  of one task: [how-to](../how-to/index.md).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `confirm`: [Applying and confirming a change](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^nav]: The console's navigation
[^confirm]: Applying and confirming a change
