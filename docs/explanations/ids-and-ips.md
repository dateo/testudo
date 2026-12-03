---
type: Explanation
title: "Intrusion detection and prevention"
description: "IDS against IPS, signatures and protocol detection, inline inspection through NFQUEUE, fail-open against fail-closed, and dropping early in the driver."
status: draft
tags: [ips, ids, learning]
sources:
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
  - id: xdp
    resource: "https://github.com/dateo/testudo/blob/main/internal/xdp/xdp.go"
    title: "XDP early drop"
  - id: suricata
    resource: "https://docs.suricata.io/"
    title: "Suricata documentation"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Intrusion detection and prevention

## The idea

A packet filter decides by addresses and ports. An **intrusion detection
system** (IDS) reads the content: it parses protocols (HTTP, TLS, DNS,
SMB, …) and matches **signatures** of known attacks, malware traffic and
policy violations.[^suricata] An IDS works on a copy and reports; an
**intrusion prevention system** (IPS) sits inline and drops what matches.

## Inline on Linux

The kernel hands packets to a user-space program through **NFQUEUE** and
waits for its verdict. Two choices matter:

- **Fail open (bypass)** lets packets through when the IPS is not there
  (restarting, overloaded). **Fail closed** drops them: safer, but a
  stopped IPS stops the network.
- Several queues (**fanout**) spread connections over threads.

## In Testudo

The IPS policy names the zones to inspect. The renderer adds a chain on
the forward hook just after the filter (priority `filter + 10`): what the
filter dropped never gets there, and what it accepted is queued to
Suricata, with `bypass` unless the policy is fail-closed and `fanout`
with more than one thread.[^fwrender] In IDS mode Suricata reads a copy
instead. Its events (alerts and the application protocol of each flow)
go into the logs and enrich flows.

**Before all of that**, an XDP program on the uplinks can drop sources of
threat lists in the network driver, before the kernel spends anything on
them; it is the first line against floods from known-hostile networks.[^xdp]
It counts its drops per list, and each list's page under External data
shows them.

## Limits

Encrypted traffic shows only its handshake (the TLS server name), not its
content. Signatures only know what is known; anomaly detection covers
some of the rest. See [Threat prevention](../features/policy/threat-prevention.md)
and [Turn on threat protection](../how-to/turn-on-threat-protection.md).

# Citations

- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `xdp`: [XDP early drop](https://github.com/dateo/testudo/blob/main/internal/xdp/xdp.go)
- `suricata`: [Suricata documentation](https://docs.suricata.io/)

[^suricata]: Suricata documentation
[^fwrender]: The firewall renderer
[^xdp]: XDP early drop
