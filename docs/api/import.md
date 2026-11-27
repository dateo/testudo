---
type: API Endpoint
title: "/api/v1/import"
description: "POST Replace the model with a snapshot as one transaction; dry_run=1 only reports the diff."
resource: "testudo:api/api/v1/import"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/import

## POST

Replace the model with a snapshot as one transaction; dry_run=1 only reports the diff

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `dry_run` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | The change is live and waits for confirmation until the deadline. |
| 409 |  |
| 422 |  |
| 423 |  |
| 502 |  |
