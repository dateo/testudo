---
type: API Endpoint
title: "/api/device/nmap-scan"
description: "A route of the console (outside /api/v1): any method: needs scan.start on discovery."
tags: [api, console]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:console/api/device/nmap-scan"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/device/nmap-scan

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | scan.start on discovery |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
