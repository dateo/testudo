---
type: CLI Command
title: "testudo firewall"
description: "The command line, testudo firewall: the model's rules, counters, whether the kernel holds them."
tags: [cli, firewall]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:cli/firewall"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# testudo firewall

| Form | What it does |
| --- | --- |
| `testudo firewall status` | the model's rules, counters, whether the kernel holds them |
| `testudo firewall rules` | the ruleset as nft loads it |

# Examples

```sh
testudo firewall status
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
