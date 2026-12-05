---
type: API Endpoint
title: "/api/tcpdump/download"
description: "A route of the console (outside /api/v1): GET: needs tcpdump.start on firewall or interfaces."
tags: [api, console]
status: stable
timestamp: "2026-12-05T19:35:29Z"
resource: "testudo:console/api/tcpdump/download"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-05T19:35:29Z }
---

# /api/tcpdump/download

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | tcpdump.start on firewall or interfaces |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
