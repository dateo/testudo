---
type: FAQ
title: "What does Monitor mode do in network access?"
question: "What does Monitor mode do in network access?"
description: "It lets every device in and records what Enforce would have done."
status: draft
tags: [faq]
sources:
  - id: nacscope
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/nac.go"
    title: "Network access scopes"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# What does Monitor mode do in network access?

**Short answer:** It lets every device in and records what Enforce would have done.

A scope in Monitor never refuses a device. Each session shows the role Enforce would have given, so policies and certificates can be checked before anyone is locked out. Nothing moves to Enforce by itself; `monitor_until` is a reminder.[^nacscope]

**Read more:** [Enable network access control in Monitor mode](../how-to/enable-nac-in-monitor-mode.md).

# Citations

- `nacscope`: [Network access scopes](https://github.com/dateo/testudo/blob/main/internal/model/nac.go)

[^nacscope]: Network access scopes
