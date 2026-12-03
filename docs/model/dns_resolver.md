---
type: Data Model Kind
title: "DNS resolver (dns_resolver)"
description: "DNSResolver is the node's caching resolver; the kind's fields, validation, references and permissions."
tags: [model, configuration, dns-resolver]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/dns_resolver"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# DNS resolver

DNSResolver is the node's caching resolver. It answers only on the listed interfaces, and only to the networks behind them (plus AllowFrom).

| | |
| --- | --- |
| Kind | `dns_resolver` |
| API | [`/api/v1/dns-resolvers`](../api/dns-resolvers.md) |
| Console | `services/dns` |
| Scopes | global, site, node |
| Permission | [`services.dns_resolver`](../permissions/services.dns_resolver.md) |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `allow_domains` | []string | max=512,dive,hostname_rfc1123 | none | filtering | read | These domains and the names below them always resolve. |
| `allow_from` | []string | max=32,dive,cidr | none | general | read | Networks reaching the listed interfaces through a router or tunnel. |
| `block_answer` | string | omitempty,oneof=nxdomain nodata | none | filtering | read | Nxdomain: the name does not exist (default); nodata: it has no records. |
| `block_categories` | []string | max=16,dive,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other | none | filtering | read | DNS filtering: names the intelligence sources list are not resolved. |
| `block_confidence` | int, count | min=0,max=100 | none | filtering | read | Only entries the lists are at least this sure of; 0 takes all. |
| `dnssec` | bool | - | none | general | read | Validates DNSSEC signatures and refuses answers that fail. |
| `domain_forwards` | []DomainForward | max=32,dive | none | general | read | Domains whose questions go to other servers instead of the resolver's own upstreams. |
| `domain_forwards.domain` | string | required,hostname_rfc1123 | none | general | read | The domain forwarded, with all names below it. |
| `domain_forwards.servers` | []string | required,min=1,max=8,dive,dnsupstream | none | general | read | The servers questions for the domain go to, in order. |
| `enabled` | bool | - | none | general | read | A disabled resolver is kept but not run. |
| `interfaces` | []Ref[Interface] | required,min=1,max=32 | none | general | read | The interfaces the resolver answers questions on. |
| `local_domain` | string | omitempty,hostname_rfc1123 | none | general | read | Names under it are answered from records and leases only; default home.arpa. |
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
| `mode` | string | required,oneof=recursive forward | none | general | read | Recursive: ask the root and authoritative servers; forward: ask the upstream servers. |
| `tls` | bool | - | none | general | read | Port 853; every upstream needs its #name. |
| `upstreams` | []string | required_if=Mode forward,max=8,dive,dnsupstream | none | general | read | Address or address#name for DNS over TLS such as 9.9.9.9#dns.quad9.net. |

# References

- `interfaces` (listens_on: listens on)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
