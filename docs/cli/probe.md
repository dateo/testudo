---
type: CLI Command
title: "testudo probe"
description: "The command line, testudo probe: one-shot probe (icmp/tcp/udp/dns/throughput/traceroute)."
tags: [cli, probe]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:cli/probe"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# testudo probe

| Form | What it does |
| --- | --- |
| `testudo probe <kind> <target> [port]` | one-shot probe (icmp/tcp/udp/dns/throughput/traceroute) |

# Examples

```sh
testudo probe <kind> <target> [port]
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
