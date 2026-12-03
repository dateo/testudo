---
type: FAQ
title: "Is Testudo written in pure Go?"
question: "Is Testudo written in pure Go?"
description: "Yes, except host authentication through PAM, which is an opt-in cgo build."
status: draft
tags: [faq]
sources:
  - id: gomod
    resource: "https://github.com/dateo/testudo/blob/main/go.mod"
    title: "The module's dependencies"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Is Testudo written in pure Go?

**Short answer:** Yes, except host authentication through PAM, which is an opt-in cgo build.

WireGuard (wgctrl), connection tracking, netlink, SQLite and the eBPF program are pure Go. Host PAM is an opt-in cgo build (`internal/pamauth`).[^gomod]

**Read more:** [Technologies](../technologies/index.md).

# Citations

- `gomod`: [The module's dependencies](https://github.com/dateo/testudo/blob/main/go.mod)

[^gomod]: The module's dependencies
