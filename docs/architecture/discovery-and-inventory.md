---
type: Architecture
title: "Discovery and the device inventory"
description: "How the device inventory is built: a device is what every source said about it, each statement with its source, time and confidence; fields resolve by a fixed precedence, and devices that are one machine merge."
status: draft
tags: [discovery, devices, evidence, nmap, merge]
sources:
  - id: evidence
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/evidence.go"
    title: "The evidence model"
  - id: merge
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/merge.go"
    title: "Merges and suggestions"
  - id: adr
    resource: "../decisions/0033-journeys.md"
    title: "ADR: everything works together (I1, I2)"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Discovery and the device inventory

```mermaid
flowchart LR
  S1[ARP, ICMP, mDNS, NetBIOS] --> I
  S2[DHCP packets and leases] --> I
  S3[LLDP, SNMP, switch MAC tables] --> I
  S4[nmap: OS, services] --> I
  S5[NAC, identity map] --> I
  M[Manual entries, merges] --> I
  I[(Inventory:<br/>evidence per device)] --> R[Resolved fields<br/>with provenance]
  R --> C[Console, hosts, flows]
```

**In words:** every source reports **evidence**, one statement each
(attribute, value, source, time, confidence) about a device. The
inventory keeps all of it, history included. The fields a device shows
are **resolved** from the evidence, each with where it came from: "from
nmap, 2 h ago, 96 %".[^evidence]

# Identity

- A device is identified by its MAC, so the same MAC is the same device
  whatever its address.
- An address change adds evidence; it never makes a new device.
- The ID made from a MAC is the same on every member (UUIDv5).
- A device first seen by its address only folds into its MAC's device
  when that MAC appears.
- A **private MAC** (locally administered) that brings a DHCP client ID
  or a client certificate a known device has joins that device
  automatically. Anything weaker is a suggestion.[^merge]

# Precedence

1. A **manual** entry wins.
2. Then the source's **rank** for the attribute. For the name: a host,
   then DHCP, NAC, LLDP, SNMP, nmap, mDNS, NetBIOS, reverse DNS. For the
   OS: nmap, then the DHCP vendor class, then LLDP and SNMP.
3. Within a rank, **confidence × freshness**: each source's word halves
   per half-life (ARP an hour, nmap a week).

A **scan** reports every open port of the range it covered, so a port it
no longer finds is closed. A probe only adds what it saw.

# Merges

Devices that are one machine (wired and Wi-Fi, a rotated private MAC)
are **merged** by a model object.[^merge] The merged device shows all its
devices' evidence, and a field choice decides a disagreement. Each device
keeps its own evidence, so deleting the merge separates them with
nothing lost.

# Storage

Evidence lives in the node's SQLite (`device_records`,
`device_evidence`) and is kept 90 days after a device was last seen.
Merges and host links are model objects and replicate.

# Citations

- `evidence`: [The evidence model](https://github.com/dateo/testudo/blob/main/internal/discovery/evidence.go)
- `merge`: [Merges and suggestions](https://github.com/dateo/testudo/blob/main/internal/discovery/merge.go)
- `adr`: [ADR: everything works together (I1, I2)](../decisions/0033-journeys.md)

[^evidence]: The evidence model
[^merge]: Merges and suggestions
