---
type: API Endpoint
title: "/api/v1/pki/issue"
description: "POST Issue a certificate from the internal authority; the key stays in the node's secret store and the answer holds the fields of a certificate object."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/pki/issue"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/pki/issue

## POST

Issue a certificate from the internal authority; the key stays in the node's secret store and the answer holds the fields of a certificate object

| Status | Meaning |
| --- | --- |
| 201 | Certificate fields |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
