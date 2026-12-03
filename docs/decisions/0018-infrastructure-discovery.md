---
type: Architecture Decision
title: "ADR 0018: Infrastructure discovery over SNMP"
description: "Testudo's topology is drawn from traffic: who talks to whom (flows, the device inventory, passive LLDP on its own ports)."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-23T15:45:21Z"
generated: { by: docs-agent/1, at: 2026-11-23T15:45:21Z }
---

# ADR 0018: Infrastructure discovery over SNMP

Status: accepted, 2026-11-23 (requested by the project owner).

## Context

Testudo's topology is drawn from traffic: who talks to whom (flows, the
device inventory, passive LLDP on its own ports). It does not know the
network it sits in: which switch port a host is on, which ports carry
which VLANs, how the switches and firewalls are cabled. The request is to
query the switches and firewalls over SNMPv3 and map the infrastructure
and the configuration of their ports from what they report: LLDP, their
interface, MAC and ARP tables.

The existing SNMP code (`internal/discovery/snmp.go`) is a hand-rolled
SNMPv2c GET of six system objects. SNMPv3 with authentication and
privacy (HMAC-SHA-2, AES) and table walks are more than a bespoke encoder
should carry.

## Decision

**Library.** `github.com/gosnmp/gosnmp` (BSD-2-Clause): SNMP v1, v2c and
v3 (USM: MD5, SHA, SHA-224 to SHA-512; DES, AES-128 to AES-256), BulkWalk.
Read only: Testudo never sets anything on a device.

**Model.** Two kinds, both global:

- `snmp_profile`: how to ask. `version` v3 (default) or v2c; for v3 the
  user, `auth_protocol` (SHA, SHA-224, SHA-256, SHA-384, SHA-512; MD5 is
  refused), `priv_protocol` (AES, AES-192, AES-256; DES refused),
  `security_level` (authPriv, default, or authNoPriv), the passwords as
  credentials (`auth_credential`, `priv_credential`, ADR 0007), the
  `context`; for v2c the community as a credential. Port, timeout,
  retries.
- `infra_discovery`: what to ask. `seeds` (addresses or networks to start
  from), `networks` (the only networks a poll may go to: a neighbour
  outside them is shown but never asked), `profiles` (tried in order;
  the first that answers is kept for that device), `every` (at least
  5 minutes), `follow_neighbors` (crawl the management addresses that LLDP
  and CDP name), `max_devices` (default 256), enabled. The node that
  polls is the one its scope applies to.

**What is read** (one BulkWalk per table, per device):

| MIB | tables | gives |
| --- | --- | --- |
| SNMPv2-MIB | system | name, description, object id, location, contact, uptime |
| ENTITY-MIB | entPhysicalTable (chassis rows) | model, serial, firmware, hardware revision |
| IF-MIB | ifTable, ifXTable | ports: name, alias, type, MAC, admin and oper state, speed, MTU, last change |
| IP-MIB | ipAddrTable, ipAddressTable | the device's addresses, per port |
| IP-MIB | ipNetToMediaTable, ipNetToPhysicalTable | ARP and neighbour tables: IP ↔ MAC, per port |
| BRIDGE-MIB | dot1dBasePortTable, dot1dTpFdbTable | bridge port ↔ ifIndex, MAC table |
| Q-BRIDGE-MIB | dot1qTpFdbTable, dot1qVlanStaticTable, dot1qPortVlanTable, dot1qVlanCurrentTable | MAC table per VLAN, VLAN names, egress and untagged ports, PVID |
| LLDP-MIB | lldpLocChassisId, lldpLocPortTable, lldpRemTable, lldpRemManAddrTable | own identity, neighbours per port with their management addresses |
| CISCO-CDP-MIB | cdpCacheTable | neighbours of Cisco gear |

A table a device does not have is simply empty; nothing fails because of
one.

**The map.** Each poll yields one device record: identity (LLDP chassis
id, else the system name, else the address polled), its ports with their
VLAN configuration (PVID, tagged and untagged VLANs from the egress and
untagged bitmaps), neighbours, MAC and ARP entries. Links are made from
LLDP/CDP: a neighbour is matched to a polled device by chassis id, system
name or a management address, and its port to a port of that device by
name, description or MAC. Hosts are placed on the edge port where their
MAC is learned: a port with an LLDP neighbour is an uplink and places no
host; of several edge ports, the one with fewest MACs wins. ARP entries
from any device give the host its IP. Testudo itself is a device of the
map, from its own interfaces, neighbour table and passive LLDP.

**Storage.** SQLite: `infra_devices` keeps the newest record per device
(JSON) and when it was polled; `infra_changes` the differences between two
polls (a port up or down, a VLAN added to or removed from a port, a
neighbour gone or new, a MAC on another port), kept 30 days. A change
on a port with a neighbour, and a neighbour lost, raise a warning.

**Running.** A poll of all devices is a job (ADR 0012): progress per
device, cancellable, one at a time. The engine polls on `every`, and on
request (`POST /api/v1/infra/poll`). Polling is parallel (8 devices at a
time) and gentle: max-repetitions 25, 2 s timeout, 1 retry.

**API.** `GET /api/v1/infra` (devices with their links, for the map),
`GET /api/v1/infra-devices/{id}` (one device: ports, VLANs, neighbours,
MACs and hosts), `GET /api/v1/infra-changes`, `POST /api/v1/infra-poll`
(not `/infra/devices/{id}`: that shape collides with the generic
`/api/v1/{plural}/{id}/used-by` in Go's router, as for the scans).
Read needs `discovery:read`, a poll `discovery:write`.

**Console.** Devices → Infrastructure: the map (switches and firewalls,
their links labelled with the two ports; hosts on demand), and a device
sheet with its port table (state, speed, PVID, tagged and untagged VLANs,
neighbour, MACs and hosts on the port).

## Classification (added 2026-11-23)

Each device of the map has a class — router, switch, firewall, access
point, wireless controller, load balancer, server, workstation, printer,
phone, camera, IoT device, console server, storage, hypervisor, host,
other — shown as an icon. `infra.Classify` derives it from the
sysDescr (vendor and product words), the enterprise of the sysObjectID
(Fortinet, Palo Alto, F5, MikroTik, ...) and the LLDP capabilities others
report; a host on a switch port is a host. An operator's word wins: the
global kind `device_class` names a device or host by MAC, chassis id,
address or system name and gives its class and, optionally, the name the
map shows. The map is redrawn only when it changed (a poll that ended, a
classification), in place: nodes keep their places, and the places a
person dragged them to are kept in that browser.

## Consequences

- One new module (gosnmp, no further dependencies).
- SNMPv3 secrets live in credentials, like every other secret; a profile
  without them cannot be enabled.
- The map is what the devices say. A device that does not answer is a
  neighbour seen by others, drawn but empty; a switch without LLDP is
  linked only through the MACs it learned.
- Not in this step: SNMP traps, writing anything to a device, LLDP-MED,
  STP state (BRIDGE-MIB dot1dStpPortTable) and LAG membership (IEEE8023-
  LAG-MIB) — candidates once the map stands.
