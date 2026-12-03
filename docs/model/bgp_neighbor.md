---
type: Data Model Kind
title: "BGP neighbor (bgp_neighbor)"
description: "BGPNeighbor is one BGP session; the kind's fields, validation, references and permissions."
tags: [model, configuration, bgp-neighbor]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/bgp_neighbor"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# BGP neighbor

BGPNeighbor is one BGP session.

| | |
| --- | --- |
| Kind | `bgp_neighbor` |
| API | [`/api/v1/bgp-neighbors`](../api/bgp-neighbors.md) |
| Console | `routing/bgp` |
| Scopes | site, node |
| Permission | [`routing.bgp_neighbor`](../permissions/routing.bgp_neighbor.md) |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `address` | string | required,ip | none | general | read | The neighbor's address the BGP session is made with. |
| `announce` | []string | max=256,dive,cidr | none | general | read | Announced by this router when they are in its routing table. |
| `bfd` | bool | - | none | general | read | Watches the path with BFD, so a failure takes the session down within a second. |
| `communities` | []string | max=32,dive,community | none | general | read | BGP communities attached to the routes announced to this neighbor. |
| `enabled` | bool | - | none | general | read | A disabled neighbor is kept but not configured. |
| `hold_time_seconds` | int, s | omitempty,min=3,max=65535 | none | general | read | How long without a message before the session is declared down; empty takes FRR's default (180 s). |
| `local_as` | uint32, count | required,min=1 | none | general | read | The AS number this router speaks for in the session. |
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
| `prefix_list_in` | []string | max=256,dive,cidr | none | general | read | Prefixes accepted from the neighbor; empty accepts none unless a route map says otherwise. |
| `prefix_list_out` | []string | max=256,dive,cidr | none | general | read | Prefixes announced to the neighbor; empty announces only what is originated. |
| `remote_as` | uint32, count | required,min=1 | none | general | read | The neighbor's AS number; the same as the local AS makes it an iBGP session. |
| `rr_client` | bool | - | none | general | read | Treats the neighbor as a route reflector client (iBGP). |
| `session_credential` | Ref[Credential] | - | none | general | read | The credential holding the session's TCP MD5 password; empty uses none. |
| `session_secret` | string | max=80 | secret | general | none | Kept in a credential now; see Session password. Deprecated: use session_credential. |
| `update_source` | Ref[Interface] | - | none | general | read | The interface whose address the session is made from; empty lets the kernel choose. |
| `vrf` | Ref[VRF] | - | none | general | read | The VRF the session runs in; empty is the main routing table. |

# References

- `session_credential` (authenticates_with: authenticates with)
- `update_source` (speaks_from: speaks from)
- `vrf` (in_vrf: routes in)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
