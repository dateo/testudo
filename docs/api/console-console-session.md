---
type: API Endpoint
title: "/console/session"
description: "A route of the console (outside /api/v1): GET: needs a signed-in session."
tags: [api, console]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:console/console/session"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# /console/session

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | a signed-in session |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
