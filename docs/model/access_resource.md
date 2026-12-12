---
type: Data Model Kind
title: "Access resource (access_resource)"
description: "AccessResource is something a just-in-time grant can open: a network target, optionally reached through a brokered ssh or rdp session, or a web application behind the proxy (https); the kind's fields, validation, references and permissions."
tags: [model, configuration, access-resource]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:model/access_resource"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# Access resource

AccessResource is something a just-in-time grant can open: a network target, optionally reached through a brokered ssh or rdp session, or a web application behind the proxy (https). Users may reach it by its DNS names and a virtual address of its own.

| | |
| --- | --- |
| Kind | `access_resource` |
| API | [`/api/v1/access-resources`](../api/access-resources.md) |
| Console | `access/resources` |
| Scopes | global, site, node |
| Permission | [`access.access_resource`](../permissions/access.access_resource.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `backend_ca` | Ref[CertificateAuthority] | - | none | general | read | For https with verify: the authority whose certificate the backend presents; empty takes the system's authorities. |
| `backend_server_name` | string | omitempty,hostname_rfc1123 | none | general | read | For https over HTTPS: the name sent to the backend (SNI) and checked on its certificate; empty is the target as written. |
| `backend_tls` | string | omitempty,oneof=verify skip_verify | none | general | read | For https: how the proxy speaks to the backend: empty is plain HTTP, verify is HTTPS with its certificate checked against the backend authority (or the system's) and the backend name, skip_verify is HTTPS without the check (self-signed appliances). |
| `certificate` | Ref[Certificate] | - | none | general | read | For https: the certificate the proxy presents; it covers every name of the resource. |
| `follow_lookups` | bool | - | none | general | read | For names whose addresses cannot be listed in advance (a wildcard such as *.svc.corp.example, a service behind a CDN): when a person with access resolves one of the names through the tunnel's resolver, the answered addresses are opened for that person's peers for the answer's time to live (1 minute to 1 hour). The resource has no target and is reached directly; addresses shared with other services are opened at the network layer too. A person who asks another resolver gets nothing opened. |
| `gateway` | Ref[RemoteGateway] | - | none | general | read | For ssh and rdp: the remote gateway that makes the grant's session; empty takes the gateway that applies to the node. Without a gateway a grant opens the network only. |
| `host_key` | string | max=4096 | none | general | read | For ssh: the target's public host key in authorized_keys form (such as /etc/ssh/ssh_host_ed25519_key.pub). The host CA signs it for the resource's names and addresses; installed as the target's HostCertificate, clients that trust the host CA connect by name without a prompt. A public key: nothing secret. |
| `listeners` | []Ref[LBService] | max=8 | none | general | read | For https: the proxy services (protocol https, proxy mode) the resource is offered on. Their zones decide where it is exposed: a service in the VPN zone, one in the WAN zone, or both. The resource's names are routed there, behind a check of the person's grant. |
| `login` | string | max=64 | none | general | read | The account name a brokered session logs in with; empty asks the person at connection time. |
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
| `names` | []string | max=16,dive,fqdn_or_wildcard | none | general | read | The DNS names users reach the resource by, such as db1.corp.example; the resolver that answers on the WireGuard interfaces answers them. A wildcard is not supported yet. |
| `pauses_standing` | bool | - | none | general | read | While a grant to this resource is in force, the person's standing access is paused; their other grants stay. |
| `ports` | string | omitempty,portrange | none | general | read | The ports opened to the target, such as 22 or 8000-8100; empty means all ports of the protocol. |
| `protocol` | string | required,oneof=any tcp udp | none | general | read | The transport protocol opened to the target: any, tcp or udp. |
| `reach` | string | omitempty,oneof=virtual direct | none | general | read | How users reach the resource: virtual (an address of the access settings' virtual pool, translated to the target on the tunnel's members) or direct (the target itself). Empty is virtual when the resource has names and direct when it has none. Not used by https resources, which are reached through the proxy. |
| `target` | string | omitempty,cidr_or_ip | none | general | read | The address or network the resource is; or name a host (target host) instead. |
| `target_host` | Ref[Host] | - | none | general | read | A host object whose addresses are the target, in place of a target address; a host named by DNS names follows what they resolve to. Users reach it by the resource's virtual address, which is translated to the host's first address (of each family). |
| `targets` | []Match | max=64 | none | general | read | For a network resource: more destinations (hosts, host groups, aliases, typed addresses and networks such as 10.20.0.0/24), reached directly; a grant opens them all together, and the resource still counts as one network. |
| `targets.literal` | string |  | none | general | read | A value typed in the rule instead of an object, such as an address or a port. |
| `targets.negate` | bool |  | none | general | read | Matches everything but this term. |
| `targets.ref` | string |  | none | general | read | The object the term names (a host, group, alias or service); empty for a literal. |
| `template` | string | max=128 | none | general | read | For ssh and rdp with an external gateway: the ID of the Guacamole connection, holding the target's credentials, that is copied for every grant. A managed gateway has no templates: ssh logs in with the grant's certificate and rdp asks for the password. |
| `type` | string | required,oneof=network ssh rdp https | none | general | read | How the resource is reached: network (firewall rules only), ssh or rdp (a brokered session), https (a web application through the proxy, by its names). |
| `virtual_addresses` | []string | max=2,dive,ip | none | general | read | The resource's addresses from the virtual pools (one IPv4, one IPv6), assigned when it is reached by a virtual address and kept for its whole life; a new one only when the pool changes and no longer holds it. |

# References

- `backend_ca` (trusts: trusts certificates of)
- `certificate` (signs_with: uses certificate)
- `gateway` (uses: uses)
- `listeners` (reached_on: is reached on)
- `target_host` (gives_access: gives access to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
