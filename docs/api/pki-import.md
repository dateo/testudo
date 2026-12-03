---
type: API Endpoint
title: "/api/v1/pki/import"
description: "POST Store the private key of a certificate issued elsewhere, after checking that it belongs to the certificate; the key is never returned."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/pki/import"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/pki/import

## POST

Store the private key of a certificate issued elsewhere, after checking that it belongs to the certificate; the key is never returned

| Status | Meaning |
| --- | --- |
| 201 | Certificate fields |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
