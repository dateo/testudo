---
type: API Endpoint
title: "/api/v1/logs/stats"
description: "GET What each category of the log store holds on this node: days, bytes, records written, dropped and waiting."
resource: "testudo:api/api/v1/logs/stats"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/logs/stats

## GET

What each category of the log store holds on this node: days, bytes, records written, dropped and waiting

| Status | Meaning |
| --- | --- |
| 200 | Stats |
