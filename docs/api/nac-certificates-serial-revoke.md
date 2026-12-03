---
type: API Endpoint
title: "/api/v1/nac/certificates/{serial}/revoke"
description: "POST Revokes a certificate of Testudo's network access authority: refused at once during the handshake, and in the authority's CRL."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/nac/certificates/{serial}/revoke"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/nac/certificates/{serial}/revoke

## POST

Revokes a certificate of Testudo's network access authority: refused at once during the handshake, and in the authority's CRL. Audited

| Status | Meaning |
| --- | --- |
| 204 | Revoked |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
