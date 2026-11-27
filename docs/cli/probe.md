---
type: CLI Command
title: "testudo probe"
description: "The command line, testudo probe: one-shot probe (icmp/tcp/udp/dns/throughput/traceroute)."
resource: "testudo:cli/probe"
sources:
  - id: usage
    resource: "https://github.com/noahzmr/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-11-27T06:24:59Z }
---

# testudo probe

| Form | What it does |
| --- | --- |
| `testudo probe <kind> <target> [port]` | one-shot probe (icmp/tcp/udp/dns/throughput/traceroute) |

# Examples

```sh
testudo probe <kind> <target> [port]
```
