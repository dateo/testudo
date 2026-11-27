---
type: API Endpoint
title: "/api/v1/firmware-baselines/{id}"
description: "DELETE Delete a Firmware baseline; GET Read a Firmware baseline; PUT Replace a Firmware baseline."
resource: "testudo:api/api/v1/firmware-baselines/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/firmware-baselines/{id}

## DELETE

Delete a Firmware baseline

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 204 | Deleted |
| 404 |  |
| 409 |  |
| 428 |  |

## GET

Read a Firmware baseline

| Status | Meaning |
| --- | --- |
| 200 | Firmware baseline |
| 404 |  |

## PUT

Replace a Firmware baseline

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Firmware baseline |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
