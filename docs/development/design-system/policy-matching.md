---
type: Design Rule
title: "Audit: list inputs, granular rules, one rule base (prompt 10, step 1)"
description: "on the server (dive,<rule>); internal/model/validate.go has a table of rules with a description and, where one exists, a JSON Schema pattern that the schema exports."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T15:06:07Z"
generated: { by: docs-agent/1, at: 2026-11-24T15:06:07Z }
---

# Audit: list inputs, granular rules, one rule base (prompt 10, step 1)

Status: audit, no code changed. Drafts: [policy/](policy) (`Rules-Unified`,
`Rule-Editor`, `MultiValue`, with screenshots). Decisions:
[policy/adr-policy.md](../../decisions/0024-policy.md).

## 1. The brief's "current state", checked

| Claim | In the code |
| --- | --- |
| 77 fields with `widget=list` render as a textarea "one per line" | True: 77 fields in `internal/model` (list: [list-fields.md](list-fields.md)); `widget()` in `config.js` (the `field.list` branch) draws `<textarea placeholder="one per line">`. |
| A second variant asks for "key=value, one per line" | True: `type: map` with `widget=key-value`, used by `labels` (every kind's Meta) and the middleware's `settings`. A third text box asks for JSON (`overrides`, `widget=override-list`). `FenceDevice.options` is a `widget=list` field whose values are `key=value`. |
| `FilterRule` matches one source and one destination zone, addresses, services, protocol, states, tunnel | True (`internal/model/entities.go`). `source` and `destination` are already `[]Match` (object or literal, with `negate`), so the address part of the From and To blocks exists. |
| No interface match, no direct location match | True. Countries only through an alias of type `geoip`; AS numbers have no match at all, although the AS data is downloaded (`dbip-asn-lite`, `iptoasn`). |
| `direction` (`in`, `out`, `forward`) splits the rule base into three tables | True: `rules.js` keys sections by `direction|source_zone|destination_zone` and titles them "Traffic to this firewall", "Traffic through", "Traffic from this firewall". |

Already there, and reused:

* **Per-value validators.** Every list field already validates each value
  on the server (`dive,<rule>`); `internal/model/validate.go` has a table of
  rules with a description and, where one exists, a JSON Schema pattern
  that the schema exports. Typed lists build on this; they do not start a
  second set of rules.
* **Old fields accepted for one release.** `FilterRule.UnmarshalJSON`
  already reads the schema-1 fields (`source_nets`, `ports`, ...). The
  From/To migration follows the same pattern, and the store's migrations
  run per `model.SchemaVersion` (now 3; `confstore/maint.go`, a test
  insists every version has one).
* **Run-time sets refreshed without a reload.** `fwrender.Elements` writes
  `flush set` and `add element` for the sets of run-time aliases (URL
  tables, GeoIP, identity, intelligence) in one transaction; the rules are
  not loaded again. Location and identity sets use the same path.
* **Country and AS data by default.** `dbip-country-lite`, `dbip-asn-lite`
  and `iptoasn` are "reference" sources in `internal/intel/catalog.go`,
  downloaded by default (ADR 0016); the intel index already answers
  networks per country for GeoIP aliases (`confcore.go` skips the feed when
  the index has the geo kind).
* **Components.** ObjectPicker, ObjectPill, SideSheet and ZoneMatrix are in
  the guide; the rule editor's match picker already makes chips of objects
  and literals.
* **Rule table views.** `rules.js` already has "By zone pair", "In order"
  and "Zone matrix", drag to reorder (numbering a direction ten apart), the
  shadowed and never-matched flags, and the policy lookup.

## 2. List fields

All 77, with the type each would get, are in
[list-fields.md](list-fields.md): address 32, text 15, port-range 8,
server 7, domain 6, fqdn 4, and one each of email, indicator, key-value,
"by the alias type" (alias entries) and ObjectPicker (a service group's
built-in services, which are references). 16 are ordered. 24 fields allow
more than 20 values.

The brief's types do not cover four kinds of value the fields hold; the
ADR (P1) proposes `server` (DNS upstream, NTP server, host:port,
host-or-address: one type with the field's validator) and `indicator`
(an intelligence source's local entries: address, network, domain or URL
per value), and keeps the rest (`community`, IPS rule selectors, IPsec
proposals, scopes, tags) as `text` with their validator.

## 3. Everything that reads `direction`, `source_zone` or `destination_zone`

| Where | What it does with them |
| --- | --- |
| `internal/model/entities.go` | `FilterRule.Direction` (required), `SourceZone`, `DestinationZone`. |
| `internal/model/policysets.go` | `PolicySetInstance` places a set with a direction and two zones; its rules are expanded into `FilterRule`s with them (line 73). |
| `internal/fwrender/render.go` | Rules go to `input`, `forward` or `output` by `direction`; `zoneMatch` writes `iifname @z_…` for the source zone (not in `output`) and `oifname @z_…` for the destination zone (not in `input`). A zone an input rule names as destination is therefore ignored, as is an output rule's source zone. |
| `internal/policylookup/lookup.go` | The query has a direction (default forward; `in` when the destination is the node); rules of another direction are skipped; zones are checked per side unless the direction rules that side out. |
| `internal/diagnose/diagnose.go` | Works out the direction from the route (to the node, from the node, through) and asks the policy lookup. |
| `internal/confapi/lookup.go` | The zone matrix (`GET /api/v1/zone-matrix`): every zone pair and every zone to the node, through the lookup. |
| `internal/confapi/impact.go` | A change's impact replays connections through the lookup with their direction and sorts by it. |
| `internal/engine/firewall.go` | The running view (`RuleView`) carries the direction and the zones' names (TUI, CLI, Web UI). |
| `internal/engine/fwlog.go` | A logged packet's chain comes from its rule's direction. |
| `internal/lbrender/hints.go` | Load-balancer hints look for accept rules with direction `in` and the listener's source zone. |
| `internal/tui/tabs.go`, `cmd/testudo/firewall_cmd.go` | Print the direction column. |
| `internal/anomaly/correlate.go` | Does not read them: a change is correlated by kind, object and time. Interfaces and locations add nothing it must know. |
| `rules.js` (24 places) | Sections, "+ after", reorder within a direction, shadowing (`covers` compares directions), similar rules, the matrix's hit counts. |
| `wizards.js` (17) | Port forward and new segment wizards write `direction` and the zones of the rules they make. |
| `config.js` (12), `app.js` (5), `diagnose.js` (1), `empty.js` (1) | The rule form, the dashboard's rule lists, Diagnose's link to a rule, an empty state's wording. |
| Schema files (`openapi.json`, `ui.json`, `fingerprints.json`) | Generated from the model. |

Interfaces belong to zones in the model (`Interface.Zone`, one zone per
interface; `WGTunnel.Zone` likewise); `fwrender` renders each zone as a
named set of interface names (`@z_<zone>`), so interface narrowing is an
intersection with those sets.

## 4. `geoip` aliases used in rules

In the code, a `geoip` alias is a run-time alias: `fwrender.dynamic`
keeps it a named set, the intel index (or the MaxMind feed) fills it, the
policy lookup answers "depends on run-time content" for it
(`lookup.go`, the dynamic alias case). Which aliases a deployment has, and
which rules use them, is data, not code: the migration lists them (P2) and
the rule editor offers "Convert to location" for each. On the dev console
there are none.

## 5. Where the drafts and the code or the guide differ

| | Draft | Code or guide | Proposal |
| --- | --- | --- | --- |
| D1 | "order counts within each section" | nftables evaluates a chain's rules in one order; a rule from "Any zone" and a rule from "Mgmt" to This firewall are in the same chain, so order counts between sections that share a zone | Keep one order per chain (P4); the note says "within each section and between sections that share a zone", and the table marks a rule that a rule of another section shadows. |
| D2 | Sections like "Any zone › This firewall" hold rules from different zones | A section is one pair of zone sets | Sections by the exact From and To zone sets; "Any zone" only for empty sets (P4). |
| D3 | Rule 21 "Owned by Network services" | Generated rules have `owner` | As drafted. |
| D4 | Location picker "connections to DMZ today" per country | Flows carry the remote side's country when enrichment runs (`flows.Flow.Country`), not per side and not the AS | Counts from the flow store by country; AS counts looked up from the intel index at query time (P3); the picker says when nothing is known. |
| D5 | "Allow + inspect" | The IPS queues the forwarded traffic of its policy's zones (`fwrender` `ips`), not per rule; the actions are accept, drop, reject | A fourth action `inspect` renders the rule's accept as `queue` to the IPS when it runs, else as accept with a finding (P2). |
| D6 | MultiValue recipients mix email addresses and directory groups | `summary_mail_to` is `[]email` | Email only for now; directory groups as recipients need the identity work (prompt 11). |

## 6. Size and cost

* Location sets: a country is up to ~60,000 IPv4 networks (US, before
  merging); `auto-merge` interval sets keep the kernel's share small.
  Sets are shared by content, so ten rules with "DE, AT" use one pair of
  sets.
* The impact preview replays the last 24 h of flows through the lookup,
  as the change impact does today; it is bounded by the flow store's
  retention and runs on demand.
