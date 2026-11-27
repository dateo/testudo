---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/config"
description: "GET A configuration snapshot as the device reported it: ?at= (Unix seconds) or the newest."
resource: "testudo:api/api/v1/infra-devices/{id}/config"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-devices/{id}/config

## GET

A configuration snapshot as the device reported it: ?at= (Unix seconds) or the newest

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `at` | query | false | Unix seconds of a snapshot |

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |
