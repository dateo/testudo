---
type: API Endpoint
title: "/api/v1/me/access/grants/{id}/decision"
description: "POST Approve or deny a pending grant from a paired phone: signature is base64 of the ASN.1 ECDSA signature (SHA-256) with the device key over \"testudo-mobile-decision\\n\u003cdevice_id\u003e\\n\u003cgrant_id\u003e\\n\u003cdecision\u003e\\n\u003ctime\u003e\", time in Unix seconds within two minutes of the server's clock; each signature is taken once."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T10:39:55Z"
resource: "testudo:api/api/v1/me/access/grants/{id}/decision"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:39:55Z }
---

# /api/v1/me/access/grants/{id}/decision

## POST

Approve or deny a pending grant from a paired phone: signature is base64 of the ASN.1 ECDSA signature (SHA-256) with the device key over "testudo-mobile-decision\n<device_id>\n<grant_id>\n<decision>\n<time>", time in Unix seconds within two minutes of the server's clock; each signature is taken once. The access log names the device

| Status | Meaning |
| --- | --- |
| 200 | The grant |
| 400 | Decision is not approve or deny. |
| 403 | Not a device token, not an approver, the caller's own request, the clock is off, or a bad or used signature. |
| 404 |  |
| 409 | The request is no longer pending. |
| 503 | Privileged access is not running on this node. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
