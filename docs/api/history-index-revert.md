---
type: API Endpoint
title: "/api/v1/history/{index}/revert"
description: "POST Undo one record through the normal apply path."
resource: "testudo:api/api/v1/history/{index}/revert"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/history/{index}/revert

## POST

Undo one record through the normal apply path

| Status | Meaning |
| --- | --- |
| 200 | The change is live and waits for confirmation until the deadline. |
| 409 |  |
| 422 |  |
| 423 |  |
| 502 |  |
