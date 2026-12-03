---
type: How-to
title: "Build a cluster of sites"
description: "Model the sites and nodes, start the cluster on the first node, join the others with tokens and plan the voters."
status: draft
tags: [cluster, raft]
sources:
  - id: cluster
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/"
    title: "The cluster"
  - id: clustercmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/cluster_cmd.go"
    title: "testudo cluster"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Build a cluster of sites

A cluster replicates the configuration model across nodes with Raft.[^cluster]
Background: [cluster and HA](../architecture/cluster-and-ha.md).

## 1. Model the sites and nodes

In System › [Cluster & HA](../features/system/cluster-and-ha.md), add the sites and
the nodes. Every node has its name (the host name, or `--node-name`), its
address, and for the fabric a mesh index and uplinks.

## 2. Listen on the site mesh

Each node listens for the cluster on the site mesh, never on a WAN:

```sh
# /etc/default/testudo on fw1
TESTUDO_ARGS="--listen 0.0.0.0:8443 --tls-auto --node-name fw1 --cluster-raft 10.255.255.1:7400 --cluster-api 10.255.255.1:7401"
```

## 3. Start and join

1. On the first node, start a cluster.
2. For every other node, on a member make a token: "Token for a voter"
   for a site's first node, "Token for a member without a vote" for the
   second node of a pair.
3. On the new node, join and paste the token.

## 4. Plan the voters

Plan one voter per site and an odd number of voting sites. With two main
sites, add a small witness node at a third place: without a majority the
model takes no changes.

## The fabric

The fabric (on the same page) builds the tunnels and BGP sessions between
the sites from the model; the keys fill in by themselves.

## When a member is lost

See [Lost quorum](runbooks/quorum-lost.md) (`testudo cluster recover`)[^clustercmd] and
[A site cut off from the cluster](runbooks/site-cut-off.md).

# Citations

- `cluster`: [The cluster](https://github.com/dateo/testudo/blob/main/internal/cluster/)
- `clustercmd`: [testudo cluster](https://github.com/dateo/testudo/blob/main/cmd/testudo/cluster_cmd.go)

[^cluster]: The cluster
[^clustercmd]: testudo cluster
