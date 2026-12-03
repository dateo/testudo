---
type: Data Model Kind
title: "Fence device (fence_device)"
description: "FenceDevice powers one node off: its server's management controller (Redfish) or a fence agent (IPMI, a switched power strip, a hypervisor); the kind's fields, validation, references and permissions."
tags: [model, configuration, fence-device]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/fence_device"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Fence device

FenceDevice powers one node off: its server's management controller (Redfish) or a fence agent (IPMI, a switched power strip, a hypervisor). An HA pair with STONITH uses the partner's device when it takes over.

| | |
| --- | --- |
| Kind | `fence_device` |
| API | [`/api/v1/fence-devices`](../api/fence-devices.md) |
| Console | `cluster/fence` |
| Scopes | global |
| Permission | [`cluster.fence_device`](../permissions/cluster.fence_device.md) |
| Actions | `fence` |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `action` | string | omitempty,oneof=off reboot | none | general | read | Off (the default) is confirmed before the takeover is called done; reboot is not. |
| `address` | string | required_if=Type redfish,max=512 | none | general | read | The controller's address such as https://bmc1.example; for an agent its ip option. |
| `agent` | string | required_if=Type agent,max=64 | none | general | read | Such as fence_ipmilan or fence_apc_snmp. |
| `ca` | string | max=65536 | none | general | read | What the controller's certificate is checked against; empty is the system's. |
| `credential` | Ref[Credential] | - | none | general | read | The credential with the fence device's password. |
| `enabled` | bool | - | none | general | read | A disabled fence device is never used to switch a node off. |
| `insecure` | bool | - | none | general | read | Only for a controller with a self-signed certificate on an isolated network. |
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
| `node` | Ref[ClusterNode] | required | none | general | read | The node this device powers off. |
| `options` | []string | max=32,dive,max=256 | none | general | read | The fence agent's options such as lanplus 1 or plug 4; stored as key=value. |
| `password` | string | max=256 | secret | general | none | Kept in a credential now; see Password. Deprecated: use credential. |
| `system` | string | max=256 | none | general | read | Its path such as /redfish/v1/Systems/1; empty takes the controller's first. |
| `type` | string | required,oneof=redfish agent | none | general | read | Redfish: the server's controller (iDRAC or iLO or XCC and most others); agent: a fence agent of the fence-agents package. |
| `username` | string | max=128 | none | general | read | The account the fence device is logged in to. |

# References

- `credential` (authenticates_with: authenticates with)
- `node` (fences: can fence)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
