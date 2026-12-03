---
type: API Endpoint
title: "/api/v1/voucher-batches/{id}/codes"
description: "GET A voucher batch's codes with their first use, for printing; needs access:write."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/voucher-batches/{id}/codes"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/voucher-batches/{id}/codes

## GET

A voucher batch's codes with their first use, for printing; needs access:write

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Codes |
| 409 | Not available; the message says why. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
