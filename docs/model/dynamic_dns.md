---
type: Data Model Kind
title: "Dynamic DNS (dynamic_dns)"
description: "DynamicDNS keeps host names at a DNS provider pointed at the address this site has now (a home line, DSL or LTE whose address changes); it decides where a name points, not what is allowed; the kind's fields, validation, references and permissions."
tags: [model, configuration, dynamic-dns]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/dynamic_dns"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Dynamic DNS

DynamicDNS keeps host names at a DNS provider pointed at the address this site has now (a home line, DSL or LTE whose address changes); it decides where a name points, not what is allowed.

| | |
| --- | --- |
| Kind | `dynamic_dns` |
| API | [`/api/v1/dynamic-dns`](../api/dynamic-dns.md) |
| Console | `services/dynamic-dns` |
| Scopes | global, site, node |
| Permission | [`services.dynamic_dns`](../permissions/services.dynamic_dns.md) |
| Actions | `dynamic_dns.update` |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `address_from` | string | omitempty,oneof=interface lookup | none | address | read | Where the address comes from: interface (the WAN interface's own address, the default) or lookup (the address the outside sees, asked of the lookup URL; for a firewall behind a router or CGNAT). |
| `credential` | Ref[Credential] | - | none | provider | read | The credential with the provider's secret: for dyndns2 a basic credential (the account and its password); for duckdns, cloudflare and desec the token; for rfc2136 a basic credential with the TSIG key name as user name and its base64 secret as value; for custom the {username} and {secret} of the templates. The secret stays in the secret store. |
| `custom_body` | string | max=8192 | none | custom | read | For custom: the request body, a template; empty sends none. |
| `custom_headers` | map[string]string | max=16,dive,keys,max=64,endkeys,max=1024 | none | custom | read | For custom: request headers by name, each value a template (such as Authorization: Bearer {secret}, or Authorization: Basic {basic} for HTTP basic authentication). |
| `custom_method` | string | omitempty,oneof=GET POST PUT PATCH | none | custom | read | For custom: the request's method (GET, POST, PUT or PATCH); empty is GET. |
| `custom_stop` | string | max=256 | none | custom | read | For custom: a regular expression whose match in the answer means do not retry until the entry or its credential changes (HTTP 401 and 403 always do). |
| `custom_success` | string | max=128 | none | custom | read | For custom: the HTTP codes that mean the update worked, such as 200, 200-299 or 200,204; empty is 200-299. |
| `custom_success_match` | string | max=256 | none | custom | read | For custom: a regular expression the answer's body must match as well as the code; empty checks the code only. |
| `custom_url` | string | max=1024 | none | custom | read | For custom: the update URL, a template with the placeholders {hostname}, {ipv4}, {ipv6}, {ip}, {username}, {secret} and {basic} (base64 of username:secret). HTTPS; HTTP only to a private address, and then without {secret} or {username}. |
| `enabled` | bool | - | none | general | read | A disabled entry is never updated. |
| `family` | string | omitempty,oneof=ipv4 ipv6 both | none | address | read | Which records are kept: ipv4 (A, the default), ipv6 (AAAA) or both. |
| `hostnames` | []string | required,min=1,max=16,dive,dnsname | none | names | read | The names kept pointed at this site's address (FQDNs, at most 16); for duckdns the names under duckdns.org. dyndns2 and custom send each name as it is written here, a trailing dot included (some services want the absolute name); the providers that edit zones take it without. |
| `interface` | Ref[Interface] | - | none | address | read | With address from interface: the WAN interface whose address is published, such as the PPPoE device. |
| `lookup_url` | string | omitempty,url,max=512 | none | address | read | With address from lookup: an HTTPS URL that answers the caller's address as plain text (HTTP only to a private address, such as the upstream router). There is no preset: nothing is asked of the internet unless one is configured. Asked at most every 5 minutes. |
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
| `provider` | string | required,oneof=dyndns2 duckdns cloudflare desec rfc2136 custom | none | provider | read | The update protocol: dyndns2 (the common protocol of No-IP, Dynu, Strato, OVH DynHost, FreeDNS and many more), duckdns, cloudflare, desec, rfc2136 (one's own DNS server with TSIG) or custom (any HTTP update API, described by templates). |
| `refresh` | string | omitempty,duration | none | address | read | Update even when the address did not change after this long; empty is 24h. Some providers delete names that are never updated. |
| `server` | string | max=512 | none | provider | read | For dyndns2 the provider's update URL (the presets name the known ones); for rfc2136 the DNS server as host or host:port (port 53 when none); for cloudflare, desec and duckdns another API base than the provider's, for a test or a proxy; empty is the provider's own. |
| `tsig_algorithm` | string | omitempty,oneof=hmac-sha256 hmac-sha384 hmac-sha512 hmac-sha1 | none | provider | read | For rfc2136: the TSIG key's algorithm; empty is hmac-sha256. |
| `ttl` | int, s | omitempty,min=30,max=86400 | none | address | read | The records' time to live for the providers that take one (cloudflare, desec, rfc2136, custom); empty is 60 seconds (deSEC: its minimum of 3600). |
| `zone` | string | omitempty,fqdn_or_wildcard,max=253 | none | provider | read | For cloudflare, desec and rfc2136: the zone the names are in, such as example.org; every name must be in it. |

# References

- `credential` (authenticates_with: authenticates with)
- `interface` (publishes_address_of: publishes in DNS the address of)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
