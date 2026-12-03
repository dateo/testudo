---
type: FAQ
title: "Do connections survive a failover of an HA pair?"
question: "Do connections survive a failover of an HA pair?"
description: "Yes: conntrackd keeps the session table of the standby in sync, and the virtual addresses move."
status: draft
tags: [faq]
sources:
  - id: harender
    resource: "https://github.com/dateo/testudo/blob/main/internal/harender/render.go"
    title: "The HA renderer"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Do connections survive a failover of an HA pair?

**Short answer:** Yes: conntrackd keeps the session table of the standby in sync, and the virtual addresses move.

keepalived moves the virtual addresses with VRRP, conntrackd has already copied the sessions to the standby, and Kea's leases move with its hot-standby.[^harender] Test it in a maintenance window by stopping the active node.

**Read more:** [Set up an HA pair](../operations/ha-pair.md), [VRRP and high availability](../explanations/vrrp-and-ha.md).

# Citations

- `harender`: [The HA renderer](https://github.com/dateo/testudo/blob/main/internal/harender/render.go)

[^harender]: The HA renderer
