---
type: Architecture Decision
title: "ADR: list inputs, granular rules, one rule base (prompt 10, step 2)"
description: "Decision. widget=list takes a type: ui:\"widget=list,list=<type>\", plus ordered where the service uses the order. Types: port, port-range, address, domain, fqdn, email, asn, text, and two the fields need that the brief does not name:…"
generated: { by: docs-agent/1, at: 2026-11-24T15:06:07Z }
---

# ADR: list inputs, granular rules, one rule base (prompt 10, step 2)

Status: **approved 2026-11-24** (P1–P6 as written; see "Answers at
approval" at the end). Context: the audit
[../policy-matching.md](../development/design-system/policy-matching.md), the field list
[../list-fields.md](../development/design-system/list-fields.md) and the drafts beside this file.
Where a draft and the design
guide disagree, the guide wins (audit §5).

## P1. Typed list fields, one set of rules on both sides

**Decision.** `widget=list` takes a type: `ui:"widget=list,list=<type>"`,
plus `ordered` where the service uses the order. Types: `port`,
`port-range`, `address`, `domain`, `fqdn`, `email`, `asn`, `text`, and two
the fields need that the brief does not name: `server` (a DNS upstream,
NTP server, host:port or host-or-address: what is accepted is the field's
validator) and `indicator` (address, network, domain or URL per value).
The type decides how a value is shown and normalised; the existing
per-value validator (`dive,<rule>`) stays what the server accepts. The
schema exports both, the console checks each value with the same rule as
the server, and a shared file of good and bad values per rule runs in
the Go tests and in the browser test so the two cannot drift.

The server answers a bad list with one error per value
(`field[3]: 70000 is not a port; ports are 1–65535`), which the
ListInput shows on that chip. Normalising happens in the console
(255.255.255.0 → /24, upper case → lower case, IDN → punycode shown next
to the name, `0010` → `10`); the server stores what it validated and
does not rewrite. Names next to values come from data the console
already has (service catalogue for ports, hosts for addresses, users for
email addresses).

A list that holds references becomes an ObjectPicker (a service group's
built-in services); alias entries take their type from the alias type
(address, port-range, the country picker for `geoip`, the user and group
picker for `identity`, URL for `url_table`). `labels` and the
middleware's `settings` become the key-value editor; so do the fence
agent's options, which move from `[]string` of `key=value` to a map
(migration with the schema bump of P2). `overrides` (a JSON text box)
stays out of this prompt.

A test fails when a `widget=list` field has no `list=` type, and when
the console's assets contain "one per line".

**Costs / rules out.** The console carries a JavaScript twin of each
validator (about 15); the shared vector file is what keeps them honest.

## P2. From and To blocks, and the migration

**Decision.** `FilterRule` gets two symmetric blocks:

| From | To |
| --- | --- |
| `from_zones` (zones; `this-firewall` is a built-in zone) | `to_zones` |
| `from_interfaces` (optional) | `to_interfaces` (optional) |
| `from_addresses` (today's `source`: objects and literals, negation) | `to_addresses` (today's `destination`) |
| `from_locations` {`mode`: include or exclude, `countries`, `regions`, `asns`} | `to_locations` |
| `from_identities` (users, groups, devices, any signed-in user; prompt 11) | – |

`services`, `protocol`, `states`, `tunnel`, `log`, `rate_limit`, `mark`,
`ends_at`, `syn_proxy`, `owner`, `tags`, `ticket` stay. `action` gains
`inspect` (allow and hand to the IPS: the accept renders as `queue` to
the IPS while it runs, else as accept, and the rule shows a finding).

"This firewall" is not a model object: it is a reserved reference
(`{"ref": "this-firewall"}`) the picker offers in either block. A zone
named so cannot be created.

Validation: an interface must be in one of the block's zones, or the
block's zones are empty; This firewall may not be on both sides; To
interfaces are refused when To is This firewall, and From interfaces
when From is This firewall (the kernel has no such interface there).

**Migration** (schema 3 → 4, in `confstore/maint.go` like the ones
before; policy set instances too):

| Old | New |
| --- | --- |
| `direction: in`, `source_zone: S` | `from_zones: [S]`, `to_zones: [this-firewall]` |
| `direction: out`, `destination_zone: D` | `from_zones: [this-firewall]`, `to_zones: [D]` |
| `direction: forward`, `source_zone: S`, `destination_zone: D` | `from_zones: [S]`, `to_zones: [D]` (empty stays empty) |
| `source`, `destination` | `from_addresses`, `to_addresses` |

An input rule's destination zone and an output rule's source zone were
never rendered (audit §3); the migration drops them and writes a note
into the rule's history, so the kernel's rules stay the same. A test
renders every rule of the golden files before and after the migration
and compares the nftables text.

The API accepts the old fields for one release (as `UnmarshalJSON`
already does for schema 1) and answers with a `Deprecation` header and
a warning naming the new fields. `geoip` aliases keep working; a rule
that uses one shows "Convert to location", which moves the countries
into `from_locations` or `to_locations` in one change.

**Costs / rules out.** Every reader of the old fields changes in one
release (audit §3: 11 Go places, 6 assets, the TUI and the CLI).

## P3. Locations: countries, regions, autonomous systems

**Decision.** A location selection names countries (ISO 3166-1
alpha-2), regions and AS numbers (`AS14061`), with include or exclude
per block. Regions are model objects (`geo_region`: a name and a list of
countries), global, with built-in ones written on first start (the
seven continents, EU, EEA, EFTA, Schengen, DACH, Benelux, Nordics) and
editable like any object; a rule refers to a region,
so changing the region changes every rule that uses it.

Networks come from the intel index (the default `dbip-country-lite`,
`dbip-asn-lite` and `iptoasn`; MaxMind when configured). Each distinct
selection is one named set per family (`loc4_<hash>`, `loc6_<hash>`,
interval, auto-merge), shared by every rule with the same selection,
filled through the existing run-time path (`fwrender.Elements`: flush
and add in one transaction) when the data or a region changes, without
loading the rules again. An address with no known country is in no
set: an include does not match it, an exclude (`saddr != @set`) does;
the editor says so under the picker. While the data has never been
downloaded, a rule with locations is rendered but matches nothing on
that side, and the rule shows why.

The picker shows each country's connections of the last 24 hours to
the block's zones (from the flow store's country) and the data source
with its date.

