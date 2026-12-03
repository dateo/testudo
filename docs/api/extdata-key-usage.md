---
type: API Endpoint
title: "/api/v1/extdata/{key}/usage"
description: "GET The objects of the model that use a data object: intel aliases' selectors, rule locations, regions, DNS filtering and IPS categories, and for a source whatever uses its category; derived, never stored."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/extdata/{key}/usage"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/extdata/{key}/usage

## GET

The objects of the model that use a data object: intel aliases' selectors, rule locations, regions, DNS filtering and IPS categories, and for a source whatever uses its category; derived, never stored

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Used by |
| 400 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
