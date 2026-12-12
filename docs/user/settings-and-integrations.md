---
type: How-to
title: "Settings and integrations"
description: "System › Settings in the console: node settings with their scope, log export to a SIEM, the SNMP agent, the integrations (IPFIX, Sentry, the remote gateways, the morning summary), name resolution and time, default data, and this node's own switch and account."
status: draft
tags: [user-guide, settings, integrations, siem, snmp]
sources:
  - id: ns
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "Node settings, log export and the SNMP agent"
  - id: integ
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The Integrations, Name resolution & time and Data & first run views"
  - id: node
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "This node and My account"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Settings and integrations

**System › Settings** holds what tunes Testudo rather than what it
enforces: the thresholds that raise alerts, where logs and flows are
sent, the integrations with other tools, the DNS and time servers the
firewall itself uses, and the one switch that belongs to the node alone.
Almost everything here is an object of the configuration model, so it
is versioned, audited and replicated like a firewall rule.[^ns]

## The page

![Settings, Node settings tab: one object named settings with the threshold columns empty, so the built-in defaults apply](images/settings.png)

| Tab | What it is for |
| --- | --- |
| Node settings | Thresholds, flow export and integrations, globally, per site or per node |
| Log export | Sending logs to a collector or SIEM |
| SNMP | The node's own SNMP agent, for a monitoring station |
| SNMP users | The SNMPv3 users that agent answers |
| Assistant models | The AI model endpoints the assistant may use ([Assistant](../features/system/assistant.md)) |
| Integrations | One card per integration with its state and a **Configure** link |
| Name resolution & time | The DNS and time servers that apply on this node, with a test |
| Data & first run | The default data sources: countries, networks, services and threat lists |
| Integrations status | Are exports and connections delivering? |
| This node | Whether this node may apply changes, learned baselines, and **My account** |

## Change a threshold

1. **Node settings**: open the object that applies, or click **Create
   node settings**.
2. Under **Thresholds**, set the value, such as **Packet loss threshold
   (%)**. A field left empty is the built-in default: packet loss 2 %,
   DNS latency 120 ms, jitter 20 ms, round trip 150 ms, retransmissions
   5 %.
3. Under **Scope**, choose *global*, one site or one node.
4. Apply. A change to node settings always waits for the 60-second
   confirmation ([Changes and audit](changes-and-audit.md)).

**The narrowest scope wins.** A node uses the node settings for itself
if there are any, else those of its site, else the global ones.[^ns] For
example, one global object can hold Brightwater's defaults while a
site on a slower line, such as `warehouse-south`, gets its own with a
lower **Expected download (Mbit/s)**.

Node settings also hold:

- **Flow export**: **IPFIX export**, **IPFIX collector**, interval,
  observation domain and **Flow export protocol** (empty is IPFIX;
  `netflow9` for collectors that only speak NetFlow v9); **Flow collector
  port** to receive IPFIX and NetFlow from your own switches;
  **eBPF telemetry**.
