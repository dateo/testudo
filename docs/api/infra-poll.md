---
type: API Endpoint
title: "/api/v1/infra-poll"
description: "POST Poll every infrastructure discovery that applies to this node now, as a job."
resource: "testudo:api/api/v1/infra-poll"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-poll

## POST

Poll every infrastructure discovery that applies to this node now, as a job

| Status | Meaning |
| --- | --- |
| 202 | The job |
| 403 |  |
| 409 | A poll runs already, or no discovery is enabled. |
