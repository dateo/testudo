---
type: API Endpoint
title: "/api/test/portal-preview"
description: "A route of the console (outside /api/v1): GET: needs a permission for everything (an administrator)."
tags: [api, console]
status: stable
timestamp: "2026-12-05T19:18:06Z"
resource: "testudo:console/api/test/portal-preview"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-05T19:18:06Z }
---

# /api/test/portal-preview

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | a permission for everything (an administrator) |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
