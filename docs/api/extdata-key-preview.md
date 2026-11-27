---
type: API Endpoint
title: "/api/v1/extdata/{key}/preview"
description: "GET What the PreviewCard shows of a data object: contents, freshness, today's matches, what uses it (what the caller may read) and the one warning that matters; cached for a minute."
resource: "testudo:api/api/v1/extdata/{key}/preview"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T07:18:06Z }
---

# /api/v1/extdata/{key}/preview

## GET

What the PreviewCard shows of a data object: contents, freshness, today's matches, what uses it (what the caller may read) and the one warning that matters; cached for a minute

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | The card |
| 400 |  |
| 404 |  |
