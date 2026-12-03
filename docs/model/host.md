---
type: Data Model Kind
title: "Host (host)"
description: "Host is an address object: one machine or network by its addresses, its DNS names, or both; the kind's fields, validation, references and permissions."
tags: [model, configuration, host]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/host"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Host

Host is an address object: one machine or network by its addresses, its DNS names, or both. A name is resolved through the node's resolver and its addresses follow the answers.

| | |
| --- | --- |
| Kind | `host` |
| API | [`/api/v1/hosts`](../api/hosts.md) |
| Console | `objects/hosts` |
| Scopes | global, site, node |
| Permission | [`objects.host`](../permissions/objects.host.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `addresses` | []string | max=256,dive,hostaddr | none | general | read | Addresses or networks or ranges such as 10.0.0.10-10.0.0.20; IPv4 and IPv6. |
| `devices` | []string | max=16,dive,deviceid | none | general | read | The inventory's devices this host is; set when a device is made a host. |
| `fqdns` | []string | max=16,dive,hostname_rfc1123 | none | general | read | Resolved through the node's resolver and followed as the answers change; a name with a wildcard is not supported. |
| `mac` | string | omitempty,mac | none | general | read | The host's hardware address; used to find it on the network and for DHCP. |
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
| `tags` | []string | max=32,dive,objname | none | general | read | Words for grouping and filtering hosts. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
