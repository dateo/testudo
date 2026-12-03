---
type: Data Model Kind
title: "NTP service (ntp_service)"
description: "NTPService keeps the node's clock in step with upstream servers and serves time on the listed interfaces; the kind's fields, validation, references and permissions."
tags: [model, configuration, ntp-service]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/ntp_service"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# NTP service

NTPService keeps the node's clock in step with upstream servers and serves time on the listed interfaces.

| | |
| --- | --- |
| Kind | `ntp_service` |
| API | [`/api/v1/ntp-services`](../api/ntp-services.md) |
| Console | `services/ntp` |
| Scopes | global, site, node |
| Permission | [`services.ntp_service`](../permissions/services.ntp_service.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `allow_from` | []string | max=32,dive,cidr | none | general | read | Networks reaching the listed interfaces through a router or tunnel. |
| `enabled` | bool | - | none | general | read | A disabled time service is not run. |
| `interfaces` | []Ref[Interface] | max=32 | none | general | read | Empty: keep this node's clock only. |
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
| `nts` | bool | - | none | general | read | Accepts time only from servers that authenticate with NTS. |
| `pools` | []string | max=4,dive,hostname_rfc1123 | none | general | read | Such as 2.debian.pool.ntp.org. |
| `serve_only` | bool | - | none | general | read | Track time and serve it without setting the clock: when something else sets it. |
| `servers` | []string | max=8,dive,hostorip | none | general | read | Without servers and pools: the custom time servers of the node settings. |

# References

- `interfaces` (listens_on: listens on)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
