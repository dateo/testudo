---
type: API Endpoint
title: "/api/v1/apply/rollback"
description: "POST Take the pending change back now."
tags: [api, rest]
status: stable
timestamp: "2026-12-05T19:35:29Z"
resource: "testudo:api/api/v1/apply/rollback"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T19:35:29Z }
---

# /api/v1/apply/rollback

## POST

Take the pending change back now

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `If-Match` | header | false | The index of the change meant, as Testudo-Pending returned it ("41" or 41); without it, whatever change is waiting |

| Status | Meaning |
| --- | --- |
| 204 | Done |
| 400 | If-Match is not a change's index. |
| 409 | Nothing is waiting for confirmation (error nothing_pending), or another change than the one If-Match names (error conflict, with the change that is waiting in pending). |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
