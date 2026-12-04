---
type: Runbook
title: "A site cut off from the cluster"
description: "A site that loses the cluster keeps running read-only; an urgent local change is an emergency override."
status: draft
tags: [runbook, cluster]
sources:
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/config.go"
    title: "The emergency override"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# A site cut off from the cluster

## Symptom

The cluster page shows a site unreachable; changes at that site are
refused.

## Steps

1. The site keeps running its configuration, read-only. Nothing needs to
   be done for traffic to continue.
2. For an urgent local change, a break-glass administrator makes an
   emergency override (`POST /api/v1/cluster/override`).[^web] It is kept
   and shown on the cluster page until someone resolves it there.
3. Restore the path between the sites (the fabric's tunnels, the raft
   port) and resolve the override.

See [cluster and HA](../../architecture/cluster-and-ha.md).

# Citations

- `web`: [The emergency override](https://github.com/dateo/testudo/blob/main/internal/web/config.go)

[^web]: The emergency override
