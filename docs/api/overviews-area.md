---
type: API Endpoint
title: "/api/v1/overviews/{area}"
description: "GET One area's overview: its attention line, figures and panels, for the caller's view of the area."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/overviews/{area}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/overviews/{area}

## GET

One area's overview: its attention line, figures and panels, for the caller's view of the area

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `area` | path | true |  |
| `range` | query | false | 1h, 24h (default), 7d or 30d |
| `scope` | query | false | A site's ID; empty is this node's view |

| Status | Meaning |
| --- | --- |
| 200 | Overview |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | The caller may not view the area. |
| 404 | No such overview. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
