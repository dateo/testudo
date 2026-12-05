---
type: How-to
title: "Logs, alerts and anomalies"
description: "Logs & monitoring › Logs: the logging overview, the log categories and stored-log search with export, the alerts with their severities and thresholds, and the anomalies with Open, Seen and Expected."
status: draft
tags: [user-guide, logs, alerts, anomalies, monitoring]
sources:
  - id: logs
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/logs.js"
    title: "The Logs tab and stored-log search"
  - id: index
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The log categories"
  - id: app
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "The Alerts table"
  - id: settings
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "Node settings: the thresholds"
  - id: anomaly
    resource: "https://github.com/dateo/testudo/blob/main/internal/anomaly/anomaly.go"
    title: "How anomalies are found and grouped"
  - id: anpage
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/anomalies.js"
    title: "The Anomalies tab"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Logs, alerts and anomalies

Testudo keeps what happened in one log store, raises alerts when a
measurement crosses a threshold, and groups alerts and unusual values
into anomalies that someone should look at. All three are on one page,
**Logs & monitoring › Logs**, with four tabs: **Overview**, **Logs**,
**Alerts** and **Anomalies**.[^logs] The red number next to **Logs** in
the menu is the number of CRITICAL alerts in the live list.

## The page

| Tab | What it is for |
| --- | --- |
| **Overview** | Is logging complete, and is anything unusual in it? |
| **Logs** | The log categories, and a search over the stored logs |
| **Alerts** | Every alert the analyzers raised, worst and newest first |
| **Anomalies** | Alerts grouped into problems, and values outside their usual range, to acknowledge or mark as expected |

### Overview

![Logs overview: records per second, 6.4 MB stored, 1 day retention, a failing SIEM export, alerts by severity and the top error sources](images/logs-overview.png)

The tiles are **Records** (records per second over the range),
**Storage** (on disk, all categories), **Retention** (how far back the
oldest category reaches) and **SIEM export** (how many log exports
deliver). Below are **Alerts by severity** over time, **Top error
sources** and **Export status**, one line per log export with its error.
In the picture the export `siem` fails with an i/o timeout, which is
why the line at the top says "Export to siem fails".

## Read a log category

The **Logs** tab has a bar of categories:[^index]

| Category | What it lists |
| --- | --- |
| **Traffic** | Logged packets from rules that log and from the policy's drop logging, newest first |
| **Authentication & access** | The hash-chained access log of privileged access: who requested, approved, revoked |
| **Configuration & audit** | Privileged changes to the host |
| **Search history** | A search over everything the log store keeps |

The address names the open category (`#/live/logs?cat=audit`), so you
can bookmark it or send it to a colleague. The fields of each category
are described in [the log categories](../logs/index.md).

## Search the stored logs and export them

1. Open **Logs › Search history**.
2. Pick a category in the list: **Traffic**, **Threats**, **Alerts**,
   **System**, **Configuration & audit**, **Network devices**,
   **Signed-in addresses** or **Network access**.
3. Pick the time range. **Records over time** charts the category.
4. Type in **Filter: text or field:value**, for example `src:10.20.10.15`
   or `action:drop`. A complete `field:value` term becomes a chip and is
   asked of the server, so it searches all stored records of the range,
   not only those on screen.
5. **Export** saves the rows shown as **CSV of these rows** or **JSON of
   these rows**.

The search returns at most 1,000 records at a time; narrow the range or
the filter for more.[^logs] To send logs continuously to a SIEM, set up a
log export instead (System › Settings › **Log export**; see
[Send logs to a SIEM](../operations/logs-and-siem.md)).

## Read the alerts

**Alerts** lists what the analyzers raised: packet loss, slow DNS, DNS
failure bursts, failed HTTP probes, the firewall's own messages and
more.[^app]

![Alerts: critical packet loss and slow DNS alerts for the ERP and portal servers, newest first](images/alerts.png)

Each alert has a severity:

| Severity | Meaning |
| --- | --- |
| INFO | Informational, such as "packet filter back in step with the model" |
| WARN | A degraded condition |
| ERROR | An operational issue |
| CRITICAL | Severe degradation |

1. Use **Severity** to show only some levels, or type in the filter box.
2. **Columns** chooses the columns; **Export** saves the rows.
3. The table updates live. For history older than the live list, search
   the **Alerts** category in **Logs › Search history**.

A CRITICAL alert also makes Testudo save an incident snapshot of the
flows and connections around it; **Incident cooldown** sets the least
time between two of them.

## Change a threshold

Thresholds are **node settings**, objects of the configuration model: one
for every node, or one per site or per node where they differ; the one
with the narrowest scope applies, and an empty field takes the built-in
default.[^settings]

