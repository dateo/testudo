---
type: Architecture
title: "Observability: from packets to relations"
description: "How collectors, the event bus and the engine turn packets, conntrack, leases, dnstap and exported flows into flows resolved to device, host and user as of their time."
status: draft
tags: [flows, observability, bindings, dnstap, ipfix]
sources:
  - id: flowattr
    resource: "https://github.com/dateo/testudo/blob/main/internal/flowattr/ends.go"
    title: "Flow attribution and ends"
  - id: bindings
    resource: "https://github.com/dateo/testudo/blob/main/internal/bindings/bindings.go"
    title: "The binding history"
  - id: dnstap
    resource: "https://github.com/dateo/testudo/blob/main/internal/dnstap/dnstap.go"
    title: "dnstap reader"
  - id: ipfix
    resource: "https://github.com/dateo/testudo/blob/main/internal/ipfix/collector.go"
    title: "IPFIX and NetFlow v9 collector"
  - id: adr
    resource: "../decisions/0033-journeys.md"
    title: "ADR: everything works together (I6)"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Observability: from packets to relations

```mermaid
flowchart LR
  P[Packets<br/>AF_PACKET] --> F[Flow aggregation]
  CT[conntrack<br/>NAT both sides] --> A
  F --> A[Attribution<br/>zone, tunnel, NAT, LB, country, app]
  BH[(Binding history<br/>who had an address when)] --> A
  DT[dnstap<br/>names asked for] --> A
  X[IPFIX / NetFlow v9<br/>from switches] --> A
  A --> V[Flows with their ends:<br/>device, host, user, quality, snapshot]
  V --> S[(Storage and replay)]
  V --> UI[Console: pills, filters]
```

**In words:**

- Testudo's own packets (AF_PACKET) are aggregated into flows. Where the
  kernel allows, eBPF adds each flow's TCP quality (RTT, retransmissions).
- Every flow is **attributed**: its zone and tunnel, both sides of an
  address translation (from conntrack), the load balancer's backend, the
  far end's country and AS, and the application the IPS saw.
- Each **end** is resolved against the binding history *as of the
  flow's start*. The name the client asked the resolver for (dnstap) is
  joined in.
- Flows that switches and routers export (IPFIX, NetFlow v9) go through
  the same attribution and keep who observed them.

# Resolution as of the time

The **binding history** records who had an address when.[^bindings] Its
sources report what they see now:

- the model's hosts;
- DHCP leases;
- the identity map (RADIUS accounting, the portal, directories);
- WireGuard peers' tunnel addresses;
- the device inventory.

A binding lasts while its source keeps reporting it. Resolving takes a
time, so traffic of an address that moved is never given to whoever has
it now. Exact sources (a lease, a host, an authentication) win over
derived ones (the inventory). With nothing bound, the quality says
*unknown*.

Each end stored with a flow carries:[^flowattr]

- the device, host and user by stable ID;
- the switch port and the NAC role;
- a **snapshot** of the name, so a deleted or renamed host still shows
  in old flows;
- the **quality**: exact, derived, guessed or unknown.

An inbound port forward resolves its server side to the host behind it
(`behind`), and keeps the public side in `pre_nat`.

# DNS names

Unbound writes its client responses over dnstap to a Unix socket the
engine reads.[^dnstap] A flow whose server address was in an answer to the
same client within the last minute carries the name asked for
(`qname`): `graph.microsoft.com`, not only an address.

The same answers are kept a day as the names of an address, for up to
100,000 addresses: the answer to a reverse (PTR) query a client made and
the names clients resolved to it. The lookup of an address
(`#/data/lookup`) shows them; Testudo never asks a resolver live.

# Exported flows

A collector on the node setting's UDP port decodes IPFIX (RFC 7011) and
NetFlow v9 (RFC 3954) with their templates.[^ipfix] Testudo also exports
its own flows as IPFIX or NetFlow v9.

# Citations

- `flowattr`: [Flow attribution and ends](https://github.com/dateo/testudo/blob/main/internal/flowattr/ends.go)
- `bindings`: [The binding history](https://github.com/dateo/testudo/blob/main/internal/bindings/bindings.go)
- `dnstap`: [dnstap reader](https://github.com/dateo/testudo/blob/main/internal/dnstap/dnstap.go)
- `ipfix`: [IPFIX and NetFlow v9 collector](https://github.com/dateo/testudo/blob/main/internal/ipfix/collector.go)
- `adr`: [ADR: everything works together (I6)](../decisions/0033-journeys.md)

[^flowattr]: Flow attribution and ends
[^bindings]: The binding history
[^dnstap]: dnstap reader
[^ipfix]: IPFIX and NetFlow v9 collector
