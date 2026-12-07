---
type: API Endpoint
title: "/api/v1/access-policies/try"
description: "POST Runs an access policy's workflow, saved or not, for one person against the live model: which step passes, is skipped by its guard, is left for the person or an approver, or fails; changes nothing and makes no grant."
tags: [api, rest]
status: stable
timestamp: "2026-12-07T13:08:12Z"
resource: "testudo:api/api/v1/access-policies/try"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-07T13:08:12Z }
---

# /api/v1/access-policies/try

## POST

Runs an access policy's workflow, saved or not, for one person against the live model: which step passes, is skipped by its guard, is left for the person or an approver, or fails; changes nothing and makes no grant

| Status | Meaning |
| --- | --- |
| 200 | Evaluation |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
