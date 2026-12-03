---
type: API Endpoint
title: "/api/v1/rule-impact"
description: "POST A filter rule as an editor holds it against the connections of the last 24 hours: how many it meets as saved, would still meet, would newly meet, and where the others would go; nothing is committed."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/rule-impact"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/rule-impact

## POST

A filter rule as an editor holds it against the connections of the last 24 hours: how many it meets as saved, would still meet, would newly meet, and where the others would go; nothing is committed

| Status | Meaning |
| --- | --- |
| 200 | Rule impact |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
