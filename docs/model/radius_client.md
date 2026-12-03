---
type: Data Model Kind
title: "RADIUS client (radius_client)"
description: "RADIUSClient is a switch, access point or controller that may ask for network access, or a device that only reports accounting (a VPN concentrator: R9 moved the old accounting listener's sources here); the kind's fields, validation, references and permissions."
tags: [model, configuration, radius-client]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/radius_client"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# RADIUS client

RADIUSClient is a switch, access point or controller that may ask for network access, or a device that only reports accounting (a VPN concentrator: R9 moved the old accounting listener's sources here).

| | |
| --- | --- |
| Kind | `radius_client` |
| API | [`/api/v1/radius-clients`](../api/radius-clients.md) |
| Console | `nac/clients` |
| Scopes | global, site, node |
| Permission | [`nac.radius_client`](../permissions/nac.radius_client.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `accounting_only` | bool | - | none | general | read | AccountingOnly reports sessions and asks for nothing: no policy is evaluated for it, its accounting feeds the identity map. |
| `accounting_port` | int | omitempty,min=1024,max=65535 | none | accounting | read | Empty is 1813; another port is an extra listener. |
| `addresses` | []string | required,min=1,max=64,dive,cidr_or_ip | none | general | read | Where its requests come from: an address or a network. |
| `coa` | bool | - | none | changes | read | Testudo re-authenticates and disconnects sessions on it when policy or quarantine changes. |
| `coa_port` | int | omitempty,min=1,max=65535 | none | changes | read | Empty is 3799. |
| `device` | Ref[NetworkDevice] | - | none | general | read | The switch or access point it is; its ports and VLANs come from there. |
| `directory` | Ref[LDAPDirectory] | - | none | accounting | read | A directory that finds the groups of users whose report carries none. |
| `enabled` | bool | - | none | general | read | A disabled client's requests are refused. |
| `group_attribute` | string | omitempty,oneof=Class Filter-Id | none | accounting | read | What accounting carries (moved from radius_accounting, R9). |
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
| `radsec` | bool | - | none | changes | read | It connects on 2083/TCP with a client certificate. |
| `secret` | Ref[Credential] | required | none | general | read | The credential with the shared secret the switch or access point uses. |
| `session_timeout` | string | omitempty,duration | none | accounting | read | How long a session lives without an update; empty is 12h. |
| `vendor` | string | required,oneof=generic exos voss routeros cisco aruba-cx unifi hostapd | none | general | read | Which attributes it understands; generic sends RFC attributes only. |

# References

- `device` (authenticates: asks for network access for)
- `directory` (looks_up: looks up groups in)
- `secret` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
