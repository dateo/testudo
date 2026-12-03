---
type: Data Model Kind
title: "Firewall policy (firewall_policy)"
description: "FirewallPolicy holds the packet filter's defaults: whether unmatched traffic is dropped and which baseline traffic is always let through so the operator cannot be locked out; the kind's fields, validation, references and permissions."
tags: [model, configuration, firewall-policy]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/firewall_policy"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Firewall policy

FirewallPolicy holds the packet filter's defaults: whether unmatched traffic is dropped and which baseline traffic is always let through so the operator cannot be locked out.

| | |
| --- | --- |
| Kind | `firewall_policy` |
| API | [`/api/v1/firewall-policies`](../api/firewall-policies.md) |
| Console | `firewall/policy` |
| Scopes | global, site, node |
| Permission | [`firewall.firewall_policy`](../permissions/firewall.firewall_policy.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `allow_established` | bool | - | none | baseline | read | Lets replies and related traffic of allowed connections through before any rule. |
| `allow_icmp` | bool | - | none | baseline | read | Lets ICMP and ICMPv6 through before any rule, as networks need it. |
| `allow_loopback` | bool | - | none | baseline | read | Lets the firewall's own loopback traffic through. |
| `allow_tcp_ports` | []string | max=64,dive,portrange | none | baseline | read | Management access such as SSH and the web UI. |
| `allow_udp_ports` | []string | max=64,dive,portrange | none | baseline | read | UDP ports always open on the firewall itself, besides what the rules open. |
| `default_deny` | bool | - | none | general | read | Drops what no rule allows; turning it on is confirmed or rolls back after 60 s. |
| `drop_invalid` | bool | - | none | baseline | read | Drops packets connection tracking cannot place in a connection. |
| `flow_offload` | bool | - | none | performance | read | Established TCP and UDP connections take the kernel's fast path and skip the rules; traffic the IPS inspects stays out. |
| `hardware_offload` | bool | - | none | performance | read | Only with cards that support it; the ruleset does not load otherwise. |
| `log_drops` | bool | - | none | logging | read | Logs the packets the policy drops at the end of a chain. |
| `log_prefix` | string | max=32 | none | logging | read | The prefix of the firewall's log lines; empty takes "testudo". |
| `management_zones` | []Ref[Zone] | max=32 | none | baseline | read | SSH and the console are reachable only from these zones; empty is every zone. The cluster's own ports stay open from every zone. |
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
| `syn_flood_guard` | bool | - | none | hardening | read | Limits the rate of new TCP connections per source to blunt SYN floods. |
| `tcp_established_timeout` | string | omitempty,duration | none | connection_tracking | read | Kernel default is 5 days; for example 2h. |
| `udp_timeout` | string | omitempty,duration | none | connection_tracking | read | Kernel default is 2 minutes. |

# References

- `management_zones` (managed_from: is managed from)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
