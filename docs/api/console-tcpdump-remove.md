---
type: API Endpoint
title: "/api/tcpdump/remove"
description: "A route of the console (outside /api/v1): any method: needs tcpdump.start on firewall or interfaces."
tags: [api, console]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:console/api/tcpdump/remove"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/tcpdump/remove

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | tcpdump.start on firewall or interfaces |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
