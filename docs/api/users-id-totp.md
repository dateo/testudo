---
type: API Endpoint
title: "/api/v1/users/{id}/totp"
description: "DELETE Remove a local user's second factor; POST Give a local user a new second factor; the otpauth URI is returned once."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/users/{id}/totp"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/users/{id}/totp

## DELETE

Remove a local user's second factor

| Status | Meaning |
| --- | --- |
| 204 | Removed |

## POST

Give a local user a new second factor; the otpauth URI is returned once

| Status | Meaning |
| --- | --- |
| 201 | Enrolled |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
