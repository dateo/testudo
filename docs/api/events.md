---
type: API Endpoint
title: "/api/v1/events"
description: "GET Server-sent events: 'change' per committed record, 'apply' per apply outcome."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/events"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/events

## GET

Server-sent events: 'change' per committed record, 'apply' per apply outcome

| Status | Meaning |
| --- | --- |
| 200 | Event stream |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
