---
type: API Endpoint
title: "/api/v1/users/{id}/password"
description: "POST Set a local user's password (at least 10 characters); kept as a bcrypt hash in the replicated secret store."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/users/{id}/password"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/users/{id}/password

## POST

Set a local user's password (at least 10 characters); kept as a bcrypt hash in the replicated secret store

| Status | Meaning |
| --- | --- |
| 204 | Set |
| 422 | Refused; the message says why. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
