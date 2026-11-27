---
type: API Endpoint
title: "/api/v1/credentials/status"
description: "GET The last test of each credential, by credential id."
resource: "testudo:api/api/v1/credentials/status"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/credentials/status

## GET

The last test of each credential, by credential id

| Status | Meaning |
| --- | --- |
| 200 | Last tests |
