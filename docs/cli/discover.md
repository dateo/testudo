---
type: CLI Command
title: "testudo discover"
description: "The command line, testudo discover: one-shot scan (ARP/ICMP/mDNS/LLDP/SNMP)."
tags: [cli, discover]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:cli/discover"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# testudo discover

| Form | What it does |
| --- | --- |
| `testudo discover [--active] [--lldp] [--snmp-community]` | one-shot scan (ARP/ICMP/mDNS/LLDP/SNMP) |

# Examples

```sh
testudo discover [--active] [--lldp] [--snmp-community]
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
