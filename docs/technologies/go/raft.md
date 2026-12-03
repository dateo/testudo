---
type: Technology
title: "HashiCorp Raft"
description: "The consensus that replicates the configuration across the cluster's nodes: the model is a Raft log, stored in BoltDB."
tech: go:github.com/hashicorp/raft, go:github.com/hashicorp/raft-boltdb/v2, go:github.com/hashicorp/go-hclog
status: draft
tags: [cluster, raft]
sources:
  - id: cluster
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/"
    title: "The cluster"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# HashiCorp Raft

Raft is a consensus algorithm: members elect a leader, and every change the leader commits is on a majority before it counts. hashicorp/raft is the Go implementation Consul, Nomad and Vault use; raft-boltdb stores its log; go-hclog is its logger.

## Why Testudo uses it

The model has to be the same on every member and survive the loss of a minority. Raft gives that with a well-understood failure model.

## How Testudo uses it

Each model change is a Raft log entry applied by every member; snapshots and the log live under the storage directory.[^cluster] Raft's log lines go through hclog into Testudo's log. See [cluster and HA](../../architecture/cluster-and-ha.md).

## Debugging

- The console's cluster view shows members, the leader and each member's state; `testudo cluster recover --unsafe` is the last resort after a lost quorum.
- No leader: a majority of members must reach each other on the raft port; the firewall keeps it open for members.

## Upstream

- [hashicorp/raft](https://github.com/hashicorp/raft)
- [The Raft paper and site](https://raft.github.io/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/hashicorp/raft` | v1.7.1 | MPL-2.0 | `go.mod` |
| `github.com/hashicorp/raft-boltdb/v2` | v2.3.0 | MPL-2.0 | `go.mod` |
| `github.com/hashicorp/go-hclog` | v1.6.3 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `cluster`: [The cluster](https://github.com/dateo/testudo/blob/main/internal/cluster/)

[^cluster]: The cluster
