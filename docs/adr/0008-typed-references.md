# ADR 0008: Every pointer a typed reference, with a role

Status: proposed, 2026-11-22.

## Context

62 fields are `Ref[T]` (stored as the target's UUID); they drive
`/uses`, `/used-by`, `?with=used_by` and the delete check. 23 fields name
an interface by device string, more name gateway groups, fabric colours,
routing tables, users and intel sources by string
([audit](../webui-ia.md#4-references)); nothing checks them and nothing
can show what depends on an interface. References have no role, so the
console can only print field paths. NICs are not objects unless someone
creates them. `UsedBy` scans every object on each call.

## Decisions (proposed)

1. **Typed, with a role, possibly polymorphic.** Every field that
   points at an object is `Ref[T]` or a list of them, tagged
   `ui:"ref=<kinds>,role=<role>"`. A field that may point at several
   kinds (a rule's source: host, host group, alias, user group) uses
   `AnyRef` with `ref=host|host_group|alias`; it is still stored as a
   bare UUID (UUIDs are unique across kinds) and resolved by lookup, so
   the JSON format of existing single-kind refs does not change.
2. **Roles** are a closed list in `internal/model/roles.go` with the
   phrase each prints ("listens on", "routes via", …). The generator
   writes `x-ref`, `x-ref-kinds` and `x-role` into `openapi.json` and
   `ref`, `role` into `ui.json`.
3. **A reflection test** walks every kind and fails if a field looks
   like a pointer but is not a ref (validated as `ifname`, named
   `*Interface*`, `*Zone*`, `*Gateway*`, `*Certificate*`, `*Tunnel*`,
   `*Resolver*`, `*Credential*`, `*Pool*`, `*Group*`) or if a ref has no
   role. Exceptions are listed in the test with a reason (a field that
   *defines* a device name, such as `interface.device`).
4. **Interfaces are objects of every NIC.** The node reports its
   devices (`GET /api/v1/node/devices`, from `netops.ListIfaces`); one
   without an object is shown as discovered with **Adopt**, which
   creates an object that configures nothing. `interface` objects may be
   scoped to a site with the device name overridable per node (the
   override mechanism the model has), so a site-wide reference still
   resolves per member.
5. **Owner** moves into `Meta`: `owner {kind, id}` for objects made by
   another object or by a wizard run; the reverse index treats it as a
   *generated* reference. `FilterRule.Owner` (a principal string)
   becomes `meta.created_by` semantics and is kept read-only.
6. **Derived references** are computed, not stored: an index of every
   address-bearing field (prefix trie) and every name-bearing field
   answers "what lies in 10.1.0.0/24" and "what is named
   nas01.example". They warn on change or delete, never block.
7. **Reverse index** in `confstore.State`, maintained per commit from the
   changed objects (old forward refs out, new in) and rebuilt from
   scratch on load; `UsedBy`, `UsedByCounts` and the delete check read
   it. A property test applies random change sets and compares the
   index with a full scan.

## Migration

* Each `ifname` pointer field becomes `Ref[Interface]` with role. The
  migration finds the interface object for the name in the object's
  scope, creating a node- or site-scoped one if absent (with `enabled`
  and nothing set, so ifstage changes nothing). Fields that define a
  device (`interface.device`, `wg_tunnel.device`, `ipsec_tunnel.device`,
  link `device` fields) stay strings.
* Gateway groups become a `gateway_group` kind; fabric colours stay
  strings (they are labels, not objects; listed as exceptions);
  routing table numbers stay numbers owned by their VRF; alias entries
  of type `identity` move to user and user-group refs; `source:<name>`
  intel selectors to `source:<uuid>` with the name shown.
* `nat_rule.interface`, which the renderer ignores today, is either
  rendered (match on the interface in addition to the zone) or removed;
  the proposal is to render it.

The on-disk format changes for every migrated field; old files load
through the migration. Needs the owner's approval before it is built.

## Consequences

* The References tab can say what depends on an interface, including
  DHCP, DNS, NTP, HA, XDP and SNMP, which it cannot today.
* Renaming a NIC (or moving a model to new hardware) is changing the
  interface object's device, once.
* A larger migration than any before; it is tested by loading every
  golden configuration in `testdata` before and after and comparing the
  rendering.
