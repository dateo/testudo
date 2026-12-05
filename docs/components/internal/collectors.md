---
type: Component
title: "internal/collectors"
description: "Package collectors gathers telemetry from the network stack and publishes it as events on the bus."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-05T15:42:14Z"
resource: "testudo:go/internal/collectors"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/collectors/"
generated: { by: process:docgen, at: 2026-12-05T15:42:14Z }
---

# internal/collectors

## Responsibility

Package collectors gathers telemetry from the network stack and publishes it as events on the bus.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/collectors` |
| Files | 19 |

## Uses

- [internal/config](config.md)
- [internal/discovery](discovery.md)
- [internal/events](events.md)
- [internal/flows](flows.md)
- [internal/netops](netops.md)
- [internal/probes](probes.md)
- [internal/telemetry](telemetry.md)

## Used by

- [internal/engine](engine.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [iproute2-and-netlink](../../technologies/daemons/iproute2-and-netlink.md)
- [wireless](../../technologies/daemons/wireless.md)

# Citations

- `package`: [internal/collectors/](https://github.com/dateo/testudo/blob/main/internal/collectors/)

[^package]: The package in the repository
