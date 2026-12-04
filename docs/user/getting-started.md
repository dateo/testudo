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
  - id: shell
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/shell.js"
    title: "The bar of a change waiting for confirmation"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Getting started with the console

Testudo is a firewall, a network access control (NAC) server, a
privileged access manager (PAM) and an observability tool in one Linux
appliance. You run all of it from one browser console. This tutorial
shows how to sign in, find your way through the menu, read the
**Overview** page, and how a change is applied, confirmed or rolled
back.[^nav]

The screenshots in these guides show *Brightwater Logistics*, a made-up
company with a head office, a branch and a warehouse; every name and
address in them is invented ([how they are made](../development/docs-demo.md)).
The demo node runs without privileges, so its screenshots show it
*degraded* and "rules not applied on this node"; a real node should not.

## The page

After signing in the console opens on **Overview**. It answers "is
everything all right?" for every site: the network health grade,
throughput, what the policy blocked, and **Needs you**, the most urgent
open alerts first. Each alert opens the page that explains it.

![Overview: health, throughput, the alerts that need you and the sites](images/overview.png)

The top bar shows the node you are on with its role (*Standalone*,
*Leader*, *Member*) and *degraded* when one of its subsystems is not
healthy, **Search**, and who you are signed in as. The menu on the left
groups the pages. You see only the pages your role allows.

## Sign in

1. Open `https://<firewall>:8443/`.
2. On a new node, sign in as `testudo` with the password the node printed
   once on its first start. The appliance makes no user: its screen shows
   a one-time **Setup code**, and the login page takes it with the name
   and password of the first administrator.
3. If your administrator requires a second factor, the console asks you
   to set one up before it shows anything else: scan the code with an
   authenticator app and enter the first code
   ([Users, groups and roles](users-groups-and-roles.md)).
4. Change the first password under **System › Settings › This node**,
   card **My account**.

## Find a page

1. Open a group of the menu (**Policy**, **Objects**, …) and pick a page.
   Most pages open on an **Overview** tab; the other tabs are the lists.
2. **Search** (`Ctrl K`) finds any page, object, address or device.
3. The pin next to a page's title keeps it at the top of the menu.

| Group | Pages | Guides |
| --- | --- | --- |
| Overview | Overview, Compare sites | [Overview and health](overview-and-health.md) |
| Policy | Firewall rules, NAT & port forwarding, Threat prevention, Network access, Zero-trust access, Guest access | [Firewall and NAT](firewall-rules-and-nat.md), [NAC](network-access-control.md) |
| Objects | Hosts & groups, Services & groups, Dynamic lists | [Hosts](devices-and-hosts.md), [Services and lists](services-and-dynamic-lists.md) |
| Logs & monitoring | Logs, Traffic, Sessions, Replay | [Logs and alerts](logs-alerts-and-anomalies.md), [Traffic](traffic-and-flows.md) |
| Network | Interfaces, Routing, DHCP, DNS, NTP, VPN, Load balancing | [Interfaces and DHCP](interfaces-and-dhcp.md), [Routing](routing.md) |
| Inventory | Devices, Network devices, Topology | [Devices](devices-and-hosts.md), [Network devices](network-devices.md) |
| System | Users & authentication, Health, Diagnostics, Changes, Cluster & HA, Certificates & credentials, Settings | [Users](users-groups-and-roles.md), [Changes](changes-and-audit.md) |

Every guide is listed under [All guides](#all-guides) below.

## Apply and confirm a change

Everything you configure (a rule, a user, a DHCP scope, a NAC policy) is
an object of one configuration model, kept on every member of a cluster.
Clicking **Apply** on an object makes the change live at once:[^confirm]

1. Open the object, change it and click **Apply**.
2. A change that only touches the model (a host's description) applies
   directly; nothing running changes.
3. A change that alters what runs (rules, interfaces, who may sign in)
   applies **with a 60 s confirmation**. A bar shows *Applied. Confirming
   in 5 s* and a **Roll back now** button.
4. When the page still reaches the firewall after those seconds, that
   proves you have not locked yourself out, and the console confirms the
   change (*Change confirmed*). If nothing confirms it, the firewall rolls
   it back by itself after 60 seconds.

A change someone else left waiting shows in a bar at the top of every
page: *Change N by … is applied and waits for confirmation*, the time
left, and **Changes**, **Roll back** and **Confirm**.[^shell]

**Add to change set…**, next to **Apply**, keeps a change with related ones in a **change set**
(**System › Changes › Change sets**) to review and apply them together.

## See and undo what changed

1. Open **System › Changes › Change history**. It lists every commit with
   who made it and what it changed.
2. Click **Revert** on a record and confirm. The revert is a new change
   and applies with the same confirmation.

![Changes: the history of commits, each with a Revert button](images/changes.png)

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| The console stops answering right after a change | The change cut you off | Wait 60 s for the rollback ([Locked out by a change](../operations/runbooks/locked-out.md)) |
| A change undid itself after a minute | It was not confirmed (the tab closed, the connection dropped) | Apply it again and keep the page open ([FAQ](../faq/why-did-my-change-undo-itself-after-a-minute.md)) |
| Only a QR code after signing in | A second factor is required and you have none yet | Scan it and enter the first code |
| No password for `testudo` | The first one is printed once | As root on the host: `testudo user passwd testudo` ([FAQ](../faq/how-do-i-reset-the-password-of-the-user-testudo.md)) |
| A page is missing from the menu | Your role cannot read it | Ask an administrator ([Users, groups and roles](users-groups-and-roles.md)) |

More symptoms: [Troubleshooting](troubleshooting.md).

## Related

- The full feature reference: [features](../features/index.md); the steps
  of one task: [how-to](../how-to/index.md).
- [Console navigation](../features/console-navigation.md).

## All guides

- **Start:** [Getting started](getting-started.md),
  [Overview and health](overview-and-health.md)
- **Policy:** [Firewall rules and NAT](firewall-rules-and-nat.md),
  [Threat prevention](threat-prevention.md),
  [Network access control](network-access-control.md),
  [Privileged access](privileged-access.md),
  [Guest access](guest-access.md)
- **Objects:** [Devices, hosts and groups](devices-and-hosts.md),
  [Services and dynamic lists](services-and-dynamic-lists.md)
- **Monitoring:** [Logs, alerts and anomalies](logs-alerts-and-anomalies.md),
  [Traffic and flows](traffic-and-flows.md),
  [Sessions and replay](sessions-and-replay.md)
- **Network:** [Interfaces and DHCP](interfaces-and-dhcp.md),
  [Routing](routing.md), [DNS and NTP](dns-and-ntp.md),
  [Remote access VPN](remote-access-vpn.md),
  [Site-to-site VPN](site-to-site-vpn.md),
  [Load balancing](load-balancing.md)
- **Inventory:** [Devices, hosts and groups](devices-and-hosts.md),
  [Network devices](network-devices.md)
- **System:** [Users, groups and roles](users-groups-and-roles.md),
  [Diagnostics](diagnostics.md), [Changes and audit](changes-and-audit.md),
  [Cluster and HA](cluster-and-ha.md),
  [Certificates and credentials](certificates-and-credentials.md),
  [Settings and integrations](settings-and-integrations.md)
- **Help:** [Troubleshooting](troubleshooting.md)

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `confirm`: [Applying and confirming a change](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `shell`: [The bar of a change waiting for confirmation](https://github.com/dateo/testudo/blob/main/internal/web/assets/shell.js)

[^nav]: The console's navigation
[^confirm]: Applying and confirming a change
[^shell]: The bar of a change waiting for confirmation
