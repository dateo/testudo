---
type: API Endpoint
title: "/api/v1/mdm-connections/{id}/effective"
description: "GET The MDM connection as one site or node sees it, with the origin of every overridden field."
tags: [api, rest]
status: stable
timestamp: "2026-12-07T14:36:25Z"
resource: "testudo:api/api/v1/mdm-connections/{id}/effective"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-07T14:36:25Z }
---

# /api/v1/mdm-connections/{id}/effective

## GET

The MDM connection as one site or node sees it, with the origin of every overridden field

| Status | Meaning |
| --- | --- |
| 200 | Effective object |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
