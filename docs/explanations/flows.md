---
type: Explanation
title: "Flows"
description: "What a flow is, why Testudo stores flows instead of packets, where flows come from, and what a flow knows about its two ends."
status: draft
tags: [flows, observability, learning]
sources:
  - id: flowattr
    resource: "https://github.com/dateo/testudo/blob/main/internal/flowattr/"
    title: "Flow attribution"
  - id: ipfix
    resource: "https://github.com/dateo/testudo/blob/main/internal/ipfix/"
    title: "The IPFIX and NetFlow collector"
  - id: rfc7011
    resource: "https://www.rfc-editor.org/rfc/rfc7011"
    title: "RFC 7011: IPFIX"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Flows

## The idea

A **flow** is the summary of one conversation: the two addresses, the
protocol and ports (the 5-tuple), when it started and ended, and how many
packets and bytes went each way. Storing every packet of a busy network
is expensive and rarely needed; storing flows answers most questions
("who talked to whom, how much, when") at a fraction of the cost.
Packets are captured only on purpose, around an incident.

## Where flows come from

- **Connection tracking** on the node: every connection the kernel
  tracks.
- **Packet capture** on the node's interfaces, aggregated into flows,
  with TCP quality (retransmissions, round-trip time).
- **Exporters**: switches and routers that send IPFIX or NetFlow v9; the
  standard formats for flow records.[^rfc7011] Testudo receives them and
  can export its own.[^ipfix]

## What a Testudo flow knows

An address alone says little. Each end of a flow is resolved **as of the
flow's time** to:[^flowattr]

- the **device** (by its MAC address and evidence), the **host** of the
  model, the **user** (from a VPN peer, NAC or sign-in), the switch port
  and NAC role;
- the **DNS name** the client asked for just before ([DNS](dns.md));
- a **snapshot** of the names, so a deleted host's name stays on its old
  flows;
- for a port forward, the public address, the forward and the host
  behind it.

Because the address bindings have a history, old traffic stays with the
device that had the address then, not with today's.

Next: [Reading flows and anomalies](../tutorials/reading-flows-and-anomalies.md),
[observability](../architecture/observability.md).

# Citations

- `flowattr`: [Flow attribution](https://github.com/dateo/testudo/blob/main/internal/flowattr/)
- `ipfix`: [The IPFIX and NetFlow collector](https://github.com/dateo/testudo/blob/main/internal/ipfix/)
- `rfc7011`: [RFC 7011: IPFIX](https://www.rfc-editor.org/rfc/rfc7011)

[^rfc7011]: RFC 7011: IPFIX
[^ipfix]: The IPFIX and NetFlow collector
[^flowattr]: Flow attribution
