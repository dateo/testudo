---
type: API Endpoint
title: "/api/v1/search"
description: "GET Objects for the console's picker and palette: names, descriptions and identifying values; an address finds the networks around it, a network the objects in it; a typed literal comes back in canonical form."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/search"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/search

## GET

Objects for the console's picker and palette: names, descriptions and identifying values; an address finds the networks around it, a network the objects in it; a typed literal comes back in canonical form

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `q` | query | false |  |
| `sources` | query | true | Kinds or plurals, comma-separated |
| `limit` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | One group per readable source with its best matches and how many matched |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
