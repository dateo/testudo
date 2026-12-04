---
type: How-to
title: "DNS and NTP"
description: "Running the firewall's DNS resolver and time service from the console: the resolver, local records, dynamic DNS, and the NTP service, with what each tab shows and how to fix common problems."
status: draft
tags: [user-guide, dns, ntp, dynamic-dns, resolver]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The DNS and NTP pages"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The DNS resolver, DNS record and NTP service kinds"
  - id: ddns
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/dynamicdns.go"
    title: "The dynamic DNS kind"
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/daemons.go"
    title: "The services renderer"
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# DNS and NTP

Testudo can answer the network's name lookups and serve the time. The
DNS resolver (Unbound) resolves names for the clients, answers local
names itself and can refuse names from threat lists. The time service
(chrony) keeps the firewall's clock right and serves time to the
clients. Each service names the interfaces it serves, and the firewall
opens port 53 or 123 on those interfaces only.[^fwrender] In the console
they are **Network › DNS** and **Network › NTP**.

## The pages

**Network › DNS** has five tabs:[^page]

| Tab | What it is for |
| --- | --- |
| **Overview** | Is name resolution fast? Upstream latency, answer time per probed name, the resolvers |
| **DNS service** | Whether Unbound runs on this node, and which resolver serves which interface |
| **Resolver** | The resolver objects: where they answer, how they resolve, what they block |
| **Records** | Names the resolver answers itself |
| **Dynamic DNS** | Names at an outside DNS provider kept pointed at this site's changing address |

**Network › NTP** has two tabs: **Overview** (whether chrony runs and
which interfaces it serves) and **Service** (the time service objects).

Some tiles on the DNS **Overview** (queries, cache hits, blocked) show
*–* with a note: the node does not measure them yet.

The screenshots show Brightwater Logistics' firewall `fw-hq-01`, a demo
node that runs without privileges, so the **Applied** column says *not on
this node*. On a real node it says *applied*.

## Set up the resolver

![Resolver: office-resolver answering on the office, rack and visitors interfaces, recursive](images/dns-resolver.png)

1. Open **Network › DNS › Resolver** and click **Create DNS resolver**.
2. **Answer on interfaces**: the interfaces whose clients may ask, for
   example `office`, `rack` and `visitors`. The resolver answers only
   there, and only to the networks behind them.[^model]
3. **Resolution**: `recursive` asks the root and authoritative servers
   itself; `forward` asks the **Upstream servers** you list.
4. For forwarding over TLS, tick **Upstream over TLS** and write each
   upstream as `address#name`, for example `9.9.9.9#dns.quad9.net`.
5. Optional settings:
   - **Validate DNSSEC**: refuse answers whose signatures fail.
   - **Local domain**: names under it are answered from records and DHCP
     leases only; empty is `home.arpa`.
   - **Domain forwards**: domains whose questions go to other servers,
     such as the domain of an Active Directory.
   - **Also answer**: networks that reach the listed interfaces through a
     router or a tunnel, such as VPN clients.
6. Click **Apply**.

**DNS service** then shows *Resolver (Unbound)* with its state and the
interfaces it is open on, and a row per interface with the resolver that
serves it.

## Block malicious names (DNS filtering)

A resolver can refuse names that the intelligence sources list:[^model]

1. Open the resolver and choose **Block categories**, such as `malware`,
   `phishing`, `c2` or `ads`.
2. Optional: **Least confidence** (only entries the lists are at least
   this sure of; 0 takes all), **Answer** (`nxdomain`, the default, or
   `nodata`) and **Never block** (domains that always resolve).
3. Click **Apply**.

The categories come from intelligence sources; without a source that
lists a category, nothing is blocked. See
[Services and dynamic lists](services-and-dynamic-lists.md) and
[Threat prevention](threat-prevention.md).

## Add a local name (records)

![Records: A records for erp, files, mail, monitor, portal and tracking under corp.example, each following a host](images/dns-records.png)

1. Open **Records** and click **Create DNS record**.
2. **Name**: the fully qualified name, such as `erp.corp.example`.
3. **Type**: `A`, `AAAA`, `CNAME` or `TXT`.
4. For an A or AAAA record, pick a **Host**: the record takes the host's
   addresses and follows them when they change. Otherwise fill in
   **Value** (an address, a name for CNAME, or text for TXT).
5. Optional: **TTL (s)** (default 3600) and **Without reverse entry**.
   An A or AAAA record gets its PTR record unless this is set.
6. Click **Apply**.

At Brightwater every record names a host (`erp01`, `files01`, …), so
when a server moves to a new address its name follows. You can also
create the record from the host's own form: its **With this host**
section offers the DNS records together with the host
([Devices and hosts](devices-and-hosts.md)).

