---
type: API Endpoint
title: "/api/v1/extdata/{key}/history/{update}"
description: "GET One update of a source with the entries it added and removed (lists, up to 20,000) or its per-country and per-AS summary and moves (reference sources)."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/extdata/{key}/history/{update}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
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

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
