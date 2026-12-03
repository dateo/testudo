---
type: Reference
title: "The console: what is built, laws, words and tests"
description: "What the web console has built and where, which law of UX each page applies, what is still open, the words it uses for one thing each, and how it is tested."
status: stable
tags: [development, reference]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# The console: what is built, laws, words and tests

Part of [the web console](../features/console.md).

## What is built

| Part | Where | What it does |
| --- | --- | --- |
| Shell | `shell.js`, `shell.css` | navigation by task; search over pages, objects and addresses (Ctrl K); the pending change with its countdown, confirm and roll back; light, dark and the system's; comfortable and compact (kept per browser) |
| Object pattern | `config.js` | every kind's list and detail; the detail's tabs Overview, Configuration, References (pills of what it uses and what uses it), History (its records, with revert); a delete that names what still uses the object and wants its name typed |
| Rule table | `rules.js` | rules by direction and zone pair, in order, with source, destination, service, action, log, hits and a sparkline of recent hits; rules that never matched, disabled ones and ones behind a broader rule are flagged; the destination NAT that leads to a rule is shown; rows are dragged to reorder (one change that numbers the direction's rules ten apart); the policy lookup points at the rule a connection meets |
| Topology | `topology.js`, `topolayout.js` | the graph of `GET /api/v1/topology` (built by `internal/topograph` from the model and what the node observes), laid out in semantic ranks by `topolayout.js` (barycenter order, orthogonal routes in channel lanes, the 60-shape budget, focus, the search path) and drawn by Cytoscape exactly as computed; node tests in `jstest/topolayout.test.cjs`, the screen walk `scripts/ui-topology.mjs` against a console started with `--topology-fixtures` |
| Wizards | `wizards.js` | a port forward (NAT and filter rule, the sources from existing aliases or networks) and a new network segment (VLAN, zone, interface, DHCP, the way out), each step checked, the summary with the plan, applied as one change |
| Table | `table.js`, `datatable.css` | the one table of every list (see Tables) |
| Wizards | `wizards.js` | eight tasks, each one change (see Wizards) |
| Dashboard | `dashboard.js`, `charts.js` | attention strip, charts with baselines and change marks, top lists, layouts by role, tiles per user |
| Integrations | `config.js` | a card per integration: state, last transfer, last error, where its data goes, where to configure it |
| Service catalogue | `config.js` | the built-in service names, read-only |

API the console added: `GET /api/v1/{kind}/{id}/uses`, `GET
/api/v1/history?kind=&id=`, `GET /api/v1/policy-lookup`, `GET
/api/v1/services/catalog`, `GET/PUT/DELETE /api/v1/preferences/{key}`
(per user), `GET /api/v1/{kind}?with=used_by`, and `GET /api/series`
(the node's figures over time, recorded every 30 s and kept 15 days).

## Where each page applies which law

* **Jakob**: the rule table, objects and pending bar follow the consoles
  operators know (zone pairs, pills, commit and confirm).
* **Hick, progressive disclosure**: wizards ask three short steps; the
  detail opens on its form, the rest is a tab away.
* **Miller, chunking**: navigation in nine groups; forms in their groups;
  the rule table in zone pairs.
* **Fitts**: the primary action of a page (New, Apply, Confirm) is the
  large filled button at a fixed place.
* **Tesler**: wizards make the IDs, the references and the change set;
  the policy lookup works out zones from the interfaces.
* **Doherty**: lists and tabs show at once and fill in; the search keeps
  its index for a minute.
* **Nielsen**: the pending change is always visible; a delete names what
  it would break and wants the name; errors say what to do.

## Open

* Custom services and service groups as model kinds (the catalogue is
  built in today).
* The impact of a change counts connections; brokered sessions and
  access grants it would end are not named yet.
* Model pages fetch on every visit; a cache per kind with background
  refresh would make returning instant (M14).
* A heatmap of rule hits; the charts' cursor shared with Replay.

## Glossary

One word for one thing, in the console and the docs; a test
(`jstest/glossary.test.cjs`) fails on the words in the right column, and
the smoke walk fails when two pages or tabs share a name.

| Term | Means | Not |
| --- | --- | --- |
| filter rule (rule) | a rule of the rule table: match and action | policy rule, ACL |
| defaults | the `firewall_policy` object: default action, established, invalid, ICMP, management ports | policy |
| access policy | who may request access to a resource | policy |
| NAT rule | a translation | port mapping |
| object | anything of the model with an id | item, entity |
| alias | a named set of addresses, networks or ports, or filled from outside | group, set |
| user group | a group of users | group |
| zone | a named set of interfaces with a default action | segment |
| IPS signature / signature source | a Suricata rule / a feed of them | IPS rule |
| network services | DHCP, DNS, NTP, router advertisements, relay | services |
| load balancer service | an `lb_service` | service |
| change | one write to the model | edit, update |
| change set | changes prepared together, applied as one | draft, staging |
| change history | applied changes over time | history |
| replay | recorded capture sessions | history |
| apply | make changes live, with the countdown | save, commit, deploy |
| confirm | keep live changes | accept, approve |
| roll back | undo live changes | revert, undo |
| connection | an entry of the connection table | session, state |
| flow | observed traffic between two ends | connection |
| session | a signed-in user or a brokered access | connection |
| node | one Testudo host | device, box, appliance |
| kernel writes | this node's switch that lets Testudo change the kernel | netops writes |
| diagnostics | the kernel's raw state, read-only | running state |

## Tests

* Go tests for every endpoint the console uses (`internal/confapi`).
* `go test ./internal/web` runs the scripts' unit tests with Node
  (`internal/web/jstest`): filter terms, address and port matching, the
  view state in the address, formatting; no table rows written as HTML;
  the glossary.
* `scripts/ui-smoke.mjs`: a Playwright walk over the main paths
  (navigation, search, an object's detail and its references, the rule
  table and the lookup, a wizard to its summary) in light and dark; an
  object list by keyboard only (filter, open beside the list, back,
  reload); a live table under 50 updates a second keeping scroll,
  selection and selected text.
* `scripts/ui-shots.mjs`: every page in light and dark, for reviews
  (`docs/webui-audit.md`).