**Costs / rules out.** City or region-of-country matches; a country
whose data has never arrived does not match.

## P4. One rule base: chains, order, sections

**Decision.** The kernel chain follows from the zones: To This firewall
→ `input`, From This firewall → `output`, anything else → `forward`. A
rule whose To names This firewall and other zones is rendered in
`input` and in `forward`. "Any zone" (an empty block) means every zone
except This firewall, so an old forward rule without zones stays a
forward rule.

Order stays one sequence per chain, as the kernel evaluates it; the
migration keeps every number. The table shows **sections by the exact
From and To zone sets** (so "Mgmt › This firewall" and "Any zone ›
This firewall" are two sections), sorted by their first rule's number,
each marked To this firewall, Through or From this firewall. The one
note at the top says that order counts within a section and between
sections that share a zone, and a rule shadowed by a rule of another
section is flagged as today. Moving a rule into another section asks
first and changes its zones in the same change. Each section ends with
the default it falls to (the zone's default action, or the policy's),
read-only.

The segmented filter (All traffic, Through, To this firewall, From this
firewall) filters the one table and is kept in the address. The draft's
"order counts within each section" alone would be untrue (audit D1);
per-zone-pair chains would make it true but change every rendered
ruleset and break the "same output" migration, so they are not chosen.

**Costs / rules out.** An operator still has to read numbers across
sections that share a zone; the table helps by flagging shadowing.

## P5. Interfaces and pills in the table

**Decision.** From and To interfaces render as `iifname` and `oifname`
with an anonymous set of the interfaces' device names (VLAN, bond,
bridge, tunnel and WireGuard devices alike), next to the zone's set
when both are given. The table's From and To columns show zones,
interfaces, addresses, countries (ISO code and name), regions, AS
numbers and identities as ObjectPills; an exclusion is dashed with
"not". Search matches all of them, and "Country: Germany" or
"Interface: eth0" become filter chips.

## P6. The editor and everything that reads rules

**Decision.** The rule editor is the SideSheet of the draft: the
sentence "In words" at the top, built from the fields as they change
(one function, also used by the TUI and the CLI); the action as a
segmented control; From and To as two equal blocks; Service; the
impact line (the last 24 h of flows through the policy lookup with the
rule as edited: what still matches, what would now fall to another rule
or the default, "Show them" opens Traffic filtered); and one disclosure
"Schedule, logging, rate limit, connection states, tunnel, expiry".

