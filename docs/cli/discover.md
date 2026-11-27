---
type: CLI Command
title: "testudo discover"
description: "The command line, testudo discover: one-shot scan (ARP/ICMP/mDNS/LLDP/SNMP)."
resource: "testudo:cli/discover"
sources:
  - id: usage
    resource: "https://github.com/noahzmr/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-11-27T06:24:59Z }
---

# testudo discover

| Form | What it does |
| --- | --- |
| `testudo discover [--active] [--lldp] [--snmp-community]` | one-shot scan (ARP/ICMP/mDNS/LLDP/SNMP) |

# Examples

```sh
testudo discover [--active] [--lldp] [--snmp-community]
```
