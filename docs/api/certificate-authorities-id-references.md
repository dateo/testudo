---
type: API Endpoint
title: "/api/v1/certificate-authorities/{id}/references"
description: "GET What this Certificate authority uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/certificate-authorities/{id}/references"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/certificate-authorities/{id}/references

## GET

What this Certificate authority uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses

| Status | Meaning |
| --- | --- |
| 200 | References |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
