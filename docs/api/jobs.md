---
type: API Endpoint
title: "/api/v1/jobs"
description: "GET The node's long tasks the caller may see (their own, and those of areas they read), newest first; ?kind=, ?state=, ?mine=1, ?since=24h."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/jobs"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/jobs

## GET

The node's long tasks the caller may see (their own, and those of areas they read), newest first; ?kind=, ?state=, ?mine=1, ?since=24h

| Status | Meaning |
| --- | --- |
| 200 | Jobs |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
