---
type: FAQ
title: "Why does an old flow show a host name that no longer exists?"
question: "Why does an old flow show a host name that no longer exists?"
description: "Flows keep a snapshot of the names as of their time."
status: draft
tags: [faq]
sources:
  - id: flowattr
    resource: "https://github.com/dateo/testudo/blob/main/internal/flowattr/"
    title: "Flow attribution"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Why does an old flow show a host name that no longer exists?

**Short answer:** Flows keep a snapshot of the names as of their time.

Each end of a flow is resolved as of the flow's time, and the names are stored with it. A host deleted later keeps its name on its old flows, and an address that moved stays with its owner of the time.[^flowattr]

**Read more:** [Flows](../explanations/flows.md).

# Citations

- `flowattr`: [Flow attribution](https://github.com/dateo/testudo/blob/main/internal/flowattr/)

[^flowattr]: Flow attribution
