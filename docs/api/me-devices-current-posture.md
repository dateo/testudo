---
type: API Endpoint
title: "/api/v1/me/devices/current/posture"
description: "POST Report the calling device's posture: its OS and version, screen lock, encrypted storage and management, signed by the device key over testudo-mobile-posture, the device id, the unix time, os, os_version, screen_lock, disk_encrypted, managed (true or false) and app_version (empty when not sent), one per line, then mdm_serial on a line of its own when sent."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/me/devices/current/posture"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/me/devices/current/posture

## POST

Report the calling device's posture: its OS and version, screen lock, encrypted storage and management, signed by the device key over testudo-mobile-posture, the device id, the unix time, os, os_version, screen_lock, disk_encrypted, managed (true or false) and app_version (empty when not sent), one per line, then mdm_serial on a line of its own when sent. The node keeps the newest report per device, stamped with its own clock; access policies with a device step open only to devices whose report meets them. A report with mdm_serial (the serial number an MDM pushed to the app as testudo.mdm_serial) lets the node look the device up in its MDM connections (ADR 0044)

| Status | Meaning |
| --- | --- |
| 200 | The report as kept |
| 400 | Not a report. |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not a device token, a bad or reused signature, or a clock off by more than two minutes. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
