---
type: FAQ
title: "How do I send logs to my SIEM?"
question: "How do I send logs to my SIEM?"
description: "Add a log export: syslog, CEF or JSON over UDP, TCP or TLS."
status: draft
tags: [faq]
sources:
  - id: logexport
    resource: "https://github.com/dateo/testudo/blob/main/internal/logexport/logexport.go"
    title: "The log exports"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# How do I send logs to my SIEM?

**Short answer:** Add a log export: syslog, CEF or JSON over UDP, TCP or TLS.

Log exports send firewall, alert, access, audit and configuration records to a collector as syslog (RFC 5424), CEF or JSON, over UDP, TCP or TLS; flows go out as IPFIX or NetFlow v9.[^logexport]

**Read more:** [Send logs to a SIEM](../operations/logs-and-siem.md).

# Citations

- `logexport`: [The log exports](https://github.com/dateo/testudo/blob/main/internal/logexport/logexport.go)

[^logexport]: The log exports
