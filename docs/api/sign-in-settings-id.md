---
type: API Endpoint
title: "/api/v1/sign-in-settings/{id}"
description: "DELETE Delete a Sign-in settings; GET Read a Sign-in settings; PUT Replace a Sign-in settings."
resource: "testudo:api/api/v1/sign-in-settings/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T14:05:12Z }
---

# /api/v1/sign-in-settings/{id}

## DELETE

Delete a Sign-in settings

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

Read a Sign-in settings

| Status | Meaning |
| --- | --- |
| 200 | Sign-in settings |
| 404 |  |

## PUT

Replace a Sign-in settings

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Sign-in settings |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
