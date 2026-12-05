---
type: API Endpoint
title: "/api/v1/device-certificates/{id}/effective"
description: "GET The Device certificate as one site or node sees it, with the origin of every overridden field."
tags: [api, rest]
status: stable
timestamp: "2026-12-05T17:13:37Z"
resource: "testudo:api/api/v1/device-certificates/{id}/effective"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T17:13:37Z }
---

# /api/v1/device-certificates/{id}/effective

## GET

The Device certificate as one site or node sees it, with the origin of every overridden field

| Status | Meaning |
| --- | --- |
| 200 | Effective object |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
