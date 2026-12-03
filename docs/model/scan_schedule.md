---
type: Data Model Kind
title: "Scan schedule (scan_schedule)"
description: "ScanSchedule runs a discovery scan on a node at an interval (ADR 0012); the kind's fields, validation, references and permissions."
tags: [model, configuration, scan-schedule]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/scan_schedule"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Scan schedule

ScanSchedule runs a discovery scan on a node at an interval (ADR 0012). It is scoped to the node that runs it; each run is a scan like any other, kept and compared with the one before.

| | |
| --- | --- |
| Kind | `scan_schedule` |
| API | [`/api/v1/scan-schedules`](../api/scan-schedules.md) |
| Console | `discovery/schedules` |
| Scopes | node |
| Permission | [`discovery.scan_schedule`](../permissions/discovery.scan_schedule.md) |
| Actions | `scan.start` |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `enabled` | bool | - | none | general | read | A disabled schedule starts no scans. |
| `every` | string | required,duration | none | general | read | Such as 24h; at least 1h. |
| `meta.created_at` | time.Time | - | none | meta | read | When the object was created; set by the server. |
| `meta.created_by` | string | - | none | meta | read | The person or process that created the object; set by the server. |
| `meta.description` | string | max=512 | none | general | read | Free text for people: what the object is for. Empty says nothing. |
| `meta.id` | string | required,uuid4 | none | meta | read | The object's identifier (a UUID), stable for its whole life; references and kernel rules name it. |
| `meta.labels` | map[string]string | max=32,dive,keys,objname,endkeys,max=128 | none | meta | read | Key and value pairs for grouping and filtering objects; Testudo itself reads none of them. |
| `meta.made_with` | *OwnerRef | omitempty | none | meta | read | MadeWith is the object this one was made with: the main object of a wizard's result (its NAT rule owns the filter rule that lets the traffic in), or what generated it. Empty for what people made. |
| `meta.made_with.id` | string | required,uuid4 | none | general | read | The identifier of the object named. |
| `meta.made_with.kind` | Kind | required,max=64 | none | general | read | The kind of the object named, such as nat_rule. |
| `meta.name` | string | required,objname | none | general | read | Unique per type; letters digits dot dash underscore. |
| `meta.overrides` | []Override | dive | none | scope | read | Values that replace the object's own fields at one site or node; empty means the same everywhere. |
| `meta.overrides.scope` | Scope | required,scope,ne=global | none | general | read | The site or node where the values apply. |
| `meta.overrides.values` | map[string]interface {} | required,min=1 | none | general | read | The fields replaced there and their values, by JSON name. |
| `meta.scope` | Scope | required,scope | none | scope | read | Global or one site or one node. |
| `meta.updated_at` | time.Time | - | none | meta | read | When the object last changed; set by the server. |
| `meta.updated_by` | string | - | none | meta | read | The person or process that last changed the object; set by the server. |
| `meta.version` | int64 | min=0 | none | meta | read | Counts the object's changes; a write must name the version it read (If-Match). |
| `ports` | string | max=512 | none | general | read | For the ports profile such as 22;80;443;8000-8100 (commas work too). |
| `profile` | string | required,oneof=ping quick services os ports | none | general | read | Ping: who is there; quick: common ports; services: and what answers; os: and the operating system; ports: the ports below. |
| `target` | string | required,scantarget | none | general | read | An address or a network of at most a /16 (IPv6 a /112); an interface such as eth0; or zone:lan for the networks of a zone's interfaces. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
