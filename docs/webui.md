# The web console

The console is a client of `/api/v1` (the model, changes, status) and
`/api/live` (pushed live views). Everything it changes goes through the
model's change path: a draft, its difference, a commit, a confirmation
within 60 seconds or the rollback. It runs offline, without a build step,
under a strict Content-Security-Policy. Libraries and structure:
[ADR 0005](adr/0005-console-libraries.md).

## Principles

* **Visibility first.** The network quality grade, live flows, the Sankey
  and the topology stay at the front; every object shows what it does now
  (hits, state, last use) next to how it is configured.
* **One pattern for every object.** A list and a detail with the same
  tabs (Overview, Configuration, References, Live, History), the same
  actions, the same pills.
* **The system carries the complexity** (Tesler): defaults, suggestions of
  existing objects, wizards that make several objects as one change.
* **Visible state** (Nielsen): the pending change and its countdown, drift,
  health, who is signed in and what they may do, are always in sight.
* **Nothing hidden by permission**: what a user may not do is shown
  disabled with the reason.
* **Accessible**: keyboard everywhere, visible focus, colour never alone
  (severity has an icon and a word), WCAG 2.2 AA contrast in light and dark.

## Look

The console is the TUI's sibling and looks like it. The rules, all in
`internal/web/assets/app.css` (tokens for both themes at the top):

* **Sections are framed like the TUI's panels**: a rule with a corner
  tick, the title set on the rule, the section's tools at its right end.
  No boxed cards, no shadows on the page; only what floats (menus,
  dialogs, toasts) is raised.
* **Colour means state.** Controls, selection, focus and the brand are
  ink. Green, amber and red are ok, warning and failure; blue draws data.
  A healthy screen is nearly monochrome: what is coloured needs a look.
* **States are square LEDs** before a word (port lights), not tinted
  pills. Critical is the one state that fills.
* **Figures are readouts**: label, figure in the condensed face, one line
  of context, a vertical rule between them. A zero or "none" is drawn
  quiet.
* **Type**: IBM Plex Sans Condensed for titles, navigation, column heads
  and figures; IBM Plex Sans for prose and forms; IBM Plex Mono only for
  what a machine reads (addresses, ports, keys, IDs). Sentence case,
  no tracked capitals, no middle-dot strings.
* **One control height** (30 px, 26 px compact); radii by what a thing
  is: 3 px controls, 6 px floating surfaces, none for sections.

## Where each object lives

The navigation is by task. Every kind of the model has exactly one page;
the pages with live views come first in their group.

| Group | Page | Kinds and views |
| --- | --- | --- |
| Monitor | Dashboard | grade, KPI tiles |
| | Topology | zones, interfaces, sites, tunnels (live) |
| | Flows · Devices · Talkers · Alerts · History · Health · Probes · TCPDump | live views |
| Policy & objects | Firewall | `firewall_policy`, `filter_rule` (rule table by zones), `zone` |
| | NAT | `nat_rule` |
| | Objects | `alias` |
| | IPS | `ips_policy`, `ips_rule_source`, `app_rule` |
| | Early drop | `xdp_filter` |
| Threat intel & services | Intelligence | `intel_source`, catalogue and lookup |
| | Services | the service catalogue (built in, read-only) |
| | DNS filtering | `dns_resolver` (its filtering) |
| Network | Interfaces | `interface`, `bond`, `bridge`, `vlan`, `pppoe`, `dhcpv6_client` |
| | Routing | `route`, `gateway`, `policy_route`, `bgp_neighbor`, `ospf_area`, `vrf`, `path_policy` |
| | DHCP & DNS | `dhcp_scope`, `dhcp_relay`, `router_advert`, `dns_record`, `ntp_service` |
| VPN & fabric | WireGuard | `wg_tunnel`, `wg_peer` |
| | IPsec | `ipsec_tunnel` |
| | Fabric | `fabric` |
| Load balancing & ingress | Services | `lb_service`, `lb_backend_pool`, `lb_router`, `middleware` |
| | Certificates | `certificate` |
| Identity & access | Users | `user`, `group`, `role`, `api_token` |
| | Sign-in | `oidc_provider`, `saml_provider`, `ldap_directory`, `radius_server`, `tacacs_server` |
| | Access | `access_resource`, `access_policy`, `access_grant` |
| | Guests | `captive_portal`, `voucher_batch` |
| | Users on the network | `radius_accounting` and the identity map |
| Integrations | Integrations | `log_export`, `snmp_agent`, `snmp_user`, IPFIX, MaxMind, Sentry, Guacamole (node settings) |
| System | Cluster | `site`, `cluster_node`, `ha_pair`, `fence_device`, `rollout_policy` |
| | Changes | change sets, history, audit |
| | Settings | `node_settings` |

