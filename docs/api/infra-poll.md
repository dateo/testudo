---
type: API Endpoint
title: "/api/v1/infra-poll"
description: "POST Poll every infrastructure discovery that applies to this node now, as a job."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-poll"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-poll

## POST

Poll every infrastructure discovery that applies to this node now, as a job

| Status | Meaning |
| --- | --- |
| 202 | The job |
| 403 |  |
| 409 | A poll runs already, or no discovery is enabled. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
