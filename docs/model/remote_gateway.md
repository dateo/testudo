---
type: Data Model Kind
title: "Remote gateway (remote_gateway)"
description: "RemoteGateway is how brokered ssh and rdp sessions of access grants are made: managed runs guacd on every node it applies to and the console shows the session; external drives a Guacamole of its own over its REST API; the kind's fields, validation, references and permissions."
tags: [model, configuration, remote-gateway]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:model/remote_gateway"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# Remote gateway

RemoteGateway is how brokered ssh and rdp sessions of access grants are made: managed runs guacd on every node it applies to and the console shows the session; external drives a Guacamole of its own over its REST API. The narrowest gateway that applies to a node is the node's.

| | |
| --- | --- |
| Kind | `remote_gateway` |
| API | [`/api/v1/remote-gateways`](../api/remote-gateways.md) |
| Console | `access/remote-gateways` |
| Scopes | global, site, node |
| Permission | [`access.remote_gateway`](../permissions/access.remote_gateway.md) |
| AI | read+propose, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `api_credential` | Ref[Credential] | - | none | security | read | For external: the credential (type password) with the API user's password. |
| `api_user` | string | max=128 | none | general | read | For external: the Guacamole account the per-grant connections are made with; it needs the right to make connections. |
| `enabled` | bool | - | none | general | read | A disabled gateway makes no sessions: grants open the network only. |
| `idle_timeout` | string | omitempty,duration | none | general | read | For managed: a session without input for this long is closed; empty is 15 minutes. |
| `listen` | string | omitempty,hostport | none | general | read | For managed: where guacd listens, a loopback address and port; empty is 127.0.0.1:4822. guacd is never reachable from a zone: only the console talks to it. |
| `max_sessions` | int | omitempty,min=1,max=1024 | none | general | read | For managed: how many sessions a node runs at once; empty is 32. |
| `max_sessions_per_user` | int | omitempty,min=1,max=64 | none | general | read | For managed: how many sessions one user has open at once over all their grants; empty is 4. |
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
| `mode` | string | required,oneof=managed external | none | general | read | managed runs guacd on every node the gateway applies to, listening on loopback only, and the console opens the sessions; external makes a connection per grant in a Guacamole of your own, which holds the targets' passwords. |
| `recording` | bool | - | none | general | read | For managed: guacd records every session (the screen as the user saw it) under the grant's ID in <storage>/recordings; the grant's page plays it back. |
| `retention_days` | int, days | omitempty,min=1,max=3650 | none | general | read | For managed with recording: recordings older than this are deleted. |
| `retention_mb` | int, MB | omitempty,min=16,max=1048576 | none | general | read | For managed with recording: when the recordings take more than this, the oldest are deleted; empty has no cap but the days. |
| `trust` | Ref[CertificateAuthority] | - | none | security | read | For external: the authority that issued the Guacamole's certificate, when it is a private one; empty takes the system's authorities. |
| `typescript` | bool | - | none | general | read | For managed: the text of ssh sessions (a typescript) is kept next to the recording, with the same retention. |
| `url` | string | omitempty,url,max=512 | none | general | read | For external: the Guacamole's address, such as https://guac.corp.example/guacamole; https unless it is on loopback. |

# References

- `api_credential` (authenticates_with: authenticates with)
- `trust` (trusts: trusts certificates of)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
