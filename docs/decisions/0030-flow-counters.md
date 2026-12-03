---
type: Architecture Decision
title: "ADR: exact flow counters (prompt 15, part A, step 2)"
description: "Decision. net.netfilter.nfconntrackacct and nfconntracktimestamp join the privileged helper's sysctl allow list (internal/netops/sysctl.go); Testudo sets both to 1 at start and Health and Doctor report them (WARN when off, with the…"
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-26T15:49:35Z"
generated: { by: docs-agent/1, at: 2026-11-26T15:49:35Z }
---

# ADR: exact flow counters (prompt 15, part A, step 2)

Status: **approved 2026-11-26** with the recommended answers to QC1–QC3;
built (see As built). Context: the audit
[docs/testing/flow-counters-audit.md](../references/audits/flow-counters-audit.md),
which confirmed all six suspected causes (units partly) and found two more
defects; 17 tests reproduce them and fail today.

## C1. Kernel accounting is on, and "not counted" is not zero

**Decision.** `net.netfilter.nf_conntrack_acct` and
`nf_conntrack_timestamp` join the privileged helper's sysctl allow list
(`internal/netops/sysctl.go`); Testudo sets both to 1 at start and Health
and Doctor report them (WARN when off, with the fix). A connection created
before accounting was on, or whose counters the kernel does not keep, has
**no** counter, not zero: the API answers `null` and the UI "not counted".

## C2. Offloaded flows keep counting or say why not

**Decision.** The flowtable is rendered with `counter`
(`internal/fwrender`), so software offload keeps updating the conntrack
counters. The conntrack reader reads `IPS_OFFLOAD` and `IPS_HW_OFFLOAD`.
Every counter carries a quality: `exact`, `approximate` (offloaded, counter
known to lag) or `unavailable` (hardware offload on a driver that reports
nothing); the UI shows "approximate" or "not available" instead of a
number that stopped. Tests: the real-kernel test with offload on and off.

## C3. One direction definition: the client's

**Decision.** Defined once, in one Go type used by every view:

* **client** = the side that opened the connection (conntrack's original
  direction; for a captured flow without conntrack, the sender of the
  first packet, then the SYN, then the side with the non-service port);
* **out** = bytes and packets from the client, **in** = to the client,
  **total** = both.

The capture's lexicographic "end A / end B" goes; Talkers, the Sankey,
the overview, sessions, per-user and per-rule views use client/server and
out/in. The conntrack NAT status bits are fixed (off by one today, every
confirmed connection shows as translated), and "Translated to" shows the
translated tuple, not the reply tuple. IPFIX exports per QC2.

## C4. Deltas everywhere a rate or a sum over time is shown

**Decision.** One helper turns cumulative counters into deltas, keyed by
the counter's identity and **generation** (conntrack ID plus start
timestamp, rule UUID plus apply generation, interface index): a smaller
value or a new generation starts a new series (the delta is the new value,
never negative, never counted twice). Applied to:

* the IPFIX exporter (it sends `octetDeltaCount`, so it must send deltas);
* per-device bandwidth (counts the remainder of flows that leave the table);
* per-user grant usage (a total, no longer a high-water mark);
* rule counters across applies: the stage reads them before a reload and
  keeps a running total per rule UUID, so a rule's count survives an apply;
* HA failover: each node's series is its own; totals across nodes add
  per-node deltas.

A forwarded flow is counted **once** per flow in Talkers, the Sankey and
the overview; per-interface views keep counting it per interface.

## C5. One source per view, labelled

**Decision.**

| View | Source | Notes |
| --- | --- | --- |
| Flow table | capture (conntrack when capture is off, labelled) | |
| Sessions | conntrack | quality per C2 |
| Talkers, Sankey, overview KPIs | the flow store, aggregated over the chosen window on the server | not the 100/500 most recent flows |
| Per-rule | nftables rule counters, running totals (C4) | |
| Per-user | conntrack, accumulated per grant | |
| Per-interface | netlink link statistics | |
| Early drop | XDP counters | shown beside flows as dropped traffic |
| Load balancer | the proxy's statistics | |

Every number-bearing panel shows a **DataSourceChip** (source and time).
Sampled data (a future IPFIX/NetFlow collector) is scaled by its sampling
interval and labelled "sampled"; Testudo has no collector today.

## C6. Units and 64 bits

**Decision.**

* Counted bytes are **IP (L3) bytes** everywhere, so the capture on an L2
  and an L3 interface and conntrack agree (QC3).
* Rates in bits per second, volumes in bytes, both with **decimal**
  prefixes (kbit/s, Mbit/s, Gbit/s; kB, MB, GB), from one formatting
  module in Go and one in the browser (QC1).
