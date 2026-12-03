---
type: API Endpoint
title: "/api/v1/extdata"
description: "GET The catalogue of external data: every threat list, service range, reference source, operator list, IPS rule source, region and category, with what its store says of it."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/extdata"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/extdata

## GET

The catalogue of external data: every threat list, service range, reference source, operator list, IPS rule source, region and category, with what its store says of it

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `kind` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Catalogue |
| 400 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
