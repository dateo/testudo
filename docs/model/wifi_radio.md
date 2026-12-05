---
type: Data Model Kind
title: "Wi-Fi radio (wifi_radio)"
description: "WiFiRadio is a node's Wi-Fi card run as an access point: its device, band, channel, width and country; the kind's fields, validation, references and permissions."
tags: [model, configuration, wifi-radio]
status: stable
timestamp: "2026-12-04T14:44:46Z"
resource: "testudo:model/wifi_radio"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-04T14:44:46Z }
---

# Wi-Fi radio

WiFiRadio is a node's Wi-Fi card run as an access point: its device, band, channel, width and country.

| | |
| --- | --- |
| Kind | `wifi_radio` |
| API | [`/api/v1/wifi-radios`](../api/wifi-radios.md) |
| Console | `interfaces/wifi-radios` |
| Scopes | node |
| Permission | [`interfaces.wifi_radio`](../permissions/interfaces.wifi_radio.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `band` | string | required,oneof=2.4ghz 5ghz | none | general | read | 2.4 GHz reaches further; 5 GHz is faster and needs a card that may send there. |
| `channel` | int | required,min=1,max=177 | none | general | read | The channel: 1, 6 or 11 on 2.4 GHz; 36 to 48 on 5 GHz need no radar detection. |
| `country` | string | required,country | none | general | read | Where the box is (ISO 3166-1 such as DE): it decides the channels and the power allowed. |
| `device` | string | required,ifname | none | general | read | The Wi-Fi device such as wlan0 or wlp7s0. |
| `enabled` | bool | - | none | general | read | A disabled radio sends no network. |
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
| `standard` | string | omitempty,oneof=n ac ax | none | general | read | The newest 802.11 standard the radio uses (n, ac or ax); empty is n. |
| `width` | int, MHz | omitempty,oneof=20 40 80 | none | general | read | The channel width in MHz; empty is 20. 80 only on 5 GHz with 802.11ac. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
