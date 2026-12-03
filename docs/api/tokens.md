---
type: API Endpoint
title: "/api/v1/tokens"
description: "POST Create an API token for the caller with some of the caller's own permissions; the token is returned this one time."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/tokens"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/tokens

## POST

Create an API token for the caller with some of the caller's own permissions; the token is returned this one time

| Status | Meaning |
| --- | --- |
| 201 | Token |
| 403 | The token would carry a permission the caller does not hold. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
