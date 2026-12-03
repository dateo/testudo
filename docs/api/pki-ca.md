---
type: API Endpoint
title: "/api/v1/pki/ca"
description: "GET The internal authority's certificate in PEM, for clients to trust."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/pki/ca"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/pki/ca

## GET

The internal authority's certificate in PEM, for clients to trust

| Status | Meaning |
| --- | --- |
| 200 | PEM certificate |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
