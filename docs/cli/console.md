---
type: CLI Command
title: "testudo console"
description: "The command line, testudo console: the appliance's setup screen: ports, Web UI address, admin password, break-glass account (root)."
tags: [cli, console]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:cli/console"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# testudo console

| Form | What it does |
| --- | --- |
| `testudo console [--port N]` | the appliance's setup screen: ports, Web UI address, admin password, break-glass account (root) |

# Examples

```sh
testudo console [--port N]
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
