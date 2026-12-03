---
type: API Endpoint
title: "/api/v1/logs"
description: "GET Log records of one category, newest first: ?limit= (200) and ?cursor= from the answer's next for the page after."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/logs"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/logs

## GET

Log records of one category, newest first: ?limit= (200) and ?cursor= from the answer's next for the page after

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `category` | query | false |  |
| `q` | query | false | The table's terms: field:value, -field:value, a,b, networks, port ranges, free text |
| `from` | query | false | Unix milliseconds |
| `to` | query | false | Unix milliseconds |
| `range` | query | false | A duration back from now, such as 24h |

| Status | Meaning |
| --- | --- |
| 200 | Records |
| 400 |  |
| 403 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