The policy lookup, zone matrix, Diagnose, change impact, firewall log
(chain from the rule's zones), load-balancer hints, the wizards and
policy sets are moved to the blocks in the same release; the lookup and
Diagnose name the interface and location that decided, and the log and
flow views show the country of both sides of a match.

## Order of work (after approval)

1. ListInput and its variants in the guide (README, preview, types).
2. `list=` types, the shared validator vectors, per-value errors; the 77
   fields and the key-value fields.
3. From/To model, schema 4 migration, API compatibility, golden
   round trip.
4. `fwrender`: chains from zones, interface sets, location sets and
   regions, refresh without reload.
5. The one rule table.
6. The rule editor with the sentence and the impact line.
7. Policy lookup, zone matrix, Diagnose, logs, wizards, policy sets.
8. Tests as the brief lists them; screenshots next to each draft, light
   and dark.

## Answers at approval (2026-11-24)

1. P1–P6 approved as written, with the two extra list types `server` and
   `indicator`.
2. P4: one order per chain; sections by exact zone sets; the kernel's
   rules unchanged by the migration.
3. P3: more built-in regions than EU, EEA and DACH. None were named, so
   the built-ins are the seven continents, EU, EEA, EFTA, Schengen, DACH,
   Benelux and the Nordics, all editable; political lists (sanctions,
   alliances) are left to the operator.

## As built (2026-11-24)

P1 to P6 are built in the order above. Where the build differs from the
text, or stops short of it:

**P1.** The 77 fields carry their type (`list=`, `ordered=yes`); schema
generation refuses `widget=list` without one, and `internal/web` refuses
"one per line" in the console. Beyond the brief's types: `server`,
`indicator`, `alias` (an alias's entries take the alias's type and are
redrawn when it changes), `kv`, and `country` (a list whose rule is
`country`: a rule's locations, a region). The server now checks alias
entries by type too (`Alias.Rules`: host and network addresses, ports,
two-letter countries in either case, identity names), which it did not
before. A list value's error names the value (`field[3]`, `value`), and
the console marks that chip. A service group's built-in services are an
ObjectPicker over the catalogue (`widget=catalog-picker`). The fence
agent's options keep their stored form (`key=value` strings) behind the
key-value editor: no data moved, unlike the text. `overrides` (JSON)
stays as it was. Shared vectors: `internal/model/testdata/listvalues.json`
(`model.TestListValues`, `scripts/listvalues.mjs`, run from `go test`
when node is installed).

**P2.** As written, with `Locations` {mode, countries, regions, asns}.
`inspect` queues to the IPS in the forward chain when it runs inline and
accepts otherwise; the rule does not yet show a finding when there is no
IPS. The API answers an old-form request with `Deprecation: true` and a
`Warning` naming the fields. `TestSchema3RulesRenderTheSame` renders rules
of every direction and zone combination with the code before the change
(`fwrender/testdata/schema3.nft`) and after the store's migration: the
same text. **Not built:** "Convert to location" for rules that use a
`geoip` alias; `from_identities` (prompt 11).

**P3.** Location sets are `loc4_`/`loc6_` and 12 hex digits of the
selection's key, one pair per distinct selection, declared with the other
sets and filled from the intel index's country and AS records; new data
changes only their content, which the stage flushes and fills without
loading the rules (`TestLocations`). Regions are the kind `geo_region`;
fourteen are written through the default-data ledger on every
installation, fresh or not (they change nothing until a rule names one),
and one the operator deletes is not written again. **Not built:** the
picker's tabs with each country's connections of today and the data
source's date; the editor takes countries in a ListInput that names them,
regions and AS numbers in their own fields.

**P4.** As written. Generated rows (the defaults and what other objects
add) are in a "Before the rules" and an "After the rules" group of the
one table, each marked with its traffic, not inside the zone sections.
Each section closes with what its traffic falls to: the output policy
from This firewall, default-deny when the policy says so, else the
source zone's default.

**P5.** As written. One zone without interfaces still renders as its
named set, so existing rules render as before; several zones or narrowed
zones render as one anonymous set of device names.

**P6.** The editor lays the generic form out (`ruleEditor` in config.js):
sentence, segmented action, From and To blocks, Service, impact line,
then name and notes, then the disclosure. The impact line
(`POST /api/v1/rule-impact`) replays the flows of the last 24 hours
(the side with the lower port taken for the server; the connections
tracked now when there is no flow history), each distinct connection once
and weighted, at most 1,500 distinct ones, so it answers in about a
second; "Show them" lists examples in place. The policy lookup decides
locations when it can locate the address (`Query.Locate`, the intel
index) and says what decided (`because`), which the lookup box and
Diagnose show; the zone matrix keeps interfaces and locations as
conditions. The live firewall log shows both sides' countries. **Not
built:** the countries in the log store's history search; "Show them"
opening Traffic filtered.

Tests: `TestListValues`, `TestListValueErrors`, `TestAliasEntriesByType`,
`TestListValuesInTheConsole`, `TestNoOnePerLine`,
`TestSchema3RulesRenderTheSame`, `TestChainsFromZones`,
`TestInterfacesNarrowTheirZone`, `TestLocations`,
`TestLookupInterfacesAndLocations`; `scripts/ui-policy.mjs` (22 checks:
the ListInput by keyboard and paste, the one table with its filter in the
address and a country search, the editor's sentence and impact line);
screenshots `screenshots/built-*.png` next to the drafts, light and dark.