- **Integrations**: **Sentry DSN** (a credential). Guacamole is no longer
  here: it is a remote gateway under **Zero-trust access › Remote
  gateways** ([Privileged access](privileged-access.md#open-a-session-in-the-browser)).
  Settings that named a Guacamole became an external gateway of the same
  scope when Testudo was updated.
- **Name resolution & time**, **Sign-in page**, **Assistant**,
  **Network scan** and **Morning summary**, described below.

The fields marked *(moved)* are kept for old snapshots and cannot be
edited: the MaxMind databases are now intelligence sources, and
passwords now live in credentials.

## Send logs to a SIEM

1. **Log export › Create log export**.
2. **Collector**: `host:port`, such as `10.20.10.60:6514`.
3. **Transport**: `udp`, `tcp` or `tls`.
4. **Format**: `rfc5424` (syslog with structured data), `cef` (CEF in
   syslog) or `json` (one JSON object per line).
5. **What to send**: any of `firewall`, `alerts`, `audit`, `access` and
   `config`.
6. **Syslog facility**: empty is `local4`.
7. For TLS: **CA certificates (PEM)** (empty uses the system's) and
   **Server name** when it differs from the collector's host.
8. Tick **Enabled** and apply.[^ns]

The list's **Sending** column says whether the export is connected, how
many records it has sent, and the last error.

![Log export: the export siem to 10.20.10.60:6514 over TLS in RFC 5424, not connected, with the dial error shown](images/log-export.png)

More on what each category holds is in
[Send logs to a SIEM](../operations/logs-and-siem.md) and
[How do I send logs to my SIEM?](../faq/how-do-i-send-logs-to-my-siem.md).

## Let a monitoring station poll this node

1. **SNMP users › Create SNMP user**: a **User name**, an
   **Authentication password** and a **Privacy password**, both
   credentials. Users are read-only, authenticated with SHA-256 and
   encrypted with AES; community strings are not offered.[^ns]
2. **SNMP › Create SNMP agent**: the **Interfaces** it answers on, the
   **Allowed networks** (the monitoring systems), the **Users**, and
   optionally **Location** and **Contact**.
3. Apply. The agent answers with the node's interface counters,
   addresses and routes.

Reading your switches over SNMP is a different thing: see
[Network devices](network-devices.md).

## Check the integrations

**Integrations** shows one card each for **Log export (syslog, CEF,
JSON)**, **IPFIX / NetFlow**, **SNMP**, **MaxMind GeoIP**, **Sentry**,
**Remote gateways (Guacamole)**, **Morning summary** and **Intelligence sources**, with a
state (*off*, *not configured*, *configured*, the number of
destinations) and **Configure**, which opens the form that holds
it.[^integ] **Sentry** and **Morning summary** read the
node settings that apply to this node: the narrowest scope, with its
overrides. Sentry is *configured* when a credential is picked in
**Sentry DSN**.

![Integrations: the log export siem not connected with an i/o timeout; IPFIX, Sentry, Guacamole and the morning summary off; MaxMind moved to intelligence sources](images/integrations.png)

- **MaxMind GeoIP** says *moved*: the country and AS databases are now
  external data, under **Objects › Dynamic lists › External data** (see
  [Services and dynamic lists](services-and-dynamic-lists.md)).
- **Remote gateways (Guacamole)** lists the enabled gateways: guacd on the
  node (*managed*) or your Guacamole (*external*). They open the SSH and
  RDP sessions of access grants
  ([Privileged access](privileged-access.md#open-a-session-in-the-browser)).
- **Integrations status** is the same question as an overview page:
  **Integrations**, **Healthy**, **Log exports** and an **Integration
  status** table.

## Get a morning summary

In the node settings, under **Morning summary**: **Send at** (local
time such as `07:30`; empty sends none), **Mail to**, **Mail server**
(`host:port`), **Mail user**, **Mail password**, **Sender**, and a
**Webhook** that Slack or Mattermost can show. Once it is set up, the
Morning summary card on **Integrations** has **Send now** to try it.

## Check name resolution and time

**Name resolution & time** shows the values that apply on this node:
**DNS servers** and where each comes from, **Search domains**, **Time
sources**, **Time zone**, and what DHCP hands out as DNS and NTP. Type a
name and click **Resolve and read the clock** to test both.[^integ]
The test makes the node reach out, so it needs the diagnose action
(write on interfaces, firewall or routing). Without it the test is not
shown.
**Change in the node settings** opens the form; the fields are in the
node settings' **Name resolution & time** group.

## Choose the default data

**Data & first run** lists the default data sources (countries,
networks, services and threat lists) and whether each is on. They are
data, not enforcement: no rule, block list or IPS policy uses them until
you make one. Sources that need a key, such as GeoLite2, are added
under **Dynamic lists** with their key.[^integ]

## This node and My account

**This node** holds what is not in the model:[^node]

- **Allow changes on this node**: whether this node may write changes
  to the kernel at all. Off, it keeps and replicates the model but does
  not apply it. (The demo node in these screenshots runs without
  privileges, which is why its header says *degraded*; that is not how
  a real firewall should look.)
- **Reset learned baselines**: forget what Testudo learned is normal for
  each probe target, after a lasting change such as a new provider.
- **My account**: **Change password** (at least 10 characters), **Enroll
  MFA** and **Disable MFA**. The authenticator's QR code is shown once.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| A log export shows *not connected* with an i/o timeout | The collector is unreachable, or a rule blocks the way | Check the address and port from **Diagnostics**; check the collector listens on TLS |
| A threshold change has no effect on one node | A narrower node settings object applies there | Look for a site or node object with the same field set |
| IPFIX card shows *not connected* | Wrong collector address, or nothing listens there | Fix **IPFIX collector** in the node settings |
| The morning summary is not sent | **Send at** is empty, or no mail or webhook is set | Set both; try **Send now** |
| Changes are stored but nothing changes on the node | **Allow changes on this node** is off | Turn it on under **This node** |

## Related

- [Logs, alerts and anomalies](logs-alerts-and-anomalies.md)
- [Certificates and credentials](certificates-and-credentials.md)
- [Monitor Testudo](../operations/monitoring.md)
- [DNS and NTP](dns-and-ntp.md)
- Feature reference: [Settings](../features/system/settings.md)

# Citations

- `ns`: [Node settings, log export and the SNMP agent](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `integ`: [The Integrations, Name resolution & time and Data & first run views](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `node`: [This node and My account](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)

[^ns]: Node settings, log export and the SNMP agent
[^integ]: The Integrations, Name resolution & time and Data & first run views
[^node]: This node and My account
