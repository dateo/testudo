---
type: API Endpoint
title: "/api/v1/nac/sessions/{mac}/disconnect"
description: "POST Asks the switch or access point to end the endpoint's session, audited; the answer is the switch's."
resource: "testudo:api/api/v1/nac/sessions/{mac}/disconnect"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac/sessions/{mac}/disconnect

## POST

Asks the switch or access point to end the endpoint's session, audited; the answer is the switch's

| Status | Meaning |
| --- | --- |
| 200 | Result |
| 404 |  |
| 409 |  |
