---
type: API Endpoint
title: "/api/v1/overviews"
description: "GET The overviews the caller may open (the same check as each overview's own route)."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/overviews"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/overviews

## GET

The overviews the caller may open (the same check as each overview's own route)

| Status | Meaning |
| --- | --- |
| 200 | Overviews |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
