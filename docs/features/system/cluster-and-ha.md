---
type: Feature
title: "Cluster & HA"
description: "Cluster and HA: sites, members, HA pairs, rollout policies and fencing devices."
status: draft
tags: [console, system]
resource: "testudo:console/live/cluster"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Cluster & HA

Cluster and HA: sites, members, HA pairs, rollout policies and fencing devices.[^page]

# Why

Several firewalls share one model and fail over without losing connections.

# How to use it

1. Initialise a cluster, join members.
2. Pair two members of a site; define the canary and the rollout.

# Where

| | |
| --- | --- |
| Navigation | System › Cluster & HA (`#/cluster-overview`) |
| Tabs | Cluster status, Flows across sites, Sites, Nodes, HA pairs, Rollout, Fence devices |
| Kinds of the model | [site](../../model/site.md), [cluster_node](../../model/cluster_node.md), [ha_pair](../../model/ha_pair.md), [rollout_policy](../../model/rollout_policy.md), [fence_device](../../model/fence_device.md) |
| Permissions | [`cluster.cluster_node`](../../permissions/cluster.cluster_node.md), [`cluster.fence_device`](../../permissions/cluster.fence_device.md), [`cluster.ha_pair`](../../permissions/cluster.ha_pair.md), [`cluster.rollout_policy`](../../permissions/cluster.rollout_policy.md), [`cluster.site`](../../permissions/cluster.site.md) |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
