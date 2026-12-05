---
type: API Endpoint
title: "/api/v1/wifi-networks/{id}/apple-profile"
description: "GET An Enterprise Wi-Fi network's configuration profile for Apple devices: EAP-TTLS with PAP inside and the RADIUS server's names and authority; it holds no secret."
tags: [api, rest]
status: stable
timestamp: "2026-12-05T17:13:37Z"
resource: "testudo:api/api/v1/wifi-networks/{id}/apple-profile"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T17:13:37Z }
---

# /api/v1/wifi-networks/{id}/apple-profile

## GET

An Enterprise Wi-Fi network's configuration profile for Apple devices: EAP-TTLS with PAP inside and the RADIUS server's names and authority; it holds no secret

| Status | Meaning |
| --- | --- |
| 200 | Configuration profile |
| 404 |  |
| 409 |  |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
