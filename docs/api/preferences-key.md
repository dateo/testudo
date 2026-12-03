---
type: API Endpoint
title: "/api/v1/preferences/{key}"
description: "DELETE Remove one of the caller's console preferences; GET One of the caller's console preferences; PUT Store one of the caller's console preferences (any JSON value, at most 16 KiB); it is not part of the model."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/preferences/{key}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/preferences/{key}

## DELETE

Remove one of the caller's console preferences

| Status | Meaning |
| --- | --- |
| 204 | Removed |

## GET

One of the caller's console preferences

| Status | Meaning |
| --- | --- |
| 200 | Value |
| 404 |  |

## PUT

Store one of the caller's console preferences (any JSON value, at most 16 KiB); it is not part of the model

| Status | Meaning |
| --- | --- |
| 204 | Stored |
| 400 |  |
| 413 | The value is larger than 16 KiB. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
