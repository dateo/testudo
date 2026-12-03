---
type: Reference
title: "Web console: tables, live views, dashboard (concept)"
description: "Every page and every view state is a route, so back, forward, reload and a pasted link restore it (audit A1, M6):"
status: deprecated
tags: [moved]
timestamp: "2026-11-22T11:56:08Z"
generated: { by: docs-agent/1, at: 2026-11-22T11:56:08Z }
---

# Web console: tables, live views, dashboard (concept)

Status: accepted 2026-11-22 (live tables hold their rows while the
operator works in them; values in visible cells keep updating). Built on
[webui-audit.md](../audits/webui-audit.md) (what is wrong, by page) and
[ADR 0006](../../decisions/0006-console-tables-and-rendering.md) (how it is built).
The look of [webui.md](../../features/console.md#look) stays: colour means state, IBM
Plex, the TUI's panels, WCAG 2.2 AA.

## 1. Every page has an address

Every page and every view state is a route, so back, forward, reload and
a pasted link restore it (audit A1, M6):

```text
#/firewall                                  the rule table
#/firewall?q=zone:dmz port:443&sort=-hits   filtered and sorted
#/aliases?q=used:0                          unused aliases
#/aliases/3f2c…?tab=references              a detail, its tab
#/aliases?q=type:host&open=3f2c…            list with the detail beside it
#/live/flows?q=src:10.1.0.0/16&paused=1     a live view, paused
#/live/dashboard?range=24h                  the dashboard, last 24 h
#/live/firewall                             a section's running state
```

Filters, sort, the open row and the tab are in the URL. Column choice,
widths and density are per user on the server (they follow the user, not
the link).

## 2. The table

One module, `table.js`, for every list: object lists, live views, the
rule table, history, audit, leases, peers.

```text
┌ Aliases ───────────────────────────────────────────────────────────────┐
│ [ type:host ×  used:0 ×  search…              ] Type▾ Used▾  ⚙ ⇣  [Create alias] │
│ ───────────────────────────────────────────────────────────────────── │
│ ☐  Name ▲         Type   Entries                   Used by   Changed  ⋮ │
│ ☐  web-servers    host   10.9.0.10, 10.9.0.11      2 rules   2 h ago  ⋮ │
│ ☐  smoke-web      host   10.9.0.10                 —         5 d ago  ⋮ │
│ ───────────────────────────────────────────────────────────────────── │
│ 2 of 2                                                                  │
└─────────────────────────────────────────────────────────────────────────┘

with rows selected, the toolbar becomes the bulk bar:
│ 2 selected   [Add to change set] [Delete…] [Export]          Clear ×   │
```

**Toolbar, in this order:** filter field with chips; quick filters for
the kind (facets with counts: state, zone, site, type, has errors);
column chooser (⚙); density; export (CSV, JSON of the visible rows); the
primary action at the right ("Create alias").

**Filter tokens** (one grammar for the client and for the API's `q=`):

| Token | Means |
| --- | --- |
| `web` | free text over the visible columns |
| `zone:dmz` | field equals; for a reference, its name or id |
| `-zone:dmz` | exclude |
| `state:down,degraded` | any of |
| `src:10.1.0.0/16` | address fields match by prefix |
| `port:443` `port:1000-2000` | port fields match ranges |
| `hits:>1000` `age:<5m` | numbers and durations compare |
| `used:0` | objects nothing references |
| `"two words"` | quoted values |

Clicking a value in any cell offers **Filter to this** and **Exclude
this**; the token is added as a chip.

**Sort:** a header click sorts, a second click reverses, shift-click adds
a second key. Defaults per kind: operational lists by severity, then last
seen; objects by name; certificates by expiry; rules by their order.

**Columns** say something about the kind. Scope and Version are optional
columns, hidden by default. Examples:

| Kind | Default columns |
| --- | --- |
| alias | Name, Type, Entries, Used by, Changed |
| NAT rule | Name, Type, Match (zone, protocol, port), Translate to, Hits, Filter rule |
| WireGuard peer | Name, User, Tunnel, Address, Handshake, Rate in, Rate out |
| certificate | Name, Subject, Expires, Used by |
| user | Name, Source, Role, MFA, Last sign-in |
| flow (live) | Source zone, Source, Destination zone, Destination, Service, Rule, Rate, Bytes, Age |
| alert | Severity, What, Where, Since, State |

Columns can be shown, hidden, reordered and resized; the choice is saved
for the user.

**Rows are links.** The primary cell is an `<a href="#/aliases/{id}">`:
focusable, middle-click and "open in new tab" work. Keys: ↑ ↓ move, Enter
opens, Space selects, Shift+↑↓ extends, `/` focuses the filter, Esc closes
the detail. Row actions are in a ⋮ menu at the row's end, always visible.

**Primary–detail.** Opening a row shows the detail in a panel beside the
list; the list keeps its scroll and selection. The panel has the object's
tabs (Overview, Configuration, References, History); "Open full page"
when more room is needed. Creating a referenced object from a form
happens inside the same panel (a nested step with a way back), never as
a second modal (M1).

**Cells:**

* numbers right-aligned, tabular figures, with units: `1.2 Gbit/s`,
  `31 /s`, `4.1 GiB`; rates over a window, never totals since boot
* addresses, ports, keys and IDs in mono with a copy button on hover and
  focus
* long values truncated in the middle (`2a04:4540:…:11c6`), the full
  value on hover and focus, copyable (M7)
* times: relative ("4 min ago") with the absolute time and zone on hover;
  one absolute format, `2026-11-22 11:33:26 CET`; the zone is the
  browser's, switchable to UTC per user (M12)
* references as links with the kind in small type, as today

**States:** a skeleton of rows on the first load only; later loads keep
the old rows and show a quiet "updating"; empty says why and offers the
next action ("No NAT rules. Create a port forward"); filtered to zero
says so with "Clear filters"; an error says the cause and offers Retry.

**Scale:** windowed rendering (only visible rows plus a margin exist in
the DOM) above 200 rows; for kinds that can exceed 5,000 objects and for
history and logs, filtering, sort and paging run on the server with the
same token grammar (`?q=&sort=&after=&limit=`).

**Density:** comfortable and compact (today's switch); sticky header;
optional sticky first column; zebra rows for live tables wider than ten
columns.

## 3. Live views

* Rows are updated in place by key (the flow's five-tuple, the
  interface's name), never by replacing the body (F3).
* **Freeze:** while the pointer is over the rows, a row is selected or
  text in the table is selected, rows do not move, appear or disappear;
  values in visible cells still update in place. New rows wait: "12 new
  rows, show". Leaving the table applies them.
* **Pause** stops all updates; the toolbar shows "Paused at 11:42:07" or
  "Updated 2 s ago".
* A changed value is marked for one second with a quiet underline
  (none with `prefers-reduced-motion`).
* Sort is stable: rows are re-sorted at most every 2 seconds and never
  while frozen.
* From any row (⋮ and the cell menu): filter to this value; open the rule,
  NAT rule, zone, device or user behind it; capture this five-tuple; add
  the address to an alias; block it (a drafted rule in the rule table,
  through the normal change path).

## 4. What is live (M2)

One vocabulary and one place:

```text
draft        changes in a change set, not applied           Changes page
live         applied, rolls back unless confirmed in 0:57    the change bar
confirmed    permanent; a new change is needed to undo it    history
```

The per-page "Apply immediately / into a change set" select and its
sentence go away. A form's buttons say what happens: **Apply** (live, with
the countdown) and **Add to change set ▾** (pick or create one). The
change bar stays the one place to confirm or roll back.

A rule is drafted where it will land: "Create rule" adds an editable row
in the rule table at the position chosen (top of a zone pair, or after a
row), with what it shadows and what shadows it shown before applying
(M4). Zones come first in the rule form, direction is derived from them
where it can be (M5).

Before applying a change that removes or narrows access, the preview
lists what it affects: rules, connections seen in the last hour that
would stop matching, sessions that would end (M13).

## 5. Dashboard

```text
┌ Attention ─────────────────────────────────────────────── 24 h ▾  ↻ 11:42:07 ┐
│ ■ Tunnel site-b down                 since 11:02 (40 min)   Open tunnel     │
│ ■ Certificate web.example expires    in 9 days              Open certificate│
│ ■ Change 7 is live, not confirmed    rolls back in 0:41     Confirm         │
└─────────────────────────────────────────────────────────────────────────────┘
(all fine: one line) ■ All 14 checks fine. Last problem: tunnel site-b down 2 d ago, 4 min.

┌ Throughput by WAN ─────────────────────── Gbit/s ┐ ┌ Drops and blocks ─────────── /s ┐
│  ▁▂▃▅▇▆▅▄▃▂  ── now   ┄┄ same time yesterday     │ │ ▁▁▂▁▁▇▂▁  by reason             │
│        ▲ change 6 (alice: nat_rule web-in)      │ │        ▲                        │
└──────────────────────────────────────────────────┘ └────────────────────────────────┘
┌ Connections ─────────── % of table ┐ ┌ Latency and loss ───────── ms, % ┐
└────────────────────────────────────┘ └──────────────────────────────────┘
   one cursor across all four; markers for changes, failovers, restarts

┌ Top talkers ──────── rate ┐ ┌ Blocked sources ───── /s ┐ ┌ Rules by hits ──── /s ┐
│ 10.1.4.20   412 Mbit/s    │ │ 203.0.113.9   88 /s      │ │ publish-web   1.2 k/s │
└───────────────────────────┘ └──────────────────────────┘ └───────────────────────┘
┌ Topology ──── 3 sites, 1 link degraded ┐
└────────────────────────────────────────┘
```

* **Attention strip** first: only what is not fine, by severity then age:
  open alerts, tunnels down, HA degraded, no quorum, certificates within
  21 days, gateway loss or latency over threshold, a live unconfirmed
  change, failing intelligence sources, IPS drops above baseline, kernel
  drift, failed subsystems. Each line: what, where (a link), since (the
  absolute time on hover), one action. A new problem appears within one
  push.
* **One time range** (15 min, 1 h, 24 h, 7 d, custom) for every chart;
  **one cursor** shared by the charts (uPlot `cursor.sync`) and with
  Replay.
* **Four series**, each with unit, range and a baseline (same time
  yesterday, or last week for 7 d): throughput per WAN or zone; drops and
  blocks by reason; connections as % of the table; latency and loss of
  the quality grade's targets.
* **Markers** on every chart: confirmed change sets, HA failovers,
  service restarts; who and what on hover; a click opens the change.
* **Top lists**: talkers, blocked sources, rules by hits, applications,
  countries; each row opens the list it came from, filtered.
* **Topology map**, small, live state, opens the topology.
* Every widget: title saying what, unit, range, last update, a no-data
  state unlike zero, a drill-down that carries the filter. No widget
  without a decision behind it; cumulative totals since boot go.

**Roles**, as default layouts the user can change:

| Layout | Leads with |
| --- | --- |
| Network operations | attention, throughput, latency and loss, interfaces, topology |
| Security | attention, drops and blocks, IPS, blocked sources, countries, intelligence hits |
| Overview | attention, availability of WAN, tunnels and HA over 7 and 30 days as trackers, changes per day |

The layout is stored per user on the server, with "Reset to default".

## 6. Hierarchy instead of sameness (F6)

Three weights of section:

* **lead**: the one thing the page is for (the attention strip, the rule
  table, the flow table). No frame title of its own; the page title names
  it. Full width, first.
* **standard**: framed as today.
* **quiet**: context; collapsed under a disclosure, or in the side panel.

Page intros go. A "?" next to the page title opens a short popover with
the one thing to know and a link to the docs.

## 7. Glossary

Used everywhere in the console and the docs; a test fails on UI strings
that use a listed "not" word.

| Term | Means | Not |
| --- | --- | --- |
| rule | a filter rule: match and action | policy rule, ACL |
| NAT rule | a translation | port mapping |
| policy | the firewall policy object: default actions and logging | ruleset |
| object | anything of the model with an id | item, entity |
| alias | a named set of addresses, networks or ports | group, set |
| zone | a named set of interfaces with a default action | segment (except in the wizard's name) |
| change | one write to the model | edit, update |
| change set | named changes prepared together, applied as one | draft (as a noun), staging |
| apply | make changes live, with the countdown | save, commit, deploy |
| confirm | keep live changes | accept, approve |
| roll back | undo live changes | revert, undo |
| connection | an entry of the connection table | session, state |
| flow | observed traffic between two ends | connection |
| session | a signed-in user or a brokered access | connection |
| node | one Testudo host | device, box, appliance |

## 8. Copy rules

* Labels, not sentences. Buttons are verb and object: "Create rule", "Add
  source", "Apply", "Confirm".
* The same action keeps its name from button to message: "Apply" gives
  "Applied, rolls back in 1:00".
* Errors name what happened, where, and what to do, at the field or row
  that caused them: "Port 70000 is out of range (1–65535)", "Zone dmz is
  used by 3 rules; remove them first or pick another zone". No bare
  "failed".
* Structured data is rendered: the intelligence lookup becomes a result
  with sources, categories, confidence, the aliases and rules it matches
  and recent flows; snapshot and probe output become tables.
* Empty states say why and offer the next action.
* Sentence case, no filler, no "please", no exclamation marks.

## 9. API work

| Need | Endpoint |
| --- | --- |
| per-user preferences (columns, filters, dashboard layout, time zone) | `GET/PUT /api/v1/preferences/{key}`, stored with the user, replicated |
| server-side filter, sort, paging for big kinds, history, logs | `?q=&sort=&after=&limit=` on list endpoints, the token grammar of §2 |
| "used by" counts in lists | `used_by` count per object in list responses, or `?with=used_by` |
| time series with baselines | `GET /api/v1/metrics?series=&from=&to=&step=&baseline=1d` |
| change markers | `GET /api/v1/events?kinds=change,failover,restart&from=&to=` |
| attention strip | `GET /api/v1/attention` (one list, severity and since) and a live push |
| change preview | `POST /api/v1/changesets/{id}/preview`: affected rules, recent connections, sessions |

## 10. Order and tests

1. `table.js`, `keyed()`, filter tokens, URL state, with unit tests run
   in Node.
2. Object lists move to it (all model kinds; primary–detail).
3. Live views move off `innerHTML` and the old panes, one page at a time;
   a check fails on a new `innerHTML` write to a table body.
4. Dashboard: attention strip, time range, series with baselines,
   markers, layouts per user.
5. Copy pass over every page (glossary test, no bare "failed").
6. Hierarchy pass.

Playwright: every list by keyboard only; a live table at 50 updates per
second keeps scroll, selection and selected text; reload, back and a
pasted link restore filters, sort and the open detail; before and after
pictures with `scripts/ui-shots.mjs`.
