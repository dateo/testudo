---
type: API Endpoint
title: "/api/v1/nac/certificates/{serial}/revoke"
description: "POST Revokes a certificate of Testudo's network access authority: refused at once during the handshake, and in the authority's CRL. Audited."
resource: "testudo:api/api/v1/nac/certificates/{serial}/revoke"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac/certificates/{serial}/revoke

## POST

Revokes a certificate of Testudo's network access authority: refused at once during the handshake, and in the authority's CRL. Audited

| Status | Meaning |
| --- | --- |
| 204 | Revoked |
| 422 |  |
