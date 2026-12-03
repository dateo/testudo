---
type: Data Model Kind
title: "Filter rule (filter_rule)"
description: "FilterRule is one ordered packet-filter rule; the kind's fields, validation, references and permissions."
tags: [model, configuration, filter-rule]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/filter_rule"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Filter rule

FilterRule is one ordered packet-filter rule. It matches From one side To the other (ADR P2 in docs/development/design-system/policy): zones (This firewall is a zone of its own), the interfaces that narrow them, addresses and locations; the kernel chain follows from the zones (Chains).

| | |
| --- | --- |
| Kind | `filter_rule` |
| API | [`/api/v1/filter-rules`](../api/filter-rules.md) |
| Console | `firewall/rules` |
| Scopes | global, site, node |
| Permission | [`firewall.filter_rule`](../permissions/firewall.filter_rule.md) |
| AI | read+propose, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `action` | string | required,oneof=accept drop reject inspect | none | action | read,propose | Inspect: accept and hand to the intrusion prevention while it runs. |
| `enabled` | bool | - | none | enable | read,propose | A disabled rule is kept but not rendered into the firewall. |
| `ends_at` | *time.Time | - | none | schedule | read | EndsAt makes the rule temporary (ADR O7): it stops matching at this time and stays in the model, marked Ended, until it is deleted or extended. |
| `from_addresses` | []Match | max=64 | none | from | read,propose | Hosts and groups and lists or typed addresses and networks; empty is any. |
| `from_addresses.literal` | string |  | none | general | read | A value typed in the rule instead of an object, such as an address or a port. |
| `from_addresses.negate` | bool |  | none | general | read | Matches everything but this term. |
| `from_addresses.ref` | string |  | none | general | read | The object the term names (a host, group, alias or service); empty for a literal. |
| `from_identities` | []ObjRef | max=64 | none | from | read,propose | Only traffic Testudo can tie to one of these; traffic without a known user does not match. |
| `from_interfaces` | []ObjRef | max=32 | none | from | read,propose | Narrow the zones they belong to: traffic arriving on these interfaces. |
| `from_locations` | *Locations | omitempty | none | from | read,propose | Countries regions and autonomous systems of the source address. |
| `from_locations.asns` | []string | max=256,dive,asn | none | general | read | Autonomous systems such as AS14061. |
| `from_locations.countries` | []string | max=256,dive,country | none | general | read | ISO 3166-1 codes such as DE. |
| `from_locations.exclude_network_kinds` | []string | max=5,dive,oneof=hosting cloud access business education | none | general | read,propose | Network kinds whose addresses the rule leaves out on this side, whatever the mode: their ranges come from the external data (the cloud providers, a curated hosting list, PeeringDB when it is on, licensed databases). |
| `from_locations.mode` | string | omitempty,oneof=include exclude | none | general | read | Include: only from or to these; exclude: not from or to these. |
| `from_locations.regions` | []Ref[GeoRegion] | max=32 | none | general | read | Geographic regions matched, by their countries. |
| `from_zones` | []Ref[Zone] | max=32 | none | from | read,propose | Empty is any zone; This firewall for traffic the firewall sends. |
| `log` | bool | - | none | logging | read,propose | Logs every packet the rule matches. |
| `mark` | uint32 | - | none | options | read | Used by policy routing. |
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
| `owner` | string | max=128 | none | general | read | What made the rule (a grant, a wizard, a policy set); empty when a person did. Set by the server. |
| `protocol` | string | required,oneof=any tcp udp icmp icmpv6 | none | match | read,propose | The protocol matched: any, tcp, udp, icmp or icmpv6. |
| `rate_limit` | string | omitempty,ratelimit | none | options | read | For example 10/second. |
| `sequence` | int | min=0,max=1000000 | none | order | read,propose | Rules are evaluated from low to high. |
| `services` | []Match | max=64 | none | match | read,propose | Services and service groups or typed ports and ranges such as 8000-8100 with the rule's protocol. |
| `services.literal` | string |  | none | general | read | A value typed in the rule instead of an object, such as an address or a port. |
| `services.negate` | bool |  | none | general | read | Matches everything but this term. |
| `services.ref` | string |  | none | general | read | The object the term names (a host, group, alias or service); empty for a literal. |
| `states` | []string | max=4,dive,oneof=new established related invalid | none | match | read,propose | The connection states matched; empty matches every state. |
| `syn_proxy` | bool | - | none | options | read | The firewall completes the TCP handshake itself and connects to the server only for clients that complete it: against floods from spoofed addresses; for accept rules over tcp with destination addresses and ports; while a rule uses it the kernel no longer picks up TCP connections it did not see begin. |
| `tags` | []string | max=16,dive,objname | none | general | read | What the rule is for such as pci or backup; the rule table filters by them. |
| `ticket` | string | max=128 | none | general | read | The change request or ticket the rule answers. |
| `to_addresses` | []Match | max=64 | none | to | read,propose | Hosts and groups and lists or typed addresses and networks; empty is any. |
| `to_addresses.literal` | string |  | none | general | read | A value typed in the rule instead of an object, such as an address or a port. |
| `to_addresses.negate` | bool |  | none | general | read | Matches everything but this term. |
| `to_addresses.ref` | string |  | none | general | read | The object the term names (a host, group, alias or service); empty for a literal. |
| `to_interfaces` | []ObjRef | max=32 | none | to | read,propose | Narrow the zones they belong to: traffic leaving on these interfaces. |
| `to_locations` | *Locations | omitempty | none | to | read,propose | Countries regions and autonomous systems of the destination address. |
| `to_locations.asns` | []string | max=256,dive,asn | none | general | read | Autonomous systems such as AS14061. |
| `to_locations.countries` | []string | max=256,dive,country | none | general | read | ISO 3166-1 codes such as DE. |
| `to_locations.exclude_network_kinds` | []string | max=5,dive,oneof=hosting cloud access business education | none | general | read,propose | Network kinds whose addresses the rule leaves out on this side, whatever the mode: their ranges come from the external data (the cloud providers, a curated hosting list, PeeringDB when it is on, licensed databases). |
| `to_locations.mode` | string | omitempty,oneof=include exclude | none | general | read | Include: only from or to these; exclude: not from or to these. |
| `to_locations.regions` | []Ref[GeoRegion] | max=32 | none | general | read | Geographic regions matched, by their countries. |
| `to_zones` | []Ref[Zone] | max=32 | none | to | read,propose | Empty is any zone; This firewall for traffic addressed to the firewall. |
| `tunnel` | Ref[WGTunnel] | - | none | match | read,propose | Matches only traffic that came through this WireGuard tunnel. |

# References

- `from_identities` (matches_from: matches traffic from)
- `from_interfaces` (arrives_on: matches traffic arriving on)
- `from_locations.regions` (located_in: matches addresses in)
- `from_zones` (matches_from: matches traffic from)
- `to_interfaces` (leaves_on: matches traffic leaving on)
- `to_locations.regions` (located_in: matches addresses in)
- `to_zones` (matches_to: matches traffic to)
- `tunnel` (through: matches traffic through)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
