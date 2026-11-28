---
type: API Endpoint
title: "/api/v1/dynamic-dns/presets"
description: "GET The providers that speak dyndns2 this node knows, with their update URLs (data: \u003cstorage\u003e/dynamic-dns-presets.json replaces the shipped list)."
resource: "testudo:api/api/v1/dynamic-dns/presets"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-28T10:48:27Z }
---

# /api/v1/dynamic-dns/presets

## GET

The providers that speak dyndns2 this node knows, with their update URLs (data: <storage>/dynamic-dns-presets.json replaces the shipped list)

| Status | Meaning |
| --- | --- |
| 200 | Presets |
