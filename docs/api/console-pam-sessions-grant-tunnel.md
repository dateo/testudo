---
type: API Endpoint
title: "/api/pam/sessions/{grant}/tunnel"
description: "A route of the console (outside /api/v1): GET: needs a signed-in session."
tags: [api, console]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:console/api/pam/sessions/{grant}/tunnel"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# /api/pam/sessions/{grant}/tunnel

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | a signed-in session |

# Citations

- `routes`: [internal/web/routeneeds.go](https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go)
