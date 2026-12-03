---
type: API Endpoint
title: "/api/v1/dynamic-dns/presets"
description: "GET The providers that speak dyndns2 this node knows, with their update URLs (data: \u003cstorage\u003e/dynamic-dns-presets.json replaces the shipped list)."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/dynamic-dns/presets"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/dynamic-dns/presets

## GET

The providers that speak dyndns2 this node knows, with their update URLs (data: <storage>/dynamic-dns-presets.json replaces the shipped list)

| Status | Meaning |
| --- | --- |
| 200 | Presets |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
