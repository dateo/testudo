---
type: API Endpoint
title: "/api/v1/extdata/{key}/history"
description: "GET A source's updates, newest first, each with its result (applied, unchanged, held back, failed), counts and summary; and the version held back, if any. Kept 90 days."
resource: "testudo:api/api/v1/extdata/{key}/history"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T06:58:01Z }
---

# /api/v1/extdata/{key}/history

## GET

A source's updates, newest first, each with its result (applied, unchanged, held back, failed), counts and summary; and the version held back, if any. Kept 90 days

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |
| `limit` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | History |
| 400 |  |
| 404 |  |
