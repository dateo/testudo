---
type: API Endpoint
title: "/api/v1/mobile/pair"
description: "POST A phone claims a pairing code with the public half of its device key (EC P-256, base64 of the SubjectPublicKeyInfo); no session needed, attempts are rate-limited."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T10:19:25Z"
resource: "testudo:api/api/v1/mobile/pair"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:19:25Z }
---

# /api/v1/mobile/pair

## POST

A phone claims a pairing code with the public half of its device key (EC P-256, base64 of the SubjectPublicKeyInfo); no session needed, attempts are rate-limited

| Status | Meaning |
| --- | --- |
| 201 | Paired |
| 400 | Not a P-256 public key. |
| 404 | No such code, or it was used or ran out. |
| 429 | Too many attempts from this address. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
