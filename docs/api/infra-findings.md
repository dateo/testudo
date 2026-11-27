---
type: API Endpoint
title: "/api/v1/infra-findings"
description: "GET Where the network devices and this firewall disagree, and what on a device needs a look: each finding with its severity, both sides, the consequence and its actions (a fix of Testudo's side, a command to copy for the device, Mark as intended); worst first; ?device= narrows them."
resource: "testudo:api/api/v1/infra-findings"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
