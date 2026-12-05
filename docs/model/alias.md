---
type: Data Model Kind
title: "Alias (alias)"
description: "Alias is a named set of hosts, networks or ports, or a set filled at run time: from a URL, the intelligence sources (countries, autonomous systems, services, threats), the addresses of users and groups, or what DNS names resolve to; the kind's fields, validation, references and permissions."
tags: [model, configuration, alias]
status: stable
timestamp: "2026-12-05T19:35:29Z"
resource: "testudo:model/alias"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T19:35:29Z }
---

# Alias

Alias is a named set of hosts, networks or ports, or a set filled at run time: from a URL, the intelligence sources (countries, autonomous systems, services, threats), the addresses of users and groups, or what DNS names resolve to.

| | |
| --- | --- |
| Kind | `alias` |
| API | [`/api/v1/aliases`](../api/aliases.md) |
| Console | `firewall/aliases` |
| Scopes | global, site, node |
| Permission | [`firewall.alias`](../permissions/firewall.alias.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `entries` | []string | max=65536,dive,required,max=64 | none | general | read | Addresses or networks or port ranges or ISO country codes depending on type; for fqdn DNS names; for identity user names and group:<group>; for intel country:DE or asn:3320 or service:aws&region:eu-central-1 or category:c2&confidence:80 or source:<source>. |
| `members` | []Ref[Alias] | max=64 | none | general | read | Other aliases whose content this one includes. |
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
| `refresh` | string | omitempty,duration | none | general | read | For example 1h. |
| `type` | string | required,oneof=host network port url_table geoip identity intel fqdn | none | general | read | Geoip: the networks of the listed countries (two-letter codes) from a country source of the intelligence sources; identity: the addresses users are behind now (from RADIUS accounting and WireGuard peers); intel: networks the intelligence sources know (countries and autonomous systems and services and threats); fqdn: the addresses DNS names resolve to now, asked again by their TTL (between 1 minute and 1 hour) and loaded without a reload. |
| `url` | string | required_if=Type url_table,omitempty,url | none | general | read | The address the content of a URL table alias is fetched from. |

# References

- `members` (includes: includes)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
