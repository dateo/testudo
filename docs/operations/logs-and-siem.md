---
type: How-to
title: "Send logs to a SIEM"
description: "Where logged packets go, exporting firewall, alert, access, audit and configuration records as syslog, CEF or JSON, and flow export."
status: draft
tags: [logs, siem, export]
sources:
  - id: logexport
    resource: "https://github.com/dateo/testudo/blob/main/internal/logexport/logexport.go"
    title: "The log exports"
  - id: configcmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/config_cmd.go"
    title: "testudo config verify"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Send logs to a SIEM

- **Logged packets** (rules with logging on, the policy's drop logging)
  show on Policy › [Firewall rules](../features/policy/firewall-rules.md) and go to the
  log exports; they no longer go to the kernel log.
- **Log exports** (System › [Settings](../features/system/settings.md)) send
  firewall, alert, access, audit and configuration records to a collector
  as syslog (RFC 5424), CEF or JSON, over UDP, TCP or TLS. The Settings
  page shows each export's state.[^logexport]
- **Flows** go out as IPFIX or NetFlow v9: the flow export protocol is a
  node setting.
- **Integrity:** `testudo config verify` checks the hash chain of the
  configuration log; every node also checks it hourly and alerts when it
  breaks.[^configcmd]

## Node settings

Thresholds, flow export and the integrations (Sentry, Guacamole, MaxMind)
are node settings of the model: one object for every node, and per site
or per node where they differ; the narrowest applies. An empty value is
the built-in default. Whether a node may write to the kernel stays its own
switch (Settings, "allow netops writes", or `--allow-netops-write`).

See [Monitor Testudo](monitoring.md) for metrics and SNMP.

# Citations

- `logexport`: [The log exports](https://github.com/dateo/testudo/blob/main/internal/logexport/logexport.go)
- `configcmd`: [testudo config verify](https://github.com/dateo/testudo/blob/main/cmd/testudo/config_cmd.go)

[^logexport]: The log exports
[^configcmd]: testudo config verify
