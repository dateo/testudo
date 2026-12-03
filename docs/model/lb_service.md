---
type: Data Model Kind
title: "Load balancer service (lb_service)"
description: "LBService is a listener; the kind's fields, validation, references and permissions."
tags: [model, configuration, lb-service]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/lb_service"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Load balancer service

LBService is a listener.

| | |
| --- | --- |
| Kind | `lb_service` |
| API | [`/api/v1/lb-services`](../api/lb-services.md) |
| Console | `loadbalancer/services` |
| Scopes | global, site, node |
| Permission | [`loadbalancer.lb_service`](../permissions/loadbalancer.lb_service.md) |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `address` | string | omitempty,ip | none | general | read | Empty means every address in the zone. |
| `default_pool` | Ref[LBBackendPool] | - | none | general | read | Where requests no router matches go; empty answers them with an error. |
| `enabled` | bool | - | none | general | read | A disabled service is not served. |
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
| `mode` | string | required,oneof=proxy kernel | none | general | read | Kernel balances in the packet filter for high throughput. |
| `port` | int | required,min=1,max=65535 | none | general | read | The port the service listens on. |
| `protocol` | string | required,oneof=http https tcp udp | none | general | read | What the service speaks: http, https, tcp or udp. |
| `vrf` | Ref[VRF] | - | none | general | read | The VRF the service listens in; empty is the main table. |
| `zone` | Ref[Zone] | required | none | general | read | The zone whose clients reach the service; its interfaces are where it listens. |

# References

- `default_pool` (forwards_to: forwards to)
- `vrf` (in_vrf: routes in)
- `zone` (in_zone: is in)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
