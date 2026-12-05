---
type: How-to
title: "Services and dynamic lists"
description: "Objects › Services & groups and Objects › Dynamic lists in the console: services, service groups, built-in services and templates; lists, regions, intelligence sources and external data, how rules use them, and what to do when a list fails to update."
status: draft
tags: [user-guide, services, aliases, intel, geoip]
sources:
  - id: objects
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/objects.go"
    title: "The service and service group kinds"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The alias and intelligence source kinds"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The console's object pages, built-in services and templates"
  - id: extdata
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/extdata-pages.js"
    title: "The external data pages"
  - id: store
    resource: "https://github.com/dateo/testudo/blob/main/internal/intel/store.go"
    title: "How lists are fetched, checked and kept"
  - id: regions
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/regions.go"
    title: "The regions shipped with Testudo"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Services and dynamic lists

Firewall rules read better when they name things: *HTTPS* instead of
`443/tcp`, *update-servers* instead of a dozen addresses, *eu* instead of
27 country codes. Two pages of the console hold these names:

- **Objects › Services & groups**: protocols and ports, alone or in
  groups.[^objects]
- **Objects › Dynamic lists**: sets of addresses, networks or ports,
  many of them filled and refreshed from outside: threat lists, cloud
  providers' ranges, country databases, DNS names.[^model]

Change a service or a list and every rule that names it follows. Hosts
and host groups are on their own page
([Devices, hosts and groups](devices-and-hosts.md)).

## Services & groups

The page has four tabs:

| Tab | What it is for |
| --- | --- |
| **Overview** | How many services there are, how many you defined, which ports are seen in traffic but not defined, and which services no rule uses |
| **Services** | Your services |
| **Service groups** | Named sets of services for one purpose |
| **Built-in services** | The port names Testudo knows already, read-only |

![Services tab, still empty: "No services yet. A service names ports and protocols, such as HTTPS on 443/tcp." with the button Create service](images/services.png)

### Create a service

1. Open **Services** and click **Create service**.
2. Give it a **Name** (`erp-api`).
3. Pick the **Protocol**: tcp, udp, tcp+udp, sctp, icmp, icmpv6 or any.
4. **Ports**: destination ports and ranges such as `8443` or
   `8000-8100`. For ICMP give an **ICMP type** instead (such as
   `echo-request`).
5. Optional: **Source ports** (empty matches any), **On hosts** (the
   servers it runs on, so that the service is one application on those
   servers: "erpapp01 erp-api 8443/tcp") and **Tags**.
