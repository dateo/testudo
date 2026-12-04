---
type: How-to
title: "Devices, hosts and groups"
description: "The inventory in the console: devices discovered from DHCP, ARP, scans and other sources, hosts and host groups as objects that rules, DNS and NAT follow, and turning a device into a host."
status: draft
tags: [user-guide, inventory, devices, hosts]
sources:
  - id: inventory
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/"
    title: "Discovery and the inventory"
  - id: objects
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/objects.go"
    title: "Hosts and host groups in the model"
  - id: console
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "The Devices page"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Devices, hosts and groups

Testudo keeps two lists that meet: **devices** are what it *sees* on the
network, and **hosts** are what you *configure*. Rules, DNS records, DHCP
reservations and port forwards name hosts, so they follow a server when
its address changes.[^inventory] Devices are in **Inventory › Devices**;
hosts and host groups in **Objects › Hosts & groups**.

## The page

**Inventory › Devices** has the tabs **Overview**, **Devices**,
**Scans**, **Schedules** and **Merges**. **Devices** lists every device
seen, with what each source said about it: DHCP and ARP (address, MAC,
name), the active scan (open ports, operating system), LLDP and SNMP (the
switch port it is plugged into), NAC (who signed in) and the switches'
MAC tables.

![Devices: Brightwater's switches, access points and servers with their kind, vendor, open ports and the host each is](images/devices.png)

The columns include **Kind**, **Plugged in**, **Managed as** (the host a
device is, or *not a host*), **Vendor**, **Open ports** and **Connect
with**. **Vendor**, **OS family** and **Kind** filter the list.

**Objects › Hosts & groups** has **Overview**, **Hosts**, **Host
groups** and **Consistency**.

![Hosts: Brightwater's servers with their addresses and how many objects use each](images/hosts.png)

**Used by** counts the rules, records and forwards that name a host;
*unused* hosts are candidates for clean-up.

## Scan a network

1. On **Devices**, type an address or a network (`192.168.1.0/24`) under
   **Discovered devices**.
2. Click **Scan a network**. Open ports and operating system hints fill
   in as the scan runs; **Scans** lists the runs.
3. To repeat it, add a schedule on **Schedules**.

## Make a device a host

1. On **Devices**, open the row's menu (`…`).
2. Click **Save <address> as a host…**, then **Save as host**, or add it
   straight to a host group.
3. The host is created with the 60 s confirmation; **Managed as** now
   names it.[^console]

An internal address nobody has named shows *Unknown device* with
**Identify** in the traffic views.

## Create a host or a host group

1. On **Hosts**, click **Create host**. Give its **Addresses** (IPv4 or
   IPv6, networks or ranges), **DNS names** that are followed as their
   answers change, and its **Hardware address**.[^objects]
2. Click **Apply**.

A **host group** collects hosts, other groups and networks, such as
`domain-controllers` or `web-farm`. A rule that names the group covers
every member.

![Host groups: domain controllers, hypervisors and the web farm](images/host-groups.png)

1. On **Host groups**, click **Create host group**.
2. Pick its **Members** and click **Apply**.

## Join two records of one device

A laptop on Wi-Fi and on a cable looks like two devices. Testudo
suggests pairs that may be one machine, with the reasons, each with
**Merge…**. To merge by hand, select both rows on **Devices** and choose
**Merge…**. **Merges** lists what was joined; **Separate…** on a merged
device undoes it.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| One device shows up twice | Two MAC addresses (Wi-Fi and cable, a randomised MAC) | Merge them ([FAQ](../faq/why-does-one-device-show-up-twice-in-the-inventory.md)) |
| A rule still points at a server's old address | It names an address, not a host | Name the host instead ([FAQ](../faq/why-should-a-dns-record-or-a-port-forward-name-a-host-instead-of-an-ad.md)) |
| An old flow shows a name that no longer exists | Flows keep the names as of their time | Nothing to fix ([FAQ](../faq/why-does-an-old-flow-show-a-host-name-that-no-longer-exists.md)) |
| A *model consistency* warning in Health | The model disagrees with itself or with the network | Open **Objects › Hosts & groups › Consistency** |

More: [Troubleshooting](troubleshooting.md).

## Related

- [From discovery to policy](../tutorials/from-discovery-to-policy.md), a tutorial
- [Devices](../features/inventory/devices.md) and [Hosts](../features/objects/hosts.md), the features
- [Network devices](network-devices.md): switches and access points
- [Services and dynamic lists](services-and-dynamic-lists.md)

# Citations

- `inventory`: [Discovery and the inventory](https://github.com/dateo/testudo/blob/main/internal/discovery/)
- `objects`: [Hosts and host groups in the model](https://github.com/dateo/testudo/blob/main/internal/model/objects.go)
- `console`: [The Devices page](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)

[^inventory]: Discovery and the inventory
[^objects]: Hosts and host groups in the model
[^console]: The Devices page
