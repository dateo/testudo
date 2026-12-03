---
type: API Endpoint
title: "/api/v1/cluster/token"
description: "POST Issue a join token: good once, for a limited time."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/cluster/token"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/cluster/token

## POST

Issue a join token: good once, for a limited time

| Status | Meaning |
| --- | --- |
| 201 | Token |
| 409 | Refused. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
