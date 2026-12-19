---
type: CLI Command
title: "testudo cluster"
description: "The command line, testudo cluster: lost quorum: make this member a cluster of one (daemon stopped)."
tags: [cli, cluster]
status: stable
timestamp: "2026-12-19T10:31:38Z"
resource: "testudo:cli/cluster"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-19T10:31:38Z }
---

# testudo cluster

| Form | What it does |
| --- | --- |
| `testudo cluster recover --unsafe --cluster-raft ADDR` | lost quorum: make this member a cluster of one (daemon stopped) |
| `testudo cluster move-sign-ins --yes` | on the leader: move sign-ins to it without older members |

# Examples

```sh
testudo cluster recover --unsafe --cluster-raft ADDR
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
