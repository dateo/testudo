---
type: API Endpoint
title: "/api/v1/flows/sites"
description: "GET Connections seen at more than one member, with where, over which tunnel and path; query all=1 adds the rest."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/flows/sites"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/flows/sites

## GET

Connections seen at more than one member, with where, over which tunnel and path; query all=1 adds the rest

| Status | Meaning |
| --- | --- |
| 200 | Correlated connections |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
