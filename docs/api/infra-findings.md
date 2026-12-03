---
type: API Endpoint
title: "/api/v1/infra-findings"
description: "GET Where the network devices and this firewall disagree, and what on a device needs a look: each finding with its severity, both sides, the consequence and its actions (a fix of Testudo's side, a command to copy for the device, Mark as intended); worst first; ?device= narrows them."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-findings"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-findings

## GET

Where the network devices and this firewall disagree, and what on a device needs a look: each finding with its severity, both sides, the consequence and its actions (a fix of Testudo's side, a command to copy for the device, Mark as intended); worst first; ?device= narrows them

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `device` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Findings |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
