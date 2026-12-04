---
type: How-to
title: "Upgrade Testudo"
description: "Back up, upgrade the standby of a pair first, one node at a time across sites, and check readiness."
status: draft
tags: [upgrade]
sources:
  - id: hacmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/ha_cmd.go"
    title: "HA pairs"
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/web.go"
    title: "The readiness endpoint"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Upgrade Testudo

1. **Back up**: [Back up and restore](backup-and-restore.md).
2. **Inside a pair**, upgrade the standby first, then the active node; the
   active node's restart moves the addresses once, and connections
   survive. A pair that fences on the cluster's majority
   (`fence_on_cluster`) gives the addresses up while its daemon is down for
   longer than four seconds: upgrade the nodes one after the other, never
   together.[^hacmd]
3. **Across sites**, one node at a time. A change that needs the new
   version is refused ("finish the upgrade first") until every voter runs
   it.

```sh
apt install ./dist/testudo_<new>_amd64.deb    # restarts the service
curl -fsk https://localhost:8443/readyz
```

`/readyz` answers once the configuration is applied again.[^web]

The first start of a new version migrates the model where needed and
logs each migration; [Upgrade from before the model](upgrade-from-before-the-model.md)
lists them.

# Citations

- `hacmd`: [HA pairs](https://github.com/dateo/testudo/blob/main/cmd/testudo/ha_cmd.go)
- `web`: [The readiness endpoint](https://github.com/dateo/testudo/blob/main/internal/web/web.go)

[^hacmd]: HA pairs
[^web]: The readiness endpoint
