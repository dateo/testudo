---
type: API Endpoint
title: "/api/v1/topology"
description: "GET The topology's graph of a view, built from the model and what this node observes: nodes with their semantic rank (Logical: WAN, firewalls, zones; Physical: firewall, core, distribution, access, edge; Sites), their group (HA pair, zone, building, floor, site), state with why and counts; edges with both ends and ports, state, throughput and speed; the problems; laid out by the browser."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/topology"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/topology

## GET

The topology's graph of a view, built from the model and what this node observes: nodes with their semantic rank (Logical: WAN, firewalls, zones; Physical: firewall, core, distribution, access, edge; Sites), their group (HA pair, zone, building, floor, site), state with why and counts; edges with both ends and ports, state, throughput and speed; the problems; laid out by the browser

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `view` | query | false |  |
| `fixture` | query | false | Answer from a scenario built into the binary; only a console started with --topology-fixtures serves it (404 otherwise) |
| `q` | query | false | Search: a name, an address or a MAC; the answer's path is the node it is at and the way up to the firewall, empty when nothing has it |

| Status | Meaning |
| --- | --- |
| 200 | Graph |
| 400 |  |
| 403 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
