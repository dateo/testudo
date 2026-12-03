---
type: Data Model Kind
title: "Router advertisement (router_advert)"
description: "RouterAdvert announces this node as an IPv6 router on one interface, with the prefixes clients configure addresses from; the kind's fields, validation, references and permissions."
tags: [model, configuration, router-advert]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/router_advert"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Router advertisement

RouterAdvert announces this node as an IPv6 router on one interface, with the prefixes clients configure addresses from.

| | |
| --- | --- |
| Kind | `router_advert` |
| API | [`/api/v1/router-adverts`](../api/router-adverts.md) |
| Console | `services/ra` |
| Scopes | site, node |
| Permission | [`services.router_advert`](../permissions/services.router_advert.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `dns` | []string | max=4,dive,ip | none | general | read | Default: this node when its resolver answers on the interface. |
| `domains` | []string | max=4,dive,hostname_rfc1123 | none | general | read | Search domains announced to IPv6 clients (DNSSL). |
| `enabled` | bool | - | none | general | read | A disabled advert announces nothing. |
| `interface` | Ref[Interface] | required | none | general | read | The interface router advertisements are sent on. |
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
| `mode` | string | required,oneof=slaac stateless managed | none | general | read | Slaac: clients form addresses; stateless: and ask DHCPv6 for options; managed: DHCPv6 assigns addresses. |
| `mtu` | int, bytes | omitempty,min=1280,max=65535 | none | general | read | The MTU announced to clients; empty announces none. |
| `prefixes` | []string | max=8,dive,cidr | none | general | read | /64 prefixes; default: the interface's IPv6 networks. |

# References

- `interface` (serves: serves)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
