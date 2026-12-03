---
type: Runbook
title: "Lost quorum"
description: "Most voters of the cluster are destroyed or gone for good: recover the surviving node as a cluster of one and join the others again."
status: draft
tags: [runbook, cluster, raft]
sources:
  - id: clustercmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/cluster_cmd.go"
    title: "testudo cluster recover"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Lost quorum

## Symptom

`testudo_cluster_quorum == 0`; the API answers 503 to changes; the
members that are gone will not come back.

## Steps

On the surviving member:

```sh
systemctl stop testudo
testudo cluster recover --unsafe --cluster-raft <addr>
systemctl start testudo
```

Then join the other members again, after wiping their storage, with
fresh tokens.[^clustercmd]

## What is lost

Whatever the lost members agreed on and this one never received is gone.
If the whole cluster is lost, start from a backup: see [Back up and restore](../backup-and-restore.md).

# Citations

- `clustercmd`: [testudo cluster recover](https://github.com/dateo/testudo/blob/main/cmd/testudo/cluster_cmd.go)

[^clustercmd]: testudo cluster recover
