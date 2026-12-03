---
type: Tutorial
title: "Reading flows and anomalies"
description: "A learning path through the Traffic and Logs pages: flows with their device, host, user and DNS name, the thresholds behind anomalies, alerts, and replaying the past."
status: draft
tags: [learning-path, flows, anomalies]
sources:
  - id: flowattr
    resource: "https://github.com/dateo/testudo/blob/main/internal/flowattr/"
    title: "Flow attribution"
  - id: anomaly
    resource: "https://github.com/dateo/testudo/blob/main/internal/config/config.go"
    title: "The default thresholds"
  - id: replay
    resource: "https://github.com/dateo/testudo/blob/main/internal/replay/"
    title: "Replay"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Reading flows and anomalies

**Prerequisites:** [Flows](../explanations/flows.md),
[How a packet crosses Testudo](how-a-packet-crosses-testudo.md).
**At the end** you can answer "who used the uplink at 03:14, and was
anything wrong" from the console.

## 1. Flows

Logs & monitoring › [Traffic](../features/logs-monitoring/traffic.md) shows flows as they
happen and as a Sankey of zones and services. Each end names its device,
host, user and the DNS name asked for, as of the flow's time.[^flowattr]
Pause the live view before reading a row; filters and facets narrow
by zone, host, service or user.

## 2. From an address to a person

Open an address: Testudo shows the device, the host, the user, the
switch port and NAC role, and offers to open the device or quarantine it.
An unknown address offers to identify it.

## 3. Anomalies

The anomaly engine compares measurements with thresholds. The defaults:[^anomaly]

| Metric | Default |
| --- | --- |
| Packet loss | 2 % |
| DNS latency | 120 ms |
| Round-trip time | 150 ms |
| Jitter | 20 ms |
| Retransmissions | 5 % |

WireGuard handshakes have their own: WARN after 180 s (with keepalive),
ERROR after 300 s, CRITICAL when never established. Thresholds are node
settings: global, per site or per node.

## 4. Alerts

An anomaly becomes an alert with a severity (INFO, WARN, ERROR,
CRITICAL), in Logs & monitoring › [Alerts](../features/logs-monitoring/alerts.md), with the
flows and the device it concerns.

## 5. Replay

[Replay](../features/logs-monitoring/replay.md) steps through a past period: flows, DNS,
alerts and route changes on one timeline.[^replay] Use it to see what
changed just before an incident.

## Check yourself

A flow from last week names a host that has since been deleted. Where
does the name come from? (The snapshot stored with the flow.)

# Citations

- `flowattr`: [Flow attribution](https://github.com/dateo/testudo/blob/main/internal/flowattr/)
- `anomaly`: [The default thresholds](https://github.com/dateo/testudo/blob/main/internal/config/config.go)
- `replay`: [Replay](https://github.com/dateo/testudo/blob/main/internal/replay/)

[^flowattr]: Flow attribution
[^anomaly]: The anomaly engine
[^replay]: Replay
