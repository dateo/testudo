---
type: API Endpoint
title: "/api/v1/extdata/{key}/history/{update}"
description: "GET One update of a source with the entries it added and removed (lists, up to 20,000) or its per-country and per-AS summary and moves (reference sources)."
resource: "testudo:api/api/v1/extdata/{key}/history/{update}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T06:58:01Z }
---

# /api/v1/extdata/{key}/history/{update}

## GET

One update of a source with the entries it added and removed (lists, up to 20,000) or its per-country and per-AS summary and moves (reference sources)

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |
| `update` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | The update |
| 400 |  |
| 404 |  |