## Keep a name pointed at a changing address (dynamic DNS)

A site on a home line, DSL or LTE gets a new address now and then.
A **Dynamic DNS** entry keeps names at a DNS provider pointed at the
address the site has now.[^ddns]

1. First store the provider's secret as a credential
   (**System › Certificates & credentials**; see
   [Certificates and credentials](certificates-and-credentials.md)).
2. Open **Dynamic DNS** and click **Create dynamic DNS**.
3. Choose the **Provider**: `dyndns2` (No-IP, Dynu, Strato, OVH DynHost,
   FreeDNS and many more), `duckdns`, `cloudflare`, `desec`, `rfc2136`
   (your own DNS server with TSIG) or `custom`. The form shows only the
   fields that provider uses.
4. **Host names**: up to 16 names to keep up to date.
5. **Credential**: the credential from step 1.
6. **Address from**: `interface` (the WAN interface's own address, such
   as the PPPoE device) or `lookup` (the address the outside sees, for a
   firewall behind a router or carrier-grade NAT; needs a **Lookup URL**).
7. Click **Apply**.

The **Published** column shows the published address, when it was last
updated and any error. **Update now** on the entry sends the update at
once. Names are refreshed every 24 hours even without a change, because
some providers delete names that are never updated.

## Serve the time (NTP)

![NTP Service: office-time serving time on the office, rack and phones interfaces, following pool.ntp.example](images/ntp.png)

1. Open **Network › NTP › Service** and click **Create NTP service**.
2. **Serve time on interfaces**: where clients may ask. Empty keeps only
   this node's clock.
3. **Servers** and **Pools** to follow, such as `2.debian.pool.ntp.org`.
   With neither, the node settings' time servers are used.
4. Optional: **Authenticate servers with NTS**, **Also serve** (networks
   behind a router or tunnel) and **Leave the system clock alone** (track
   and serve time without setting the clock, when something else sets
   it).[^model]
5. Click **Apply**.

When no source can be reached, the firewall keeps serving its own clock
at stratum 10, so its clients stay in step with each other.[^svcrender]

All these objects apply at once. A change that alters what runs waits 60
seconds for confirmation and rolls back if nothing confirms it; see
[Getting started](getting-started.md).

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| **DNS service** says *This node does not run DNS* | The resolver is for another node or site, or not applied yet | Check the resolver's **Scope** and **Applied** columns |
| Clients get no answer | The client's interface is not in **Answer on interfaces**, or the client comes through a router or VPN | Add the interface, or add its network to **Also answer** |
| A change is refused with a check error | Unbound or chrony refused the new configuration | See [A change to DHCP or DNS is refused with a check error](../faq/a-change-to-dhcp-or-dns-is-refused-with-a-check-error-why.md) and the runbook [A service's configuration check is refused](../operations/runbooks/service-check-refused.md) |
| A local name answers the old address | The record has a literal **Value** instead of a **Host** | Point the record at the host; see [Why should a DNS record name a host?](../faq/why-should-a-dns-record-or-a-port-forward-name-a-host-instead-of-an-ad.md) |
| A dynamic DNS name points at the old address | The provider refused the update, or the line is behind carrier-grade NAT | Read the **Published** column; see [My name points at the old address](../faq/my-name-points-at-the-old-address.md) |
| Upstream over TLS fails | An upstream lacks its `#name` | Write every upstream as `address#name` |

The daemons' own logs are under `/var/lib/testudo/services/` on the node;
see [Unbound](../technologies/daemons/unbound.md) and
[chrony](../technologies/daemons/chrony.md).

## Related

- [Serve DHCP, DNS and NTP](../how-to/serve-dhcp-dns-ntp.md): the same services from the node's side.
- [Interfaces and DHCP](interfaces-and-dhcp.md): DHCP hands out this resolver and time server to the clients.
- [Publish services from a home line](../how-to/publish-services-from-a-home-line.md): dynamic DNS with the proxy and a certificate.
- Feature reference: [DNS](../features/network/dns.md), [Dynamic DNS](../features/network/dynamic-dns.md), [NTP](../features/network/ntp.md).

# Citations

- `page`: [The DNS and NTP pages](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `model`: [The DNS resolver, DNS record and NTP service kinds](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `ddns`: [The dynamic DNS kind](https://github.com/dateo/testudo/blob/main/internal/model/dynamicdns.go)
- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/daemons.go)
- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)

[^page]: The DNS and NTP pages
[^model]: The DNS resolver, DNS record and NTP service kinds
[^ddns]: The dynamic DNS kind
[^svcrender]: The services renderer
[^fwrender]: The firewall renderer
