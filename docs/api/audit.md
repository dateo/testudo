---
type: API Endpoint
title: "/api/v1/audit"
description: "GET The newest audit rows: logins, configuration changes, applies, rollbacks and privileged operations."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/audit"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/audit

## GET

The newest audit rows: logins, configuration changes, applies, rollbacks and privileged operations. Query: limit, op (prefix)

| Status | Meaning |
| --- | --- |
| 200 | Rows |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
