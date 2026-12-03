---
type: Data Model Kind
title: "IPsec tunnel (ipsec_tunnel)"
description: "IPsecTunnel is a route-based IKEv2 site-to-site tunnel to another firewall, a cloud VPN gateway or a partner; the kind's fields, validation, references and permissions."
tags: [model, configuration, ipsec-tunnel]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/ipsec_tunnel"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# IPsec tunnel

IPsecTunnel is a route-based IKEv2 site-to-site tunnel to another firewall, a cloud VPN gateway or a partner. Its traffic goes through an XFRM device of its own, which an interface of the model puts in a zone; the networks behind the peer are routed through that device.

| | |
| --- | --- |
| Kind | `ipsec_tunnel` |
| API | [`/api/v1/ipsec-tunnels`](../api/ipsec-tunnels.md) |
| Console | `vpn/ipsec` |
| Scopes | node |
| Permission | [`vpn.ipsec_tunnel`](../permissions/vpn.ipsec_tunnel.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `credential` | Ref[Credential] | - | none | general | read | The credential with the tunnel's pre-shared key; empty when certificates authenticate it. |
| `device` | string | required,ifname | none | general | read | The tunnel's device such as ipsec0. |
| `dpd_delay` | string | omitempty,duration | none | general | read | Empty is 30s. |
| `enabled` | bool | - | none | general | read | A disabled tunnel is kept but not configured. |
| `esp_proposals` | []string | max=8,dive,max=128 | none | general | read | Empty is aes256gcm16-ecp384 and aes256-sha256-modp2048. |
| `ike_proposals` | []string | max=8,dive,max=128 | none | general | read | Empty is aes256gcm16-prfsha384-ecp384 and aes256-sha256-modp2048. |
| `interface_id` | int | required,min=1,max=65535 | none | general | read | Unique per node; ties the tunnel to its device. |
| `local_address` | string | omitempty,ip | none | general | read | Empty uses the address the route to the peer leaves from. |
| `local_id` | string | max=255 | none | general | read | Empty is the local address. |
| `local_networks` | []string | max=32,dive,cidr | none | general | read | Empty is everything (0.0.0.0/0 and ::/0). |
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
| `psk` | string | max=256 | secret | general | none | Kept in a credential now; see Pre-shared key. Deprecated: use credential. |
| `remote_address` | string | omitempty,max=253 | none | general | read | Address or host name; empty only answers a peer that connects. |
| `remote_id` | string | max=255 | none | general | read | Empty is the peer address. |
| `remote_networks` | []string | required,min=1,max=32,dive,cidr | none | general | read | Routed through the tunnel. |
| `start_action` | string | omitempty,oneof=start trap none | none | general | read | Start brings it up at once; trap on the first packet; none waits for the peer. |

# References

- `credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
