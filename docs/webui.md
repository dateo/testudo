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

## Where each object lives

The navigation is by task. Every kind of the model has exactly one page;
the pages with live views come first in their group.

| Group | Page | Kinds and views |
| --- | --- | --- |
| Monitor | Dashboard | grade, KPI tiles |
| | Topology | zones, interfaces, sites, tunnels (live) |
| | Flows · Devices · Talkers · Alerts · History · Health · Probes · TCPDump | live views |
| Policy & Objects | Firewall | `firewall_policy`, `filter_rule` (rule table by zones), `zone` |
| | NAT | `nat_rule` |
| | Objects | `alias` |
| | IPS | `ips_policy`, `ips_rule_source`, `app_rule` |
| | Early drop | `xdp_filter` |
| Threat Intel & Services | Intelligence | `intel_source`, catalogue and lookup |
| | Services | the service catalogue (built in, read-only) |
| | DNS filtering | `dns_resolver` (its filtering) |
| Network | Interfaces | `interface`, `bond`, `bridge`, `vlan`, `pppoe`, `dhcpv6_client` |
| | Routing | `route`, `gateway`, `policy_route`, `bgp_neighbor`, `ospf_area`, `vrf`, `path_policy` |
| | DHCP & DNS | `dhcp_scope`, `dhcp_relay`, `router_advert`, `dns_record`, `ntp_service` |
| VPN & Fabric | WireGuard | `wg_tunnel`, `wg_peer` |
| | IPsec | `ipsec_tunnel` |
| | Fabric | `fabric` |
| Load Balancing & Ingress | Services | `lb_service`, `lb_backend_pool`, `lb_router`, `middleware` |
| | Certificates | `certificate` |
| Identity & Access | Users | `user`, `group`, `role`, `api_token` |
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

## Tests

* Go tests for every endpoint the console uses.
* Playwright for the main paths (navigation, search, an object's detail,
  a change with its confirmation), with screenshots in light and dark.
