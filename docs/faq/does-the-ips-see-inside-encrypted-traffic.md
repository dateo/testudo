---
type: FAQ
title: "Does the IPS see inside encrypted traffic?"
question: "Does the IPS see inside encrypted traffic?"
description: "No: it sees the handshake, such as the TLS server name, not the content."
status: draft
tags: [faq]
sources:
  - id: ips
    resource: "https://github.com/dateo/testudo/blob/main/internal/ips/"
    title: "The IPS renderer"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Does the IPS see inside encrypted traffic?

**Short answer:** No: it sees the handshake, such as the TLS server name, not the content.

Suricata inspects what it can parse. For TLS that is the handshake, including the server name, which Applications can allow or block by; the content stays encrypted.[^ips]

**Read more:** [Intrusion detection and prevention](../explanations/ids-and-ips.md).

# Citations

- `ips`: [The IPS renderer](https://github.com/dateo/testudo/blob/main/internal/ips/)

[^ips]: The IPS renderer
