---
type: Tutorial
title: "From discovery to policy"
description: "From a device Testudo has only observed to a named host in rules, DNS and DHCP: evidence, merges, converting a device and objects that follow their host."
status: draft
tags: [learning-path, inventory, hosts]
sources:
  - id: journeys
    resource: "https://github.com/dateo/testudo/blob/main/docs/development/testing/journeys.md"
    title: "Journeys: everything works together"
  - id: evidence
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/evidence.go"
    title: "Device evidence and its precedence"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# From discovery to policy

**Prerequisites:** [Networking basics for Testudo](networking-basics.md),
[DHCP, router advertisements and SLAAC](../explanations/dhcp-and-slaac.md),
[DNS](../explanations/dns.md).
**At the end** you have turned an unknown device into a host that rules,
DNS records and a DHCP reservation follow.

## 1. A device appears

A new device gets a DHCP lease. Testudo creates a **device** from it: MAC
address, vendor (from the MAC prefix), the name it sent and its DHCP
fingerprint.[^journeys] Other sources add **evidence** to the same
device: ARP, LLDP and SNMP from switches, the switches' MAC tables, NAC
sessions, nmap scans. Each fact keeps its source, time and confidence.
When sources disagree, a manual value wins, then the stronger source
(nmap's OS guess ranks above a DHCP fingerprint), then confidence and
freshness.[^evidence]

Look at it in Inventory › [Devices](../features/inventory/devices.md).

## 2. Learn more about it

Run a scan with OS and service detection on it. Open ports, services and
the OS guess (with its accuracy) become evidence; a port closed since the
last scan leaves the device.

## 3. One machine, several records

A laptop on Wi-Fi and on a cable, a phone with a randomised MAC: Testudo
suggests a **merge** with the evidence for it. A merge keeps all evidence
and can be undone.

## 4. Make it a host

**Convert** the device: the host form is filled from it (name, address,
MAC) and offers DNS records and a DHCP reservation in the same change.
The device keeps its link to the host. See [Hosts & groups](../features/objects/hosts.md).

## 5. Use the host

- In a **rule**: from the host, or from a host group it belongs to.
- In a **port forward**: to the host.
- Its **DNS records** and **reservation** name the host.

## 6. The host moves

Change the host's address. Records, the reservation, port forwards,
rules and groups that name the host follow it on the next apply; a change
shows its impact first. Flows before the change stay with the old
address's owner at that time.

## Check yourself

Why does a DNS record name a host instead of holding an address? (So it
cannot keep answering with an address the host no longer has.)

**Next path:** [Reading flows and anomalies](reading-flows-and-anomalies.md).

# Citations

- `journeys`: [Journeys: everything works together](https://github.com/dateo/testudo/blob/main/docs/development/testing/journeys.md)
- `evidence`: [Device evidence and its precedence](https://github.com/dateo/testudo/blob/main/internal/discovery/evidence.go)

[^journeys]: Journeys: everything works together
[^evidence]: Device evidence and its precedence
