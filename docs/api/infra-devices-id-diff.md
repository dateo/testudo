---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/diff"
description: "GET What changed between two snapshots: ?from= and ?to= (Unix seconds of snapshots; to empty is the newest), rows of setting, before and after."
resource: "testudo:api/api/v1/infra-devices/{id}/diff"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-devices/{id}/diff

## GET

What changed between two snapshots: ?from= and ?to= (Unix seconds of snapshots; to empty is the newest), rows of setting, before and after

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `from` | query | false | Unix seconds of a snapshot |
| `to` | query | false | Unix seconds of a snapshot |

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |
