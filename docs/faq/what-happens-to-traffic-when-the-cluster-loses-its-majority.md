---
type: FAQ
title: "What happens to traffic when the cluster loses its majority?"
question: "What happens to traffic when the cluster loses its majority?"
description: "Traffic keeps flowing with the configuration each node has; only changes stop."
status: draft
tags: [faq]
sources:
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/config.go"
    title: "The emergency override"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# What happens to traffic when the cluster loses its majority?

**Short answer:** Traffic keeps flowing with the configuration each node has; only changes stop.

Without a majority the model takes no changes (the API answers 503), but every node keeps running what it has. A site cut off from the others runs read-only; a break-glass administrator can make an emergency override.[^web]

**Read more:** [A site cut off from the cluster](../operations/runbooks/site-cut-off.md), [Lost quorum](../operations/runbooks/quorum-lost.md).

# Citations

- `web`: [The emergency override](https://github.com/dateo/testudo/blob/main/internal/web/config.go)

[^web]: The emergency override
