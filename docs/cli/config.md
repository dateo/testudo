---
type: CLI Command
title: "testudo config"
description: "testudo config: the configuration model (read)."
resource: "testudo:cli/config"
sources:
  - id: usage
    resource: "https://github.com/noahzmr/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
