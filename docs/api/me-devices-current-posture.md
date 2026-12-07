---
type: API Endpoint
title: "/api/v1/me/devices/current/posture"
description: "POST Report the calling device's posture: its OS and version, screen lock, encrypted storage and management, signed by the device key over testudo-mobile-posture, the device id, the unix time and the SHA-256 (hex) of the report's exact bytes, one per line."
tags: [api, rest]
status: stable
timestamp: "2026-12-07T13:20:54Z"
resource: "testudo:api/api/v1/me/devices/current/posture"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-07T13:20:54Z }
---

# /api/v1/me/devices/current/posture

## POST

Report the calling device's posture: its OS and version, screen lock, encrypted storage and management, signed by the device key over testudo-mobile-posture, the device id, the unix time and the SHA-256 (hex) of the report's exact bytes, one per line. The node keeps the newest report per device, stamped with its own clock; access policies with a device step open only to devices whose report meets them

| Status | Meaning |
| --- | --- |
| 200 | The report as kept |
| 400 | Not a report. |
| 403 | Not a device token, a bad or reused signature, or a clock off by more than two minutes. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
