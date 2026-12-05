---
type: Feature
title: "Alerts"
description: "The alert engine listens for KindAnomaly events on the bus and maintains a deduplicated, severity-ranked list for the UI and replay."
status: stable
tags: [features, logs-monitoring, feature]
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Alerts

In the console the alerts are **Logs & monitoring › Logs › Alerts**
(`#/live/alerts`).

The alert engine listens for `KindAnomaly` events on the bus and
maintains a deduplicated, severity-ranked list for the UI and replay.

## Severity levels

| Level    | Meaning            |
| -------- | ------------------ |
| INFO     | informational      |
| WARN     | degraded condition |
| ERROR    | operational issue  |
| CRITICAL | severe degradation |

## Default thresholds

| Metric          | Default | Field of the node settings (group **Thresholds**) |
| --------------- | ------- | ------------------------------------------------- |
| Packet loss     | 2%      | **Packet loss threshold (%)**                     |
| DNS latency     | 120ms   | **DNS latency threshold (ms)**                    |
| RTT             | 150ms   | **Round-trip threshold (ms)**                     |
| Jitter          | 20ms    | **Jitter threshold (ms)**                         |
| Retransmissions | 5%      | **Retransmissions threshold (%)**                 |

Thresholds are `node_settings` objects of the configuration model, edited
in **System › Settings › Node settings**. One object can hold them
globally, for a site or for one node; the narrowest scope applies, and a
field left empty takes the built-in default. A change applies on every
node it covers and waits for the 60-second confirmation like any other
model change. Step by step:
[Logs, alerts and anomalies](../../user/logs-alerts-and-anomalies.md#change-a-threshold).

Thresholds are evaluated per metric on the analyzer tick. Crossing a
threshold raises an event with the appropriate severity; the incidents
engine applies dedupe (same source + same message within N seconds
collapses into one entry with a hit count).

## What triggers an alert

* sustained packet loss above threshold
* DNS resolution latency above threshold (any resolver)
* TCP retransmission rate above threshold
* route change on a monitored interface
* firewall drops exceeding rate threshold
* NAT table approaching exhaustion
* interface flapping
* discovery: previously-seen host going unreachable

## Replay

Every alert is recorded in the per-session SQLite database. Replay
renders the same severity colouring and dedupe behaviour as live mode.
The incident timeline in [replay.md](replay.md) is derived from this
table.
