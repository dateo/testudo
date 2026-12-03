---
type: Data Model Kind
title: "DHCPv6 client (dhcpv6_client)"
description: "DHCPv6Client asks a provider's DHCPv6 server on an upstream interface for an address, a delegated prefix, or both; the kind's fields, validation, references and permissions."
tags: [model, configuration, dhcpv6-client]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/dhcpv6_client"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# DHCPv6 client

DHCPv6Client asks a provider's DHCPv6 server on an upstream interface for an address, a delegated prefix, or both. Each delegation gives one /64 of the prefix to a LAN interface, by subnet number; a router advertisement for that interface announces whatever prefix it has.

| | |
| --- | --- |
| Kind | `dhcpv6_client` |
| API | [`/api/v1/dhcpv6-clients`](../api/dhcpv6-clients.md) |
| Console | `interfaces/dhcpv6` |
| Scopes | node |
| Permission | [`interfaces.dhcpv6_client`](../permissions/interfaces.dhcpv6_client.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `address` | bool | - | none | general | read | Asks the upstream for an address for the interface itself, besides the prefix. |
| `delegate` | []PrefixAssignment | max=64,dive | none | general | read | The LAN interfaces that get a part of the delegated prefix each. |
| `delegate.interface` | Ref[Interface] | required | none | general | read | The LAN interface that gets a /64 of the delegated prefix. |
| `delegate.subnet_id` | int | min=0,max=65535 | none | general | read | Which /64 of the prefix. |
| `enabled` | bool | - | none | general | read | A disabled client asks for nothing. |
| `interface` | Ref[Interface] | required | none | general | read | The upstream interface prefixes are asked for on. |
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
| `prefix_length` | int, count | omitempty,min=40,max=64 | none | general | read | Empty asks for no prefix; 56 is common. |

# References

- `delegate.interface` (delegates_to: hands prefixes to)
- `interface` (client_on: is a client on)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
