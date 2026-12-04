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
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Devices, hosts and groups

Testudo keeps two lists that meet: **devices** are what it *sees* on the
network, and **hosts** are what you *configure*. Rules, DNS records, DHCP
reservations and port forwards name hosts, so they follow a server when
its address changes.[^inventory]

## Devices

**Inventory › Devices** lists every device seen, with what each source
said about it: DHCP and ARP (address, MAC, name), the active scan (open
ports, operating system), LLDP and SNMP (the switch port it is plugged
into), NAC (who signed in) and the switches' MAC tables.

![Devices: switches, access points and servers with their kind, vendor and open ports](images/devices.png)

- **Managed as** shows the host a device is, or *not a host*; **Save as
  host** makes one of it.
- **Scan a network** runs an active scan; **Schedules** repeats it.
- **Merges** joins two rows that turned out to be one device.

## Hosts

**Objects › Hosts & groups › Hosts** lists the hosts with their addresses,
DNS names, MAC address and what uses them.

![Hosts: Brightwater's servers with their addresses and how many objects use each](images/hosts.png)

**Used by** counts the rules, records and forwards that name a host;
*unused* hosts are candidates for clean-up. **Consistency** shows where
the model disagrees with itself or with what the network sees.

## Host groups

A **host group** collects hosts, other groups and networks, such as
`domain-controllers` or `web-farm`. A rule that names the group covers
every member.

![Host groups: domain controllers, hypervisors and the web farm](images/host-groups.png)

## Related

- [Why does one device show up twice in the inventory?](../faq/why-does-one-device-show-up-twice-in-the-inventory.md)
- [Why should a DNS record or a port forward name a host instead of an address?](../faq/why-should-a-dns-record-or-a-port-forward-name-a-host-instead-of-an-ad.md)
- [From discovery to policy](../tutorials/from-discovery-to-policy.md), a tutorial

# Citations

- `inventory`: [Discovery and the inventory](https://github.com/dateo/testudo/blob/main/internal/discovery/)

[^inventory]: Discovery and the inventory