| Field (group Thresholds) | Default |
| --- | --- |
| Packet loss threshold (%) | 2 |
| DNS latency threshold (ms) | 120 |
| Jitter threshold (ms) | 20 |
| Round-trip threshold (ms) | 150 |
| Retransmissions threshold (%) | 5 |
| Retransmissions per flow (%) | 5 |
| Incident cooldown | 60 s |
| Expected download / upload (Mbit/s) | none: the grade's throughput part shows no data |

1. Open **System › Settings › Node settings**.
2. Open the object that applies to the node, or **Create node settings**
   and pick its **Scope** (global, one site or one node).
3. Change the fields under **Thresholds** and save.

The change applies at once on every node it covers; see
[Getting started](getting-started.md#how-a-change-is-applied) for when a
change asks for confirmation.

## Work through the anomalies

An anomaly is one problem, not one alert. Testudo makes them two
ways:[^anomaly]

- **Grouped alerts.** Alerts of WARN or worse with the same message,
  figures aside, that come within 30 minutes of each other join one
  anomaly ("54 alerts grouped"). A group closes after 30 minutes without
  a new alert. INFO alerts are never grouped.
- **Unusual values.** A series (drops, sessions, traffic, …) that leaves
  its usual range for this weekday and hour, learnt from the four weeks
  before. A series needs two weeks of history before it can raise one.

![Anomalies: 57 open, each a grouped alert such as slow DNS or packet loss, with the number of alerts grouped and the start time](images/anomalies.png)

The tab sorts them into **Open**, **Seen** and **Expected**, each with
its count. Anomalies that closed by themselves are counted under the
list ("3 closed by themselves this week").

1. Click an anomaly. A side sheet opens with:
   - **What is unusual**: the value against its usual range (unusual
     values only);
   - **Likely cause**: a change applied in the 15 minutes before it
     began, or "No change was applied in the 15 minutes before it
     began";
   - **Top contributors**: for blocked traffic, the sources with most
     logged packets;
   - **Context**, **Decisions** and **Was this anomaly useful?**
2. **Show in …** opens the list it comes from.
3. From the sheet's menu: **Acknowledge** moves it to **Seen**;
   **Assign to me** makes you its owner; **Mute for an hour** or **Mute
   for a day** shows it as Seen until then.
4. **Useful** or **Noise** tells the detector how sensitive to be for
   this figure; **Noise** also moves it to Seen.

### Mark an anomaly as expected

When a change caused it, the **Likely cause** box names the change, who
made it and when.

1. Click **Expected: caused by change N**. The anomaly moves to
   **Expected**, with your name and the reason.
2. If the change is not the cause, click **Not caused by this**.
3. If the change was a mistake and is the latest one, **Roll back change
   N** undoes it, with the usual 60 s confirmation.

Every decision is listed under **Decisions** with who and when, and
**Undo** takes it back.[^anpage]

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| **Traffic** shows nothing logged | No rule logs | Switch logging on for a rule or for the policy's drops ([Firewall rules and NAT](firewall-rules-and-nat.md)) |
| **SIEM export** is "0 of 1" | The collector does not answer | Check the address in Settings › Log export and that a rule lets the traffic out ([SIEM FAQ](../faq/how-do-i-send-logs-to-my-siem.md)) |
| Many alerts for one server | One fault, raised every probe | Work from **Anomalies**: they are grouped there |
| An alert keeps coming that is normal for you | The threshold is too strict | Raise it in Node settings |
| No unusual-value anomalies | The node has less than two weeks of history | Wait; grouped alerts work from the start |
| **Expected: caused by change N** is missing | No change was applied in the 15 minutes before | Acknowledge it instead |

## Related

- [Overview, Compare sites and Health](overview-and-health.md)
- [Sessions and replay](sessions-and-replay.md): an alert's timeline in a past session
- [Traffic and flows](traffic-and-flows.md)
- [Changes and audit](changes-and-audit.md)
- Feature reference: [Logs](../features/logs-monitoring/logs.md),
  [Alerts](../features/logs-monitoring/alerts.md)
- Background: [storage and retention](../architecture/storage-and-retention.md)

# Citations

- `logs`: [The Logs tab and stored-log search](https://github.com/dateo/testudo/blob/main/internal/web/assets/logs.js)
- `index`: [The log categories](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `app`: [The Alerts table](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)
- `settings`: [Node settings: the thresholds](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `anomaly`: [How anomalies are found and grouped](https://github.com/dateo/testudo/blob/main/internal/anomaly/anomaly.go)
- `anpage`: [The Anomalies tab](https://github.com/dateo/testudo/blob/main/internal/web/assets/anomalies.js)

[^logs]: The Logs tab and stored-log search
[^index]: The log categories
[^app]: The Alerts table
[^settings]: Node settings: the thresholds
[^anomaly]: How anomalies are found and grouped
[^anpage]: The Anomalies tab
