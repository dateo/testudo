---
type: API Endpoint
title: "/api/v1/credentials/{id}/test"
description: "POST Try a credential for every object that uses it, the way that object does; needs the right to change credentials."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/credentials/{id}/test"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/credentials/{id}/test

## POST

Try a credential for every object that uses it, the way that object does; needs the right to change credentials

| Status | Meaning |
| --- | --- |
| 200 | Results |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
