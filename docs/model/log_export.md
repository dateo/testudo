---
type: Data Model Kind
title: "Log export (log_export)"
description: "LogExport sends records of the chosen categories to a log collector or SIEM: syslog or CEF over UDP, TCP or TLS, or JSON lines; the kind's fields, validation, references and permissions."
tags: [model, configuration, log-export]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/log_export"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Log export

LogExport sends records of the chosen categories to a log collector or SIEM: syslog or CEF over UDP, TCP or TLS, or JSON lines.

| | |
| --- | --- |
| Kind | `log_export` |
| API | [`/api/v1/log-exports`](../api/log-exports.md) |
| Console | `system/log-export` |
| Scopes | global, site, node |
| Permission | [`logging.log_export`](../permissions/logging.log_export.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `address` | string | required,hostport | none | general | read | Host:port. |
| `ca` | string | max=16384 | none | general | read | For TLS; empty uses the system's. |
| `categories` | []string | required,min=1,max=5,dive,oneof=firewall alerts audit access config | none | general | read | Which logs are sent: firewall, alerts, audit, access or config. |
| `enabled` | bool | - | none | general | read | A disabled export sends nothing. |
| `facility` | string | omitempty,oneof=local0 local1 local2 local3 local4 local5 local6 local7 | none | general | read | Empty is local4. |
| `format` | string | required,oneof=rfc5424 cef json | none | general | read | Syslog with structured data or CEF in syslog or one JSON object per line. |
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
| `server_name` | string | omitempty,hostname_rfc1123 | none | general | read | For TLS when it differs from the collector's host. |
| `transport` | string | required,oneof=udp tcp tls | none | general | read | How the logs are sent: udp, tcp or tls. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
