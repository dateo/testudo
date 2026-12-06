---
type: API Endpoint
title: "/api/v1/mobile/token"
description: "POST A device token for fifteen minutes: signature is base64 of the ASN.1 ECDSA signature (SHA-256) with the device key over \"testudo-mobile-token\\n\u003cdevice_id\u003e\\n\u003ctime\u003e\", time in Unix seconds within two minutes of the server's clock; each signature is taken once."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T10:19:25Z"
resource: "testudo:api/api/v1/mobile/token"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:19:25Z }
---

# /api/v1/mobile/token

## POST

A device token for fifteen minutes: signature is base64 of the ASN.1 ECDSA signature (SHA-256) with the device key over "testudo-mobile-token\n<device_id>\n<time>", time in Unix seconds within two minutes of the server's clock; each signature is taken once

| Status | Meaning |
| --- | --- |
| 200 | Token |
| 401 | Unknown or disabled device, bad or used signature, clock off, or the user may no longer sign in. |
| 429 | Too many attempts from this address. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
