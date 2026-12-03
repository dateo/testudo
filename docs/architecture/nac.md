---
type: Architecture
title: "Network access control"
description: "Switches and access points ask FreeRADIUS, FreeRADIUS asks Testudo over a Unix socket, and Testudo decides from the model's scopes, policies, roles and endpoints, in Monitor or Enforce mode."
status: draft
tags: [nac, radius, 802.1x, mab]
sources:
  - id: api
    resource: "https://github.com/dateo/testudo/blob/main/internal/nac/api.go"
    title: "The decision API"
  - id: decide
    resource: "https://github.com/dateo/testudo/blob/main/internal/nac/decide.go"
    title: "The decision"
  - id: adr
    resource: "../decisions/0026-nac.md"
    title: "ADR: network access control"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Network access control

```mermaid
sequenceDiagram
  participant D as Device
  participant S as Switch or AP
  participant R as FreeRADIUS
  participant T as Testudo (decision API)
  D->>S: EAPOL (802.1X) or traffic (MAB)
  S->>R: Access-Request
  R->>T: the request's attributes as JSON (Unix socket)
  T->>T: scope, policies in order, endpoint, certificate
  T-->>R: 200 with attributes (role: VLAN, ACL) / 204 / 401
  R-->>S: Access-Accept with the role, or Access-Reject
  S-->>D: port opens in the role's VLAN
  Note over T,S: CoA and Disconnect from Testudo when a role or quarantine changes
```

**In words:**

1. A device authenticates with 802.1X, or with its MAC (MAB).
2. The switch or access point (a RADIUS client of the model) asks
   FreeRADIUS, and FreeRADIUS's rest module asks Testudo over a Unix
   socket with the request's attributes.[^api]
3. Testudo finds the scope, evaluates the policies in order and checks
   the endpoint (registered, quarantined, its certificate). It answers
   with the role's attributes (VLAN, ACL) to accept, an empty accept, or
   a refusal.[^decide]
4. FreeRADIUS turns that into an Access-Accept or Access-Reject.
5. When a role changes or an endpoint is quarantined, Testudo sends a
   Change of Authorization or Disconnect to the switch.

# The model

| Kind | What it is |
| --- | --- |
| `radius_client` | A switch, access point or controller that asks (with its shared secret, a credential) |
| `nac_scope` | Where NAC applies, and in which mode: **Monitor** decides and logs what Enforce would do; **Enforce** acts |
| `nac_policy` | Conditions (method, identity, groups, device kind, certificate) and a result: a role, reject, registration or quarantine |
| `nac_role` | What a device gets: VLAN, ACL, the built-in quarantine and registration roles |
| `nac_endpoint` | A known device by MAC: owner, host, registration, quarantine, bound certificate |
| `certificate_authority` | The CA that issues client certificates (EST, SCEP) for EAP-TLS |

# What comes of it

- **Bindings.** Each accepted request becomes evidence on the device
  (identity, role, switch port) and a binding of the user to the address
  in the identity map. See [observability](observability.md).
- **HA.** In an HA pair, FreeRADIUS answers on the pair's shared address
  from the active member.

# Citations

- `api`: [The decision API](https://github.com/dateo/testudo/blob/main/internal/nac/api.go)
- `decide`: [The decision](https://github.com/dateo/testudo/blob/main/internal/nac/decide.go)
- `adr`: [ADR: network access control](../decisions/0026-nac.md)

[^api]: The decision API
[^decide]: The decision
