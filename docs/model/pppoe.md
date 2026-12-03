---
type: Data Model Kind
title: "PPPoE link (pppoe)"
description: "PPPoE is a dial-up link over Ethernet to a provider: a PPP device (such as ppp0) that an interface of the model can put in a zone; the kind's fields, validation, references and permissions."
tags: [model, configuration, pppoe]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/pppoe"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# PPPoE link

PPPoE is a dial-up link over Ethernet to a provider: a PPP device (such as ppp0) that an interface of the model can put in a zone.

| | |
| --- | --- |
| Kind | `pppoe` |
| API | [`/api/v1/pppoe`](../api/pppoe.md) |
| Console | `interfaces/pppoe` |
| Scopes | node |
| Permission | [`interfaces.pppoe`](../permissions/interfaces.pppoe.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `credential` | Ref[Credential] | - | none | general | read | The credential with the PPPoE password. |
| `default_route` | bool | - | none | general | read | Makes the PPPoE link the default route. |
| `device` | string | required,ifname | none | general | read | Name of the PPP device such as ppp0. |
| `enabled` | bool | - | none | general | read | A disabled PPPoE link is not dialled. |
| `ipv6` | bool | - | none | general | read | Negotiates a link-local address; the prefix comes by DHCPv6. |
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
| `mtu` | int, bytes | omitempty,min=576,max=1500 | none | general | read | Empty is 1492. |
| `parent` | Ref[Interface] | required | none | general | read | The Ethernet device PPPoE runs over. |
| `password` | string | max=128 | secret | general | none | Kept in a credential now; see Password. Deprecated: use credential. |
| `peer_dns` | bool | - | none | general | read | Uses the provider's name servers for the node's own lookups. |
| `service_name` | string | max=64 | none | general | read | Only when the provider asks for one. |
| `username` | string | required,max=128 | none | general | read | The account name given to the provider. |

# References

- `credential` (authenticates_with: authenticates with)
- `parent` (built_on: is built on)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
