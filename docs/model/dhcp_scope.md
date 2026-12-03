---
type: Data Model Kind
title: "DHCP scope (dhcp_scope)"
description: "DHCPScope hands out addresses on one interface, for one address family: the family of its subnet; the kind's fields, validation, references and permissions."
tags: [model, configuration, dhcp-scope]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/dhcp_scope"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# DHCP scope

DHCPScope hands out addresses on one interface, for one address family: the family of its subnet. On the nodes of an HA pair both servers run and share their leases; the first node of the pair answers while it is up.

| | |
| --- | --- |
| Kind | `dhcp_scope` |
| API | [`/api/v1/dhcp-scopes`](../api/dhcp-scopes.md) |
| Console | `services/dhcp` |
| Scopes | site, node |
| Permission | [`services.dhcp_scope`](../permissions/services.dhcp_scope.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `dns_servers` | []string | max=8,dive,ip | none | general | read | Default: this node when its resolver answers on the interface. |
| `domain` | string | omitempty,hostname_rfc1123 | none | general | read | Search domain; leased names are registered under it. |
| `enabled` | bool | - | none | general | read | A disabled scope is kept but serves no addresses. |
| `interface` | Ref[Interface] | required | none | general | read | The interface the scope hands out addresses on. |
| `lease_seconds` | int, s | omitempty,min=300,max=2592000 | none | general | read | Default 3600. |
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
| `ntp_servers` | []string | max=8,dive,ip | none | general | read | Default: this node when its NTP service answers on the interface. |
| `pools` | []string | max=16,dive,iprange | none | general | read | Address ranges to lease such as 192.168.1.100-192.168.1.199; empty: reservations only. |
| `register_dns` | bool | - | none | general | read | Adds each client's host name to the local DNS resolver while its lease lasts. |
| `reservations` | []DHCPReservation | max=1024,dive | none | general | read | Fixed addresses for known clients, by hardware address or DUID. |
| `reservations.address` | string | omitempty,ip | none | general | read | The address the client always gets; empty with a host, whose address in the subnet it is. |
| `reservations.duid` | string | omitempty,duid | none | general | read | The client's DHCPv6 DUID; set it or the hardware address. |
| `reservations.host` | Ref[Host] | - | none | general | read | Set: the hardware address, the address in this subnet and the name are the host's and follow it. |
| `reservations.hostname` | string | omitempty,hostname_rfc1123 | none | general | read | The host name given to the client and, with DNS registration, put into the resolver. |
| `reservations.mac` | string | omitempty,mac | none | general | read | The client's hardware address; set it or the DUID. |
| `router` | string | omitempty,ip | none | general | read | IPv4 only; default: the interface's virtual address or its own address in the subnet. |
| `subnet` | string | required,cidr | none | general | read | The network on the interface such as 192.168.1.0/24 or 2001:db8:1::/64. |

# References

- `interface` (serves: serves)
- `reservations.host` (reserves_for: reserves an address for)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
