---
type: API Endpoint
title: "/api/v1/me/devices/pair"
description: "POST A pairing code for a phone, good once for five minutes, from a signed-in console session; uri is what the console shows as a QR code (server, code, and the SHA-256 pins of the console's certificate chain)."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/me/devices/pair"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/me/devices/pair

## POST

A pairing code for a phone, good once for five minutes, from a signed-in console session; uri is what the console shows as a QR code (server, code, and the SHA-256 pins of the console's certificate chain)

| Status | Meaning |
| --- | --- |
| 201 | Pairing code |
| 401 | No console session (text/plain). |
| 409 | No user object for the caller, not a person's session, or the console does not serve HTTPS (text/plain: a route of the console, not of the app). |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