## The context bar

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ ☰  Firewall › Rules      [scope: all sites ▾]  [ Search  Ctrl K ]            │
│                     ● 2 changes pending · confirm in 0:47 [Diff] [Confirm] [Roll back] │
│                                               ● healthy   alice · admin  ◐ ⇅ │
└──────────────────────────────────────────────────────────────────────────────┘
```

Search finds objects by name, address or port across every kind, pages,
and the addresses of live flows. ◐ switches light and dark, ⇅ comfortable
and compact; both are kept per browser.

## The object pattern

```text
List                                              Detail (drawer or page)
┌ Aliases ───────────── [filter… ] [Columns ▾] [+ New] ┐  ┌ alias  office-nets ─────────────┐
│ ☐ Name         Type     Entries      Used by  State   │  │ Overview Configuration References│
│ ☐ office-nets  network  10.1.0.0/16  4 rules  active  │  │ Live History                     │
│ ☐ dmz-hosts    host     3            1 rule   pending │  │  Used by: ▸ rule allow-web       │
│ …  (virtualised, 10,000+ rows)                        │  │           ▸ nat publish-web      │
│ [Disable] [Delete] [Export CSV/JSON]  (with selection)│  │  Uses:    –                      │
└───────────────────────────────────────────────────────┘  │  [Edit] [Clone] [Delete…]        │
                                                           └──────────────────────────────────┘
```

* Delete shows what refers to the object first; a referenced object
  cannot go until the references do.
* Objects appear everywhere as pills: type, name, a card with key facts
  on hover, the detail on click.

## The rule table

```text
┌ Rules ─ [lan → wan ▾] [Policy lookup: src __ dst __ port __ (Find)] ────────────┐
│ ▾ lan → wan                                                                     │
│ ≡ 10  allow-web   office-nets → any   tcp 80,443   accept  log  12,401  2s ago ▁▃▅│
│ ≡ 20  block-smb   any → any           tcp 445      drop         0      never   ⚠ │
│ ▾ wan → dmz                                                                     │
│ ≡ 30  publish     any → web-1         tcp 443      accept       880   now  NAT ↗  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

Rules are grouped by source and destination zone; a rule that never
matched is flagged, a disabled one is greyed out, a rule a NAT rule leads
to shows it. The policy lookup answers which rule a connection meets
first.

## Wizards

```text
① What  ──  ② Where  ──  ③ Who may  ──  ④ Summary
```

Each step validates on its own and proposes existing objects; the summary
lists every object to be made with its references and the difference; the
result is one change, committed and confirmed as one.

## The dashboard

```text
┌ Network quality  A  ─────────────┐ ┌ Throughput ┐ ┌ Drops ┐ ┌ Sessions ┐
│ latency · loss · DNS · WireGuard │ │ ▁▂▃▅▇ 1.2G │ │ 31/s  │ │ 12,409   │
└──────────────────────────────────┘ └────────────┘ └───────┘ └──────────┘
┌ Tunnels 4/4 ┐ ┌ HA active ┐ ┌ Certificates: 1 expires in 9 d ┐ ┌ Conntrack 7% ┐
```

Every tile opens the page behind it; tiles can be hidden and ordered, per
user.

## What is built

| Part | Where | What it does |
| --- | --- | --- |
| Shell | `shell.js`, `shell.css` | navigation by task; search over pages, objects and addresses (Ctrl K); the pending change with its countdown, confirm and roll back; light, dark and the system's; comfortable and compact (kept per browser) |
| Object pattern | `config.js` | every kind's list and detail; the detail's tabs Overview, Configuration, References (pills of what it uses and what uses it), History (its records, with revert); a delete that names what still uses the object and wants its name typed |
| Rule table | `rules.js` | rules by direction and zone pair, in order, with source, destination, service, action, log, hits and a sparkline of recent hits; rules that never matched, disabled ones and ones behind a broader rule are flagged; the destination NAT that leads to a rule is shown; rows are dragged to reorder (one change that numbers the direction's rules ten apart); the policy lookup points at the rule a connection meets |
| Topology | `topology.js` | sites, nodes, zones, interfaces and tunnels with Cytoscape; this node's links carry their throughput and turn red on errors; filter by site; a click opens the object |
| Wizards | `wizards.js` | a port forward (NAT and filter rule, the sources from existing aliases or networks) and a new network segment (VLAN, zone, interface, DHCP, the way out), each step checked, the summary with the plan, applied as one change |
| Dashboard | `dashboard.js` | tiles of the pending change, the cluster, tunnels, certificates and the connection table that open their page; every tile can be hidden and moved, per user |
| Integrations | `config.js` | a card per integration: state, last transfer, last error, where its data goes, where to configure it |
| Service catalogue | `config.js` | the built-in service names, read-only |

API the console added: `GET /api/v1/{kind}/{id}/uses`, `GET
/api/v1/history?kind=&id=`, `GET /api/v1/policy-lookup`, `GET
/api/v1/services/catalog`.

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
* Virtualised tables for lists of tens of thousands of objects.
* Wizards for publishing a service, egress, load balancing, site-to-site
  and remote-access VPN, and threat protection.
* A heatmap of rule hits and one time cursor shared by the charts and the
  replay.

## Tests

* Go tests for every endpoint the console uses (`internal/confapi`).
* `scripts/ui-smoke.mjs`: a Playwright walk over the main paths
  (navigation, search, an object's detail and its references, the rule
  table and the lookup, a wizard to its summary) in light and dark, with
  screenshots; run it against a console with `npx playwright` (see the
  file).
