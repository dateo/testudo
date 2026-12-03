---
type: API Endpoint
title: "/api/v1/credentials/{id}/value"
description: "PUT Write a credential's value to the node's secret store; the credential records that it is set, when and by whom."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/credentials/{id}/value"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/credentials/{id}/value

## PUT

Write a credential's value to the node's secret store; the credential records that it is set, when and by whom. The value is never sent back by any interface

| Status | Meaning |
| --- | --- |
| 200 | The credential |
| 404 |  |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
