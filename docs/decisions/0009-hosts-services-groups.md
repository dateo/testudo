---
type: Architecture Decision
title: "ADR 0009: Hosts, services, their groups and shared policy sets"
description: "Addresses and ports are alias entries (free text, no protocol, no FQDN) or inline strings on rules; the service catalogue is a read-only Go map of 53 entries."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-22T13:35:16Z"
generated: { by: docs-agent/1, at: 2026-11-22T13:35:16Z }
---

# ADR 0009: Hosts, services, their groups and shared policy sets

Status: accepted, 2026-11-22.

## Context

Addresses and ports are `alias` entries (free text, no protocol, no
FQDN) or inline strings on rules; the service catalogue is a read-only
Go map of 53 entries. Operators of every other firewall define a purpose
once (an address object, a service, a group) and let rules reference it;
here a purpose is repeated in every rule.

## Options

**A. Extend `alias`** with FQDNs and protocol-aware port entries. One
kind with many shapes; groups of mixed things; every consumer keeps
parsing entries.

**B. New kinds `host`, `host_group`, `service`, `service_group`; alias
keeps dynamic content.** Each kind validates one shape; rules reference
them through polymorphic refs ([ADR 0008](0008-typed-references.md)).

## Decision

B, plus shared policy sets.

* `host`: `fqdns[]`, `addresses[]` (address, CIDR or range, v4/v6),
  `mac`, `description`, `tags`; derived interface and zone. FQDNs are
  resolved by the engine through the configured resolver (or the
  system's), re-resolved at TTL (bounded 30 s – 1 h), and the
  addresses are written into the host's nft set by element (add and
  delete through netops, no table reload). Resolution time and current
  addresses are runtime status. Wildcard FQDNs are refused with a
  message; DNS snooping is a later option.
* `host_group`: `members []AnyRef(host|host_group)`, cycles refused
  (the alias cycle check, generalised).
* `service`: `protocol` (`tcp`, `udp`, `tcp+udp`, `sctp`, `icmp`,
  `icmpv6`, `any`), `ports[]`, `source_ports[]`, `icmp_type`,
  `icmp_code`, `hosts []AnyRef(host|host_group)` (bound service).
* `service_group`: `members []AnyRef(service|service_group)` plus
  `catalog []string` (built-in entries by name), `purpose`.
* Rules gain `services []AnyRef(service|service_group)`, `sources` and
  `destinations` as `AnyRef(host|host_group|alias|group)`; inline
  `source_nets`, `destination_nets`, `ports` stay.
* Flow classification: bound services (address and port), custom
  services (port), catalogue.
* Templates (`internal/model/templates/*.json`) are copied into the
  model on request as ordinary groups and services.
* `policy_set` (ordered rule templates with parameters `source`,
  `destination`, `from`, `to`) and `policy_set_instance` (set, bindings,
  placement after a rule or at the end of a zone pair). The renderer
  expands instances into rule base rows owned by the instance. Detach
  writes the expanded rules as `filter_rule` objects and deletes the
  instance in one change set.
* Rules gain `tags[]` and `ticket`.

## Migration

* `alias` of type `host` → one `host` per entry if it has no members and
  the entries are single addresses; otherwise a `host_group` with a
  `host` per entry. Type `network` → `host` objects with CIDR addresses
  in a `host_group`. Type `port` → `service` objects with protocol
  `tcp+udp` (what a port set matches today) in a `service_group`.
  References are rewritten to the new UUIDs in the same migration; the
  rendering is compared before and after (identical sets).
* Aliases of the dynamic types are untouched.
* `alias` keeps accepting `host`, `network`, `port` for one release
  (API writes refused with a pointer to the new kinds).

Changes the on-disk format; needs approval.

## Consequences

* "Windows clients → Domain controllers: Windows clients, accept" is one
  rule; a change to the group is one change with an impact preview over
  every rule that uses it.
* FQDN hosts make the rule base change without a commit; the rule base
  shows current addresses and the time they were resolved.
* Four kinds, two migrations, and polymorphic refs in the rule form.
