---
type: Component
title: "internal/telemetry"
description: "Package telemetry delivers per-flow TCP quality (RTT, retransmits, cwnd) and drop-reason / frag-needed signals that userspace can't cheaply derive from /proc/net/snmp aggregates."
resource: "testudo:go/internal/telemetry"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/telemetry/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/telemetry

## Responsibility

Package telemetry delivers per-flow TCP quality (RTT, retransmits, cwnd) and drop-reason / frag-needed signals that userspace can't cheaply derive from /proc/net/snmp aggregates.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/telemetry` |
| Files | 3 |

## Used by

- [internal/collectors](collectors.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [iproute2-and-netlink](../../technologies/daemons/iproute2-and-netlink.md)

[^package]: The package in the repository
