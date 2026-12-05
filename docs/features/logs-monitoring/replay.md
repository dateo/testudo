---
type: Feature
title: "Replay"
description: "Replay reconstructs a past session from what Testudo recorded: alerts, probe samples, flows and snapshots of firewall counters, routes, NAT rules and topology."
status: stable
tags: [features, logs-monitoring, feature]
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Replay

Replay reconstructs a past session from what Testudo recorded while it
ran: alerts, probe samples, flows and periodic snapshots of the firewall
counters, routes, NAT rules and topology.

In the console it is **Logs & monitoring › Replay** (`#/live/history`); in
the terminal it is `testudo sessions` and `testudo replay`. How to use the
console page: [Sessions and replay](../../user/sessions-and-replay.md#the-replay-page).

## Session capture

Every start of Testudo begins a new session. Its ID is the start time in
UTC and a random suffix, such as `20261204-154610-3f9a…`. Everything the
session records goes into the node's SQLite database
(`<storage>/testudo.db`), tagged with the session ID.

The cadence is built in:

| State                                         | Cadence                                |
| --------------------------------------------- | -------------------------------------- |
| firewall counters, route table, NAT rules, topology | every 30 s                       |
| neighbours and tracked connections            | what changed, every 30 s, with keyframes |
| flow snapshots                                | every 60 s                             |
| alerts                                        | when raised                            |
| PCAP                                          | only when a capture runs               |

## In the console

**Logs & monitoring › Replay** lists the past sessions (**Session**,
**Started**, **Ended**, **Length**, **Probe targets**). A session opens
with its **Anomaly timeline** (every alert in time order, filtered by
severity) and its **Snapshots**, each of which **Inspect** shows as
recorded. The address keeps the open session
(`#/live/history?open=<id>`).

## In the terminal

```bash
testudo sessions
```

Lists the past sessions; pick one to open it in replay.

```bash
testudo replay 20261204-154610-3f9a…
```

Opens one session directly. Replay shows a summary of the session (probe
samples, alerts, flows) and a scrollable timeline of samples and
anomalies: `j`/`k` or the arrow keys move, `g`/`G` jump to the start or
the end, `q` leaves.

## What replay can and cannot show

Replay can show:

* the alerts that fired, with their severity
* the probe samples (latency, packet loss, DNS)
* the snapshots of firewall counters, routes, NAT rules and topology
* the flows recorded in the session

Replay cannot reconstruct anything that was not recorded. Packets exist
only where someone ran a capture
([System › Diagnostics › Captures](../../user/diagnostics.md#capture-packets)).
