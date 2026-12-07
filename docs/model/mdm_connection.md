---
type: Data Model Kind
title: "MDM connection (mdm_connection)"
description: "MDMConnection is an MDM (Microsoft Intune or Jamf Pro) that Testudo reads the records of paired phones from, matched by the serial number the MDM pushes to the Testudo app, for device steps that require an MDM (ADR 0044); the kind's fields, validation, references and permissions."
tags: [model, configuration, mdm-connection]
status: stable
timestamp: "2026-12-07T14:36:25Z"
resource: "testudo:model/mdm_connection"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-07T14:36:25Z }
---

# MDM connection

MDMConnection is an MDM (Microsoft Intune or Jamf Pro) that Testudo reads the records of paired phones from, matched by the serial number the MDM pushes to the Testudo app, for device steps that require an MDM (ADR 0044).

| | |
| --- | --- |
| Kind | `mdm_connection` |
| API | [`/api/v1/mdm-connections`](../api/mdm-connections.md) |
| Console | `access/mdm` |
| Scopes | global, site, node |
| Permission | [`access.mdm_connection`](../permissions/access.mdm_connection.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `client_id` | string | required,max=256 | none | general | read | intune: the application (client) ID of the app registration, which needs the application permission DeviceManagementManagedDevices.Read.All; jamf: the ID of an API client with the privilege Read Mobile Devices. |
| `compliance_group` | string | max=128 | none | general | read | jamf: the name of the mobile device smart group whose members count as compliant, since Jamf Pro has no compliance verdict of its own for phones; empty: no device counts as compliant. |
| `credential` | Ref[Credential] | required | none | general | read | The credential holding the client secret (a password credential). The secret stays in the secret store. |
| `enabled` | bool | - | none | general | read | Testudo asks the MDM only while the connection is enabled. |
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
| `tenant_id` | string | max=64 | none | general | read | intune: the Microsoft Entra directory (tenant) ID the app registration belongs to. |
| `type` | string | required,oneof=intune jamf | none | general | read | intune (Microsoft Intune, through Microsoft Graph) or jamf (Jamf Pro). |
| `url` | string | max=256 | none | general | read | jamf: the Jamf Pro server, such as https://example.jamfcloud.com. |

# References

- `credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
