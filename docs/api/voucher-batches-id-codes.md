---
type: API Endpoint
title: "/api/v1/voucher-batches/{id}/codes"
description: "GET A voucher batch's codes with their first use, for printing; needs access:write."
resource: "testudo:api/api/v1/voucher-batches/{id}/codes"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
