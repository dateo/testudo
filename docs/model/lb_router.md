---
type: Data Model Kind
title: "Router (lb_router)"
description: "LBRouter selects a pool for traffic arriving on a service; the kind's fields, validation, references and permissions."
tags: [model, configuration, lb-router]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/lb_router"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Router

LBRouter selects a pool for traffic arriving on a service.

| | |
| --- | --- |
| Kind | `lb_router` |
| API | [`/api/v1/lb-routers`](../api/lb-routers.md) |
| Console | `loadbalancer/routers` |
| Scopes | global, site, node |
| Permission | [`loadbalancer.lb_router`](../permissions/loadbalancer.lb_router.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `certificate` | Ref[Certificate] | required_if=TLS terminate | none | general | read | The certificate presented when the router terminates TLS. |
| `enabled` | bool | - | none | general | read | A disabled router routes nothing. |
| `hosts` | []string | max=100,dive,fqdn_or_wildcard | none | match | read | The host names the router answers for; empty matches any. |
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
| `middlewares` | []Ref[Middleware] | max=16 | none | general | read | Middlewares applied to the router's requests, in order. |
| `path_prefix` | string | omitempty,startswith=/ | none | match | read | The path the request must start with; empty matches any. |
| `pool` | Ref[LBBackendPool] | required | none | general | read | The backend pool the router forwards to. |
| `priority` | int | min=0,max=100000 | none | general | read | Which router wins when several match; the highest number first. |
| `require_groups` | []Ref[Group] | max=64 | none | identity | read | Requires a login and membership of one of these groups; empty requires no login. |
| `service` | Ref[LBService] | required | none | general | read | The service whose traffic the router routes. |
| `sni` | []string | max=100,dive,fqdn_or_wildcard | none | match | read | The TLS server names matched when TLS passes through; empty matches any. |
| `tls` | string | required,oneof=none terminate passthrough | none | general | read | What happens to TLS: none (plain), terminate (the proxy decrypts with the certificate) or passthrough (by SNI, still encrypted). |

# References

- `certificate` (signs_with: uses certificate)
- `middlewares` (uses: uses)
- `pool` (forwards_to: forwards to)
- `require_groups` (admits: admits members of)
- `service` (routes_for: routes requests of)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
