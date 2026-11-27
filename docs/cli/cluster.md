---
type: CLI Command
title: "testudo cluster"
description: "The command line, testudo cluster: lost quorum: make this member a cluster of one (daemon stopped)."
resource: "testudo:cli/cluster"
sources:
  - id: usage
    resource: "https://github.com/noahzmr/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-11-27T06:24:59Z }
---

# testudo cluster

| Form | What it does |
| --- | --- |
| `testudo cluster recover --unsafe --cluster-raft ADDR` | lost quorum: make this member a cluster of one (daemon stopped) |

# Examples

```sh
testudo cluster recover --unsafe --cluster-raft ADDR
```
