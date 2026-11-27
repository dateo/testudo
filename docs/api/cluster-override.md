---
type: API Endpoint
title: "/api/v1/cluster/override"
description: "DELETE End the local override; returns its changes for review; POST Change what runs on this member only while it is cut off; break-glass administrators only; the model is not touched."
resource: "testudo:api/api/v1/cluster/override"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster/override

## DELETE

End the local override; returns its changes for review

| Status | Meaning |
| --- | --- |
| 200 | The override that was in force |
| 409 | No override is in force. |

## POST

Change what runs on this member only while it is cut off; break-glass administrators only; the model is not touched

| Status | Meaning |
| --- | --- |
| 200 | The override in force |
| 403 | Not a break-glass administrator. |
