---
type: FAQ
title: "What happens to traffic when the IPS stops?"
question: "What happens to traffic when the IPS stops?"
description: "By default it passes (bypass); a fail-closed policy drops it instead."
status: draft
tags: [faq]
sources:
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# What happens to traffic when the IPS stops?

**Short answer:** By default it passes (bypass); a fail-closed policy drops it instead.

Traffic is queued to Suricata with the `bypass` flag unless the IPS policy is fail-closed, so a stopped IPS does not stop the network by default. Suricata also keeps inspecting while Testudo restarts.[^fwrender]

**Read more:** [Suricata](../technologies/daemons/suricata.md).

# Citations

- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)

[^fwrender]: The firewall renderer
