---
type: CLI Command
title: "testudo config"
description: "The command line, testudo config: the configuration model (read)."
tags: [cli, config]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:cli/config"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# testudo config

| Form | What it does |
| --- | --- |
| `testudo config status \| history [-n N] \| export` | the configuration model (read) |
| `testudo config import-legacy [--apply]` | translate firewall.json, users and tunnels into the model |
| `testudo config compact [--keep N]` | fold old history into a snapshot |

# Examples

```sh
testudo config status
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
