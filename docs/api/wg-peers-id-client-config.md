---
type: API Endpoint
title: "/api/v1/wg-peers/{id}/client-config"
description: "GET A peer's client configuration, with placeholders where its two secrets go."
resource: "testudo:api/api/v1/wg-peers/{id}/client-config"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/wg-peers/{id}/client-config

## GET

A peer's client configuration, with placeholders where its two secrets go

| Status | Meaning |
| --- | --- |
| 200 | Configuration |
| 404 |  |
