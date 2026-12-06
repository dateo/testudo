---
type: API Endpoint
title: "/api/v1/me"
description: "GET The caller: name, source, permissions, whether they may request and approve access, their paired phones, the device of the token and their own grants."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T10:19:25Z"
resource: "testudo:api/api/v1/me"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:19:25Z }
---

# /api/v1/me

## GET

The caller: name, source, permissions, whether they may request and approve access, their paired phones, the device of the token and their own grants

| Status | Meaning |
| --- | --- |
| 200 | The caller |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
