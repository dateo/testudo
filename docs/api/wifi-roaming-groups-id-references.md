---
type: API Endpoint
title: "/api/v1/wifi-roaming-groups/{id}/references"
description: "GET What this Wi-Fi roaming group uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses."
tags: [api, rest]
status: stable
timestamp: "2026-12-05T20:25:02Z"
resource: "testudo:api/api/v1/wifi-roaming-groups/{id}/references"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T20:25:02Z }
---

# /api/v1/wifi-roaming-groups/{id}/references

## GET

What this Wi-Fi roaming group uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses

| Status | Meaning |
| --- | --- |
| 200 | References |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
