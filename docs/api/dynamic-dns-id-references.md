---
type: API Endpoint
title: "/api/v1/dynamic-dns/{id}/references"
description: "GET What this Dynamic DNS uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses."
resource: "testudo:api/api/v1/dynamic-dns/{id}/references"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-28T10:48:27Z }
---

# /api/v1/dynamic-dns/{id}/references

## GET

What this Dynamic DNS uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses

| Status | Meaning |
| --- | --- |
| 200 | References |
