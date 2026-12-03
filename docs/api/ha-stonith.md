---
type: API Endpoint
title: "/api/v1/ha/stonith"
description: "POST Power this node's HA partner off through its fence device when it does not answer; keepalived asks when the node takes over."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/ha/stonith"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/ha/stonith

## POST

Power this node's HA partner off through its fence device when it does not answer; keepalived asks when the node takes over

| Status | Meaning |
| --- | --- |
| 200 | What was done |
| 502 | The fence device failed; the message says why. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
