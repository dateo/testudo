---
type: API Endpoint
title: "/api/v1/jobs/{id}"
description: "DELETE Stop a running job; the one who started it, or a writer of its area; GET One job: state, progress, result or error."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/jobs/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/jobs/{id}

## DELETE

Stop a running job; the one who started it, or a writer of its area

| Status | Meaning |
| --- | --- |
| 200 | The stopped job |
| 403 |  |
| 404 |  |
| 409 | The job has ended, or cannot be stopped halfway. |

## GET

One job: state, progress, result or error

| Status | Meaning |
| --- | --- |
| 200 | Job |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
