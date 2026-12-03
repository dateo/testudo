---
type: Component
title: "internal/telemetry"
description: "Package telemetry delivers per-flow TCP quality (RTT, retransmits, cwnd) and drop-reason / frag-needed signals that userspace can't cheaply derive from /proc/net/snmp aggregates."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/telemetry"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/telemetry/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/telemetry

## Responsibility

Package telemetry delivers per-flow TCP quality (RTT, retransmits, cwnd) and drop-reason / frag-needed signals that userspace can't cheaply derive from /proc/net/snmp aggregates.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/telemetry` |
| Files | 3 |

## Used by

- [internal/collectors](collectors.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [iproute2-and-netlink](../../technologies/daemons/iproute2-and-netlink.md)

# Citations

- `package`: [internal/telemetry/](https://github.com/dateo/testudo/blob/main/internal/telemetry/)

[^package]: The package in the repository
