---
type: API Endpoint
title: "/api/v1/anomalies/{id}/{action}"
description: "A route of the console (outside /api/v1): POST: needs diagnose on interfaces or firewall or routing."
tags: [api, console]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:console/api/v1/anomalies/{id}/{action}"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/anomalies/{id}/{action}

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| POST | diagnose on interfaces or firewall or routing |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
