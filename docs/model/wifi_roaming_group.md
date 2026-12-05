---
type: Data Model Kind
title: "Wi-Fi roaming group (wifi_roaming_group)"
description: "WiFiRoamingGroup ties the Wi-Fi networks of several nodes of a site into one network clients roam across: the same name, security and passphrase on each node's radio, fast roaming (802.11r) between them and neighbor reports (802.11k/v); the kind's fields, validation, references and permissions."
tags: [model, configuration, wifi-roaming-group]
status: stable
timestamp: "2026-12-05T20:25:02Z"
resource: "testudo:model/wifi_roaming_group"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T20:25:02Z }
---

# Wi-Fi roaming group

WiFiRoamingGroup ties the Wi-Fi networks of several nodes of a site into one network clients roam across: the same name, security and passphrase on each node's radio, fast roaming (802.11r) between them and neighbor reports (802.11k/v).

| | |
| --- | --- |
| Kind | `wifi_roaming_group` |
| API | [`/api/v1/wifi-roaming-groups`](../api/wifi-roaming-groups.md) |
| Console | `interfaces/wifi-roaming-groups` |
| Scopes | site |
| Permission | [`interfaces.wifi_roaming_group`](../permissions/interfaces.wifi_roaming_group.md) |
| AI | read+propose, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `enabled` | bool | - | none | general | read | A disabled group leaves its networks as they are without one. |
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
| `networks` | []Ref[WiFiNetwork] | required,min=2,max=8 | none | general | read | The networks clients roam across, one of each node of the site (2 to 8). They must have the same name (SSID), security, passphrase credential, Enterprise settings, zone and client isolation. |
| `no_fast_roaming` | bool | - | none | general | read | Turns fast roaming (802.11r) off. With it on, a client moves between the access points in milliseconds without signing in again; some old clients mishandle it. |
| `no_neighbor_reports` | bool | - | none | general | read | Turns neighbor reports (802.11k and 802.11v) off: the access points no longer tell clients where the group's other access points are. |

# References

- `networks` (includes: includes)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
