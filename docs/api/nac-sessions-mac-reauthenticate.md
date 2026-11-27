---
type: API Endpoint
title: "/api/v1/nac/sessions/{mac}/reauthenticate"
description: "POST Asks the switch or access point to authenticate the endpoint's session again (a change of authorization, sent from the active node), audited; the answer is the switch's (acknowledged or refused)."
resource: "testudo:api/api/v1/nac/sessions/{mac}/reauthenticate"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac/sessions/{mac}/reauthenticate

## POST

Asks the switch or access point to authenticate the endpoint's session again (a change of authorization, sent from the active node), audited; the answer is the switch's (acknowledged or refused)

| Status | Meaning |
| --- | --- |
| 200 | Result |
| 404 |  |
| 409 |  |
