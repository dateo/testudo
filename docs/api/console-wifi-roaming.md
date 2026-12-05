---
type: API Endpoint
title: "/api/wifi/roaming"
description: "A route of the console (outside /api/v1): GET: needs view on interfaces."
tags: [api, console]
status: stable
timestamp: "2026-12-05T20:43:38Z"
resource: "testudo:console/api/wifi/roaming"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-05T20:43:38Z }
---

# /api/wifi/roaming

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | view on interfaces |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
