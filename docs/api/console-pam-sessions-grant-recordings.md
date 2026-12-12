---
type: API Endpoint
title: "/api/pam/sessions/{grant}/recordings"
description: "A route of the console (outside /api/v1): GET: needs view on access."
tags: [api, console]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:console/api/pam/sessions/{grant}/recordings"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# /api/pam/sessions/{grant}/recordings

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | view on access |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
