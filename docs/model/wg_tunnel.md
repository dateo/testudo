---
type: Data Model Kind
title: "WireGuard tunnel (wg_tunnel)"
description: "WGTunnel is one WireGuard device; the kind's fields, validation, references and permissions."
tags: [model, configuration, wg-tunnel]
status: stable
timestamp: "2026-12-08T18:45:25Z"
resource: "testudo:model/wg_tunnel"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T18:45:25Z }
---

# WireGuard tunnel

WGTunnel is one WireGuard device. Its private key is never part of the model; KeyRef names the entry in the node's secret store.

| | |
| --- | --- |
| Kind | `wg_tunnel` |
| API | [`/api/v1/wg-tunnels`](../api/wg-tunnels.md) |
| Console | `vpn/tunnels` |
| Scopes | site, node |
| Permission | [`vpn.wg_tunnel`](../permissions/vpn.wg_tunnel.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `addresses` | []string | required,min=1,max=8,dive,cidr | none | general | read | The tunnel's own addresses. |
| `client_routes` | []string | max=64,dive,cidr | none | general | read | Pushed to split-tunnel clients; full-tunnel clients route everything. |
| `device` | string | required,ifname | none | general | read | The kernel device the tunnel is, such as wg0. |
| `dns` | []string | max=4,dive,ip | none | general | read | The DNS servers given to clients in their configuration. |
| `enabled` | bool | - | none | general | read | A disabled tunnel is kept but not configured. |
| `endpoint` | string | omitempty,hostport | none | general | read | Host:port that clients connect to; written into client configurations. |
| `group_resources` | []TunnelGroupResources | max=32,dive | none | general | read | Per group of its users, resources whose addresses the clients of members always route into the tunnel, beside their standing access and grants in force; they only route, what a member may reach is still up to policies and grants. |
| `group_resources.group` | Ref[Group] | required | none | general | read | The group whose members get the routes. |
| `group_resources.resources` | []Ref[AccessResource] | required,min=1,max=64 | none | general | read | The resources whose addresses the members' clients route into the tunnel. |
| `key_ref` | string | omitempty,objname | secret | general | none | The entry of the node's secret store holding the tunnel's private key; the key itself never enters the model. |
| `listen_port` | int | required,min=1,max=65535 | none | general | read | The UDP port the tunnel listens on. |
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
| `mode` | string | required,oneof=road_warrior site_to_site | none | general | read | What the tunnel is for: road_warrior (people's devices) or site_to_site. |
| `mtu` | int, bytes | omitempty,min=1280,max=9000 | none | general | read | The tunnel's MTU; empty takes WireGuard's default (1420). |
| `public_key` | string | required,wgkey | none | general | read | The tunnel's WireGuard public key, which clients need. |
| `zone` | Ref[Zone] | required | none | general | read | The zone the tunnel is in, which the filter rules name. |

# References

- `group_resources.group` (routes_for_members_of: routes for the members of)
- `group_resources.resources` (routed_by: routes the addresses of)
- `zone` (in_zone: is in)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
