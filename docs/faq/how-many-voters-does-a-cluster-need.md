---
type: FAQ
title: "How many voters does a cluster need?"
question: "How many voters does a cluster need?"
description: "An odd number: one per site, and a witness at a third place when there are two main sites."
status: draft
tags: [faq]
sources:
  - id: cluster
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/"
    title: "The cluster"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# How many voters does a cluster need?

**Short answer:** An odd number: one per site, and a witness at a third place when there are two main sites.

Changes need a majority of voters. Two voters are no better than one, because losing either stops changes; three survive the loss of one.[^cluster] Plan one voter per site, an odd number in all, and a small witness when there are only two main sites.

**Read more:** [Consensus and quorum](../explanations/consensus-and-quorum.md).

# Citations

- `cluster`: [The cluster](https://github.com/dateo/testudo/blob/main/internal/cluster/)

[^cluster]: The cluster
