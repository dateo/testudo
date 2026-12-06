---
type: Data Model Kind
title: "WireGuard peer (wg_peer)"
description: "WGPeer is one peer of a tunnel, optionally bound to an identity; the kind's fields, validation, references and permissions."
tags: [model, configuration, wg-peer]
status: stable
timestamp: "2026-12-06T19:08:55Z"
resource: "testudo:model/wg_peer"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T19:08:55Z }
---

# WireGuard peer

WGPeer is one peer of a tunnel, optionally bound to an identity.

| | |
| --- | --- |
| Kind | `wg_peer` |
| API | [`/api/v1/wg-peers`](../api/wg-peers.md) |
| Console | `vpn/peers` |
| Scopes | global, site, node |
| Permission | [`vpn.wg_peer`](../permissions/vpn.wg_peer.md) |
| Actions | `export` |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `allowed_ips` | []string | required,min=1,max=64,dive,cidr | none | general | read | The addresses the peer may send from and that are routed to it. |
| `enabled` | bool | - | none | general | read | A disabled peer cannot connect. |
| `endpoint` | string | omitempty,hostport | none | general | read | Where the peer is reached; empty waits for it to connect. |
| `expires_at` | *time.Time | - | none | general | read | When the peer stops working; empty never. |
| `full_tunnel` | bool | - | none | general | read | Sends all of the client's traffic through the tunnel, not only the routes of the tunnel. |
| `groups` | []Ref[Group] | max=64 | none | identity | read | Groups whose filter rules apply to the peer's traffic. |
| `keepalive` | int, count | min=0,max=65535 | none | general | read | Sends a keepalive this often, for peers behind NAT; 0 sends none. |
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
| `mobile_device` | Ref[MobileDevice] | - | none | identity | read | The Testudo app's own peer on this phone (ADR 0042); unpairing the phone removes it. |
| `preshared_ref` | string | omitempty,objname | secret | general | none | The entry of the node's secret store holding the peer's preshared key; the key itself never enters the model. |
| `public_key` | string | required,wgkey | none | general | read | The peer's WireGuard public key. |
| `tunnel` | Ref[WGTunnel] | required | none | general | read | The tunnel the peer belongs to. |
| `user` | Ref[User] | - | none | identity | read | The person the peer belongs to; access grants for them open for this peer. |

# References

- `groups` (member_of: is a member of)
- `mobile_device` (belongs_to: belongs to)
- `tunnel` (belongs_to: belongs to)
- `user` (belongs_to: belongs to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
