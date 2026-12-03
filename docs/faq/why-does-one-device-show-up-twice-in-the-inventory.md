---
type: FAQ
title: "Why does one device show up twice in the inventory?"
question: "Why does one device show up twice in the inventory?"
description: "It used two MAC addresses (Wi-Fi and cable, or a randomised MAC); merge the records."
status: draft
tags: [faq]
sources:
  - id: evidence
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/evidence.go"
    title: "Device evidence"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Why does one device show up twice in the inventory?

**Short answer:** It used two MAC addresses (Wi-Fi and cable, or a randomised MAC); merge the records.

Devices are keyed by MAC address. A laptop on Wi-Fi and on a cable, or a phone with a randomised MAC, looks like two devices until they are merged. Testudo suggests merges with the evidence for them; a merge keeps all evidence and can be undone.[^evidence]

**Read more:** [From discovery to policy](../tutorials/from-discovery-to-policy.md).

# Citations

- `evidence`: [Device evidence](https://github.com/dateo/testudo/blob/main/internal/discovery/evidence.go)

[^evidence]: Device evidence
