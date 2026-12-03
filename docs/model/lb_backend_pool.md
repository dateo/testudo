---
type: Data Model Kind
title: "Backend pool (lb_backend_pool)"
description: "LBBackendPool is a set of backends with a balancing policy; the kind's fields, validation, references and permissions."
tags: [model, configuration, lb-backend-pool]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/lb_backend_pool"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Backend pool

LBBackendPool is a set of backends with a balancing policy.

| | |
| --- | --- |
| Kind | `lb_backend_pool` |
| API | [`/api/v1/lb-backend-pools`](../api/lb-backend-pools.md) |
| Console | `loadbalancer/pools` |
| Scopes | global, site, node |
| Permission | [`loadbalancer.lb_backend_pool`](../permissions/loadbalancer.lb_backend_pool.md) |
| Actions | `diagnose` |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `algorithm` | string | required,oneof=weighted_round_robin least_connections | none | general | read | How connections are spread over the backends. |
| `backend_ca` | Ref[CertificateAuthority] | - | none | general | read | With verify: the authority whose certificates the backends present (one of this appliance's or an external chain); empty takes the system's authorities. |
| `backend_server_name` | string | omitempty,hostname_rfc1123 | none | general | read | With HTTPS: the name sent to the backends (SNI) and checked on their certificates; empty is each backend's host as written. |
| `backend_tls` | string | omitempty,oneof=verify skip_verify | none | general | read | How the proxy speaks to the backends of an HTTP service: empty is plain HTTP; verify is HTTPS with each backend's certificate checked against the backend authority (or the system's authorities) and the backend name; skip_verify is HTTPS without that check, for appliances with self-signed certificates, where anyone on the path to the backend can pose as it. |
| `backends` | []LBBackend | max=256,dive | none | general | read | The servers behind the pool. |
| `backends.address` | string | required,hostport | none | general | read | Host:port. |
| `backends.drain` | bool | - | none | general | read | Finish existing sessions and accept no new ones. |
| `backends.site` | Ref[Site] | - | none | general | read | The site the backend is at; backends of the local site are preferred. |
| `backends.weight` | int | min=0,max=1000 | none | general | read | The backend's share of connections; 0 takes it out of rotation. |
| `health_check` | LBHealthCheck | required | none | general | read | How the pool checks that a backend works. |
| `health_check.interval` | string | omitempty,duration | none | general | read | How often a backend is checked, such as 10s; empty takes 10s. |
| `health_check.path` | string | required_if=Type http,omitempty,startswith=/ | none | general | read | The HTTP path an http check asks for. |
| `health_check.timeout` | string | omitempty,duration | none | general | read | How long a check waits for an answer, such as 3s; empty takes 5s. |
| `health_check.type` | string | required,oneof=none tcp http | none | general | read | How a backend is checked: none, a TCP connection or an HTTP request. |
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
| `proxy_protocol` | string | omitempty,oneof=v1 v2 | none | general | read | Sends the client's address to the backends with the PROXY protocol v1 or v2; empty sends none. |
| `sticky` | bool | - | none | general | read | Keeps a client on the same backend with a cookie. |

# References

- `backend_ca` (trusts: trusts certificates of)
- `backends.site` (belongs_to: belongs to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
