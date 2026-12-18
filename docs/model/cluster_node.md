---
type: Data Model Kind
title: "Cluster node (cluster_node)"
description: "ClusterNode is one appliance; the kind's fields, validation, references and permissions."
tags: [model, configuration, cluster-node]
status: stable
timestamp: "2026-12-18T13:29:44Z"
resource: "testudo:model/cluster_node"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-18T13:29:44Z }
---

# Cluster node

ClusterNode is one appliance.

| | |
| --- | --- |
| Kind | `cluster_node` |
| API | [`/api/v1/cluster-nodes`](../api/cluster-nodes.md) |
| Console | `cluster/nodes` |
| Scopes | global |
| Permission | [`cluster.cluster_node`](../permissions/cluster.cluster_node.md) |
| Actions | `diagnose` |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `address` | string | required,ip | none | general | read | Address on the site mesh. |
| `hostname` | string | required,hostname_rfc1123 | none | general | read | The node's host name, as the node itself reports it. |
| `mesh_index` | int | min=0,max=31 | none | fabric | read | 1 to 31 and unique; decides the tunnel addresses and ports of the node. |
| `mesh_public_key` | string | omitempty,wgkey | none | fabric | read | The node's WireGuard public key on the fabric; set by the node, whose private key never leaves it. |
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
| `router_id` | string | omitempty,ipv4 | none | general | read | For BGP and OSPF; defaults to the cluster address when that is IPv4. |
| `site` | Ref[Site] | required | none | general | read | The site the node belongs to. |
| `sync_address` | string | omitempty,ip | none | ha | read | The node's place in the fabric. The public key is filled in by the node itself; its private key never leaves it. |
| `uplinks` | []Uplink | max=4,dive | none | fabric | read | The node's internet uplinks the fabric's tunnels run over (up to four). |
| `uplinks.color` | string | required,objname | none | general | read | One of the fabric's colors. |
| `uplinks.endpoint` | string | omitempty,max=253 | none | general | read | IP address or host name; the port follows from the fabric. Empty when nothing reaches the node from outside (carrier-grade NAT): its tunnels then connect out and through NAT. |
| `vrrp_priority` | int | min=0,max=254 | none | general | read | The node's priority in VRRP elections; the highest wins. Empty takes 100. |

# References

- `site` (belongs_to: belongs to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
