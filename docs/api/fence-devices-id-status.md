---
type: API Endpoint
title: "/api/v1/fence-devices/{id}/status"
description: "GET Ask a fence device for its node's power state, which checks its address and credentials."
resource: "testudo:api/api/v1/fence-devices/{id}/status"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/fence-devices/{id}/status

## GET

Ask a fence device for its node's power state, which checks its address and credentials

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Power state |
| 502 | The device did not answer; the message says why. |
