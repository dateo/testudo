---
type: API Endpoint
title: "/api/v1/nac/sessions/{mac}/disconnect"
description: "POST Asks the switch or access point to end the endpoint's session, audited; the answer is the switch's."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/nac/sessions/{mac}/disconnect"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/nac/sessions/{mac}/disconnect

## POST

Asks the switch or access point to end the endpoint's session, audited; the answer is the switch's

| Status | Meaning |
| --- | --- |
| 200 | Result |
| 404 |  |
| 409 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