* Counters are `uint64` in Go; in JSON a value above 2^53 − 1 is sent as a
  string and the browser keeps it as `BigInt`; a synthetic wrap test
  covers Go, JSON and the formatter.

## Order of work (after approval)

C1 and the NAT bit fix → C3 (direction type, capture client detection) →
C4 (delta helper, IPFIX, rule totals, grants, bandwidth) → C2 (flowtable
counter, offload quality) → C5 (server-side aggregates, chips) → C6
(formatter, L3 bytes, 64-bit JSON). Each step turns its failing audit
tests green; the namespace tests send known traffic per direction with
offload on and off and assert flows, sessions, rule, per-user and
per-interface counters within the protocol overhead the test computes.

## Questions for approval

* **QC1 Prefixes.** Recommended: decimal for rates and volumes (matches
  interface rates and the brief's "Gbit/s, GB"). Alternative: binary for
  volumes (KiB, MiB), decimal for rates.
* **QC2 IPFIX direction.** Recommended: two unidirectional records per
  flow with the client as source of the first (every collector reads
  them). Alternative: RFC 5103 biflow records (one record, fewer
  collectors understand them).
* **QC3 Bytes counted.** Recommended: IP bytes everywhere. Alternative:
  frame bytes where the capture sees frames (closer to interface
  counters, but disagrees with conntrack).

## As built

All 17 tests of the audit pass and run as ordinary tests (the two
real-kernel ones in the netns suite).

* **C1:** `nf_conntrack_acct` and `nf_conntrack_timestamp` are on the
  privileged side's allow list; the firewall stage switches both on with
  its first load. Health shows `conntrack-accounting` degraded, with the
  fix, when accounting is off. A connection the kernel did not count has
  `counted: false` and null counters in JSON (`netops.ConntrackFlow`);
  Sessions shows "not counted".
* **C2:** the flowtable is rendered with `counter`; entries carry
  `offloaded`/`hw_offload` and `counters` (exact, approximate,
  unavailable, none); Sessions marks approximate counts with ≈.
* **C3:** flows handed out by the aggregator have the client at A (the
  sender of the first packet unless it came from a service port to a
  client port); Flows names the ends Client and Server with Out and In;
  `FlowSummary` and the persisted flows are relative to the client; the
  conntrack read keeps the original and reply counters; the NAT status
  bits are right (bits 4 and 5); "Translated to" shows where translation
  sent the connection, not the reply tuple.
* **C4:** `internal/counters.Deltas` (identity and generation) feeds the
  IPFIX exporter (two records per flow, client first, deltas only), the
  per-device bandwidth, grant usage (a total over the grant's life) and
  the rule counters (running totals per rule across reloads, kept on disk
  in `rule-counters.json`). Talkers, processes and services count each
  conversation once (`flows.Conversations`).
* **C5:** flow rows and session rows say their source (`capture`,
  `telemetry`, `conntrack`), and both views show a source line.
* **C6:** the capture counts IP bytes (the IP header's length);
  `internal/units` and `TQ.bytes` format with decimal prefixes everywhere
  (console, overview, terminal).

**Open:** C5's server-side aggregates for Talkers, the Sankey and the
overview KPIs over the chosen window (they still read the most recent
flows), and the DataSourceChip on every number-bearing panel beyond Flows
and Sessions; C6's 64-bit JSON (values above 2^53 as strings, BigInt in
the browser); HA per-node series.

### Found in the scan lab: IPFIX without capture

The IPFIX exporter read only the capture's aggregator. Under the daemon
packet capture runs only when started by hand (the console's capture
action or the TUI), and it is gone on a new node; the aggregator then held
socket telemetry without counters, every delta was zero, and every message
carried the template alone (tiger-lily's collector counted the lab pair's
messages with observation domains 6681 and 6682 and no records). As the
flow table does, IPFIX now takes the connection table while capture is
off (`internal/ipfix`, `conntrackRecs`): two unidirectional records per
counted connection, opened direction first, deltas per direction, a
translated connection with its addresses after the translation; the table
is read whole, not the copy capped for display. The table has no start
times: a record covers the time since the last export.

### Found in the scan lab: IPFIX messages lost as fragments

With records in them, tdo1's messages arrived at tiger-lily and tdo2's did
not: the collector counted only the short last message of each of tdo2's
exports. Both sent the same full messages (1391 bytes); the lab's pods
have an MTU of 1400 (the cluster's overlay), so each full message left the
pod as two fragments, and fragments leaving one of the two workers were
lost on the way, while ICMP of 1500 bytes passed. An exporter seldom knows
the path MTU RFC 7011 (10.3.3) asks for, so a message now takes at most
1232 bytes (IPv6's minimum MTU less the IPv6 and UDP headers, the size
DNS settled on for the same reason): 20 records instead of 23, and no
fragments on overlays and tunnels.
