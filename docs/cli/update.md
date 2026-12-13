---
type: CLI Command
title: "testudo update"
description: "The command line, testudo update: this node's updates (signed releases, a backup first)."
tags: [cli, update]
status: stable
timestamp: "2026-12-12T17:36:45Z"
resource: "testudo:cli/update"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-12T17:36:45Z }
---

# testudo update

| Form | What it does |
| --- | --- |
| `testudo update status\|check\|apply\|reboot\|rollback` | this node's updates (signed releases, a backup first) |
| `testudo update keygen\|sign\|index` | release side: keys, signatures, channel indexes |

# Examples

```sh
testudo update status|check|apply|reboot|rollback
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
