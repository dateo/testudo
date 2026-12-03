---
type: Explanation
title: "Consensus and quorum"
description: "Why a cluster needs a majority to change its configuration, what a voter and a witness are, and what happens when the majority is lost."
status: draft
tags: [cluster, raft, learning]
sources:
  - id: cluster
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/"
    title: "The cluster"
  - id: raft
    resource: "https://raft.github.io/"
    title: "The Raft consensus algorithm"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Consensus and quorum

## The idea

When several nodes keep the same configuration, they must agree on the
order of changes, even if some are down or cut off. **Raft** solves this:
the nodes elect a leader; the leader appends each change to a log and
counts it as committed once a **majority** (a quorum) has stored it.[^raft]
Two halves of a split cluster can never both have a majority, so they can
never commit conflicting changes.

## Voters and majorities

| Voters | Majority | Can lose |
| --- | --- | --- |
| 1 | 1 | 0 |
| 2 | 2 | 0 |
| 3 | 2 | 1 |
| 5 | 3 | 2 |

Two voters are no better than one: losing either stops changes. That is
why Testudo plans **one voter per site and an odd number of voting
sites**, and a small **witness** node at a third place when there are two
main sites.

## In Testudo

The configuration model is the Raft log.[^cluster] Without a majority:

- traffic keeps flowing on every node with the configuration it has;
- the model takes no change (the API answers 503);
- a site that is cut off runs read-only; a break-glass administrator can
  make an emergency override, which stays visible until resolved.

The second node of an HA pair is a member **without a vote**; when the
pair's voter fails and a majority is left, the cluster gives the vote to
the partner.

When a majority is lost for good, `testudo cluster recover --unsafe`
makes a survivor a cluster of one; whatever only the lost members had is
gone. See [Lost quorum](../operations/runbooks/quorum-lost.md) and
[Build a cluster of sites](../operations/build-a-cluster.md).

# Citations

- `cluster`: [The cluster](https://github.com/dateo/testudo/blob/main/internal/cluster/)
- `raft`: [The Raft consensus algorithm](https://raft.github.io/)

[^raft]: The Raft consensus algorithm
[^cluster]: The cluster
