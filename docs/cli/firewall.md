---
type: CLI Command
title: "testudo firewall"
description: "The command line, testudo firewall: the model's rules, counters, whether the kernel holds them."
resource: "testudo:cli/firewall"
sources:
  - id: usage
    resource: "https://github.com/noahzmr/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-11-27T06:24:59Z }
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
