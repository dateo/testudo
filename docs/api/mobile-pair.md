---
type: API Endpoint
title: "/api/v1/mobile/pair"
description: "POST A phone claims a pairing code with the public half of its device key (EC P-256, base64 of the SubjectPublicKeyInfo); no session needed, attempts are rate-limited."
tags: [api, rest]
status: stable
timestamp: "2026-12-21T09:40:53Z"
resource: "testudo:api/api/v1/mobile/pair"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-21T09:40:53Z }
---

# /api/v1/mobile/pair

## POST

A phone claims a pairing code with the public half of its device key (EC P-256, base64 of the SubjectPublicKeyInfo); no session needed, attempts are rate-limited. The code is the first key's: a retry with the same key within the code's five minutes gets the same device (and counts as no failed attempt), another key gets 404. A code from signing in in the app needs the verifier of its PKCE challenge; a failed apply leaves the code usable

| Status | Meaning |
| --- | --- |
| 201 | Paired, or paired before with this key |
| 400 | Not a P-256 public key. |
| 404 | No such code, it ran out, or another key claimed it. |
| 409 | This key claimed the code and its device is still being applied; try again. |
| 422 | The device could not be added to the model; the code stays usable. |
| 429 | Too many attempts from this address. |
| 503 | The configuration model is not running. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
