---
type: Design Rule
title: "ObjectPicker"
description: "The single input for every field that refers to other things: a searchable combobox over all data sources that can fill the field, with chips for the chosen values."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# ObjectPicker

The single input for every field that refers to other things: a searchable combobox over **all** data sources that can fill the field, with chips for the chosen values.

**Every reference field uses it.** Policy sources and destinations, services, NAT targets, load balancer backends, DHCP static leases, access policies, alias members, report filters. Never a native `<select multiple>`, never a second free-text field next to it ("Source" plus "Source networks"): one field takes objects and literal values.

- **Sources per field**, shown as tabs and as groups in "All": Hosts, Groups (host and service groups), Networks (interface subnets, network objects), Zones & interfaces, Users & groups (local, AD/LDAP, SAML/OIDC), Dynamic lists (geo, threat feeds, cloud ranges), Discovered (devices not yet hosts). The schema names which sources a field accepts; tabs that do not apply are absent.
- **Search** matches names, addresses, FQDNs, MACs, descriptions and members ("10.20" finds hosts in 10.20.0.0/16 and the networks containing it).
- **Each option** shows icon, name, the identifying value in `data` mono and context on the right (zone, members, last seen). Chosen options carry a check.
- **Literal values**: typing an IP, CIDR, range, FQDN or port offers "Use … as a network/address/port" and "Create host from …" (inline form in the popover, the new object is added on save). Subnet masks are accepted and converted ("10.20.0.0 255.255.0.0").
- **Discovered devices** can be picked directly; picking one offers to save it as a host.
- **Negation**: `!` or the chip menu turns a value into "not …" (`pill-neg`).
- **Preview**: hovering a group shows its members; the field's help line shows the effective count ("matches 42 hosts, 3 networks").
- Keyboard: ↑ ↓ move, Enter adds, Backspace removes the last chip, `!` negates, Esc closes. Screen readers get the combobox and listbox roles.
- Single-value fields (a zone, a gateway) use the same component with one chip.
