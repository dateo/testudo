---
type: Feature
title: "Dynamic lists"
description: "Dynamic lists: aliases, GeoIP regions and intelligence sources (threat lists, cloud ranges) that rules match against."
status: draft
tags: [console, objects]
resource: "testudo:console/live/intel"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
  - id: extdata
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/extdata-pages.js"
    title: "The external data pages"
  - id: fqdn
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/fqdn.go"
    title: "Names that follow their address"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Dynamic lists

Dynamic lists: aliases, GeoIP regions and intelligence sources (threat lists, cloud ranges) that rules match against.[^page]

# Why

Lists that change (a provider's ranges, a threat feed) should change rules without editing them.

# How to use it

1. Create an alias (hosts, networks, ports, URL tables) or a region.
2. Add an intelligence source; it is fetched, checked and replicated to every member. A source with terms of use (PeeringDB) is added only after you confirm them.
3. Open the tab External data for the catalogue of every data object: sources, operator lists, countries, AS and regions. Each has its own page (`#/data/<key>`) with its entries, updates, held-back versions, what uses it and its matches of the last 30 days.[^extdata]
4. Look up an address, network, domain or AS at `#/data/lookup?q=`; the sources list's lookup opens this page. It names the source of every fact and every list it checked.

# Where

| | |
| --- | --- |
| Navigation | Objects › Dynamic lists (`#/live/ov-lists`) |
| Tabs | Overview, Lists, Regions, Intelligence sources, External data (`#/data`) |
| Kinds of the model | [alias](../../model/alias.md), [geo_region](../../model/geo_region.md), [intel_source](../../model/intel_source.md) |
| Permissions | [`firewall.alias`](../../permissions/firewall.alias.md), [`firewall.geo_region`](../../permissions/firewall.geo_region.md), [`firewall.intel_source`](../../permissions/firewall.intel_source.md), [`firewall.extdata`](../../permissions/firewall.extdata.md) |

# DNS names in rules (alias type fqdn)

An alias of type **fqdn** lists DNS names (`phone.example.org`, another
home line's [dynamic DNS](../network/dynamic-dns.md) name); a rule that
names it matches what they resolve to now. Each name is asked again when
its answer's TTL runs out, at least every hour and at most every minute;
the alias's set is filled in place, with no reload and no confirmation
(the set's content is live data, the alias is the configuration). A name
that stops resolving keeps its last addresses for 24 hours, then the set
loses them and Alerts shows a WARN. The list's **Content** column shows
how many addresses the names have and which fail.[^fqdn] Wildcards
cannot be resolved and are refused.

# Limits and details

See also threat intelligence import and export.

Exporting a data object's entries needs `firewall.extdata:export`; every built-in role that reads has it. Hovering a data object anywhere in the console shows its preview card. Where the data comes from and under which licence is on `#/data/about`. Country and AS data come from intelligence sources only: a MaxMind integration of the node settings became `mmdb` sources on the first start of this version. See [ADR 0032](../../decisions/0032-external-data.md).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `extdata`: [The external data pages](https://github.com/dateo/testudo/blob/main/internal/web/assets/extdata-pages.js)
- `fqdn`: [Names that follow their address](https://github.com/dateo/testudo/blob/main/internal/engine/fqdn.go)

[^page]: The page
[^extdata]: The external data pages
[^fqdn]: Names that follow their address