6. Save and confirm within 60 s
   ([how a change is applied](getting-started.md#how-a-change-is-applied)).

You can also start from the **Overview**: **Seen in traffic, not
defined** lists ports that carry traffic but have no service, each with
**Add service**.

### Use a built-in service

**Built-in services** lists the names the console already gives ports in
flows, talkers and logs. **From** says where a name comes from: *Built
in* (the protocols that carry most traffic) or *IANA* (the official
registry, which names the rest). A service you define wins over both.[^page]

A service group can name built-in services directly. To change one or
bind it to hosts, open its row's menu and choose **Make a service of
it…**: the form opens filled in with its name, protocol and port.

### Group services

1. Open **Service groups** and click **Create service group**.
2. Add **Members** (services and other service groups) and
   **Built-in services** (names from the catalogue such as HTTPS or DNS).
3. Save and confirm.

The **Members** column counts the members and warns *used by nothing*
or *empty: it matches nothing*.

**From a template…** on the same tab makes a ready group for a common
purpose, in one change: *Infrastructure basics*, *Windows clients*,
*Linux servers*, *SSH from management*, *Printers*, *VoIP* and *IoT
devices*. The template's services become ordinary services (an existing
service of the same name is reused) and nothing updates them afterwards.

### How a rule uses services

In a filter rule, the **Services** field takes services, service groups,
lists of type *port*, or ports typed directly such as `8000-8100`, with
the rule's protocol ([Firewall rules and NAT](firewall-rules-and-nat.md)).

## Dynamic lists

The page has five tabs:

| Tab | What it is for |
| --- | --- |
| **Overview** | How many sources there are, how many update, how many records they hold, and a **Source health** table |
| **Lists** | Your lists (aliases): what rules name |
| **Regions** | Named sets of countries, such as `eu` or `dach` |
| **Intelligence sources** | Where outside data comes from: threat lists, providers' ranges, country and AS databases |
| **External data** | A catalogue of every list, range and reference source the node uses, with its publisher and freshness |

### Lists

![Lists tab: blocked-countries of type geoip with entry KP, and update-servers of type DNS names, both marked red with 0 entries and an error in the Content column](images/dynamic-lists.png)

**Create alias** asks for a **Name**, a **Type** and its **Entries**:

| Type | Entries | Filled from |
| --- | --- | --- |
| host, network | addresses and networks | what you type |
| port | ports and ranges | what you type |
| url_table | – (give a **URL** and **Refresh interval**) | the URL, one address or network per line |
| intel | selectors such as `country:DE`, `asn:3320`, `service:aws&region:eu-central-1`, `category:c2&confidence:80` or `source:<source>` | the intelligence sources |
| identity | user names and `group:<group>` | the addresses those users are behind now (RADIUS accounting, WireGuard peers, captive portal) |
| DNS names (follow their address) | DNS names | what the names resolve to now, asked again by their TTL |
| geoip | country codes | a country source of External data (for example geolite2-country) |

**Nested aliases** adds the content of other lists. The **Content**
column shows how many entries a list holds now and when it was last
filled, or the error that kept it empty; a list with an error is marked
red. In the screenshot both lists are empty: the demo node resolves no
names, and the demo has no country source for *blocked-countries* (type
*geoip*) to read. A *geoip* list fills from a country source of External
data; an *intel* list (`country:KP`) or a rule's locations do the same.

### Regions

A region is a named set of countries a rule's location can name. Testudo
writes a set on first start: `eu`, `eea`, `efta`, `schengen`, `dach`,
`benelux`, `nordics` and the continents.[^regions] They are ordinary
objects: change them, delete them, or click **Create region** for your
own (`sales-countries`). Changing a region changes every rule that names
it.

### Intelligence sources

![Intelligence sources tab: the look-up box, "Add a well-known source (6)", and a table of sources such as aws, blocklist-de and cloudflare-v4, all marked red with 0 records and a fetch error](images/intel-sources.png)

An intelligence source is a download Testudo keeps on the node and
refreshes at the source's own pace, never per lookup.[^model] The tab
has:

- a **Look up** box: type an address or DNS name to see what every list
  says about it (it opens **External data › Look up**; nothing is asked
  outside);
- **Add a well-known source (n)**: free and keyed sources Testudo knows,
  each with **Add**. A source that needs a key (GeoLite2, IPinfo, URLhaus)
  shows **Add…** and asks for the key, which is kept as a credential; a
  source with terms of use (PeeringDB) is added only after you confirm
  them;
- the table of your sources, with **Format**, **From**, **URL**,
  **Records** and **Used by**.

To add your own feed, click **Create intelligence source** and set:

1. **Format**: *lines*, *csv*, *json* or *stix21* read any feed as the
   fields under Format say; the others are one provider's format.
2. **From**: *https* (fetched from the **URL**), *upload* (a file you
   send) or *local* (the **Entries** you type).
3. **Credential**, if the URL needs a key; `{token}` in the URL stands
   for it.
4. **Refresh**: empty is the format's own pace; sources are never asked
   more often than the format allows.
5. For a threat list, its **Threat category** and **Confidence**; for a
   provider's ranges, its **Service**.
6. In the sheet, **Try it** reads a pasted sample or the URL and shows
   what the source would hold before you save.

A saved source's sheet also offers **Export** of its records as List,
CSV, JSON or STIX 2.1, and, for an upload source, **Send the file**.

### External data

**External data** lists every list, range and reference source with its
publisher, entries, last update and state. Each one has a page with its
entries, its updates (added and removed entries), what uses it, and its
matches in the last 30 days: blocked, allowed, refused by DNS and dropped
early.[^extdata] **About the sources** shows who publishes each and on
which terms.

## How a rule uses lists

- **From addresses** and **To addresses** of a filter rule take lists,
  hosts and host groups.
- **From locations** and **To locations** take countries, regions and
  autonomous systems, included or excluded. Countries and AS numbers come
  from the intelligence sources, so a country or AS database must be
  among them.
- Early drop and application rules take lists too
  ([Threat prevention](threat-prevention.md)).

A rule that names a list follows its content: a new version of a list is
loaded into the firewall without a reload and without a confirmation,
because the list's content is live data and the list itself is the
configuration.

## When a list fails to update

A source whose download fails keeps the records it had. It is tried again
after 2, 4, 8 … minutes, never later than its refresh interval.[^store]
The row turns red, the **Records** column shows the error, the Dynamic
lists overview counts it as not healthy, and the Threat prevention
overview names it ("List … failed to update").

A download that looks wrong is **held back**: an empty version after one
with records, or, for lists of 1000 records or more, one less than half
or more than four times as long as the last good one. That is more often
a provider's error page or a cut download than the real list. The last
good version stays in use. The list's page under **External data** says
*A version … is held back* with the reason; if the change is real, click
**Accept held-back version**.

In a cluster, members copy the leader's records instead of fetching
themselves, so a fetch problem is the leader's to fix.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| A source shows `intel: Get "https://…"` and 0 records | The node cannot reach the URL (no internet, DNS, proxy) | Check the node's way out and its DNS ([Diagnostics](diagnostics.md)). |
| A keyed source fails with an authorisation error | The key is missing, wrong or expired | Update the credential under **System › Certificates & credentials**. |
| *A version … is held back* | The new download is empty or much smaller or bigger | Check the provider; **Accept held-back version** if it is right. |
| A rule with a country location matches nothing | No country database among the sources | Add *dbip-country-lite* or another country source. |
| A *geoip* list stays empty ("no country data yet") | No country source has records | Add a country source under External data (for example geolite2-country, or an upload), and wait for its first download. |
| A DNS-names list shows an error for one name | The name does not resolve | A name keeps its last addresses for 24 hours, then they are dropped and an alert warns. Fix the name or the DNS. |
| A service group *matches nothing* | It has no members | Add services or built-in services. |
| A port shows in **Seen in traffic, not defined** | No service names it | **Add service**, or ignore it. |

## Related

- [Dynamic lists (feature)](../features/objects/dynamic-lists.md)
- [Services & groups (feature)](../features/objects/services.md)
- [Threat intel: import, export and credentials](../features/policy/threat-intel-import-export.md)
- [Threat prevention](threat-prevention.md)
- [Firewall rules and NAT](firewall-rules-and-nat.md)
- [Devices, hosts and groups](devices-and-hosts.md)

# Citations

- `objects`: [The service and service group kinds](https://github.com/dateo/testudo/blob/main/internal/model/objects.go)
- `model`: [The alias and intelligence source kinds](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `page`: [The console's object pages, built-in services and templates](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `extdata`: [The external data pages](https://github.com/dateo/testudo/blob/main/internal/web/assets/extdata-pages.js)
- `store`: [How lists are fetched, checked and kept](https://github.com/dateo/testudo/blob/main/internal/intel/store.go)
- `regions`: [The regions shipped with Testudo](https://github.com/dateo/testudo/blob/main/internal/model/regions.go)

[^objects]: The service and service group kinds
[^model]: The alias and intelligence source kinds
[^page]: The console's object pages, built-in services and templates
[^extdata]: The external data pages
[^store]: How lists are fetched, checked and kept
[^regions]: The regions shipped with Testudo
