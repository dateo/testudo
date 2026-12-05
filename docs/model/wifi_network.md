---
type: Data Model Kind
title: "Wi-Fi network (wifi_network)"
description: "WiFiNetwork is a network a Wi-Fi radio sends: its name (SSID), its security and the credential with its passphrase; the kind's fields, validation, references and permissions."
tags: [model, configuration, wifi-network]
status: stable
timestamp: "2026-12-05T15:59:36Z"
resource: "testudo:model/wifi_network"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T15:59:36Z }
---

# Wi-Fi network

WiFiNetwork is a network a Wi-Fi radio sends: its name (SSID), its security and the credential with its passphrase. The radio's device is put in a zone by an interface, as any other network.

| | |
| --- | --- |
| Kind | `wifi_network` |
| API | [`/api/v1/wifi-networks`](../api/wifi-networks.md) |
| Console | `interfaces/wifi-networks` |
| Scopes | node |
| Permission | [`interfaces.wifi_network`](../permissions/interfaces.wifi_network.md) |
| AI | read+propose, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `bridge` | Ref[Bridge] | - | none | general | read | The bridge the network's device joins: its zone, address and DHCP are on an interface of the bridge. A radio's first network may leave it empty and use the radio's device; every further network needs one (docs/decisions/0037-wifi-access-point.md, W10). |
| `credential` | Ref[Credential] | - | none | security | read | The credential (type psk) with the passphrase, 8 to 63 characters; not for an open network. |
| `enabled` | bool | - | none | general | read | A disabled network is not sent. |
| `hidden` | bool | - | none | general | read | The network is not announced and clients must know its name; it hides little. |
| `isolate` | bool | - | none | general | read | Clients of the network cannot reach each other directly, only through the firewall. |
| `max_clients` | int | omitempty,min=1,max=2007 | none | general | read | How many clients may join at once; empty takes the card's limit. |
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
| `passphrase` | string | max=64 | secret | security | none | Filled in from the credential for this node's renderer; never stored. |
| `radio` | Ref[WiFiRadio] | required | none | general | read | The radio that sends the network. |
| `security` | string | required,oneof=wpa2 wpa2-wpa3 wpa3 open | none | security | read | How clients join: wpa2, wpa3, wpa2-wpa3 (older devices with WPA2 and newer ones with WPA3) or open (no password). |
| `ssid` | string | required,min=1,max=32 | none | general | read | The network's name (SSID) as clients show it; at most 32 bytes. |

# References

- `bridge` (built_on: is built on)
- `credential` (authenticates_with: authenticates with)
- `radio` (built_on: is built on)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
