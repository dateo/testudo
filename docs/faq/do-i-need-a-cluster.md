---
type: FAQ
title: "Do I need a cluster?"
question: "Do I need a cluster?"
description: "No: a single Testudo node runs on its own without a cluster; a cluster adds replication of the model across sites."
status: draft
tags: [faq]
sources:
  - id: cluster
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/"
    title: "The cluster"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Do I need a cluster?

**Short answer:** No: a single Testudo node runs on its own without a cluster; a cluster adds replication of the model across sites.

A single node keeps its model on its own. A cluster replicates the model with Raft so that several sites share one configuration; an HA pair adds a standby that takes over the traffic.[^cluster]

**Read more:** [Build a cluster of sites](../operations/build-a-cluster.md), [Consensus and quorum](../explanations/consensus-and-quorum.md).

# Citations

- `cluster`: [The cluster](https://github.com/dateo/testudo/blob/main/internal/cluster/)

[^cluster]: The cluster
