---
type: API Endpoint
title: "/api/v1/system/updates/rollback"
description: "A route of the console (outside /api/v1): POST: needs update on system."
tags: [api, console]
status: stable
timestamp: "2026-12-12T17:36:45Z"
resource: "testudo:console/api/v1/system/updates/rollback"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-12T17:36:45Z }
---

# /api/v1/system/updates/rollback

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| POST | update on system |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
