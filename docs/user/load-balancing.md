---
type: How-to
title: "Load balancing and publishing web services"
description: "Working with Network › Load balancing in the console: services, routers, pools and middlewares, the difference between packet-filter and proxy mode, health checks, and the wizards that publish a web service."
status: draft
tags: [user-guide, load-balancing, proxy, traefik, https]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The Load balancing page"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The load-balancer kinds of the model"
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: kernel
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "Balancing in the packet filter"
  - id: lbhealth
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbhealth/lbhealth.go"
    title: "The health monitor of packet-filter backends"
  - id: overview
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/lb.json"
    title: "The Load balancing overview"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Load balancing and publishing web services

The load balancer spreads connections for one address and port over
several servers and stops sending to a server that fails its health
check. It also publishes web applications over HTTPS: the firewall holds
the certificate, receives the requests by host name and passes them to
the servers behind it. In the console it is **Network › Load
balancing**.[^page]

## The page

**Network › Load balancing** has five tabs:

| Tab | What it is for |
| --- | --- |
| **Overview** | Are published apps healthy and fast? Services up, backends healthy, service health, backends up |
| **Load balancer services** | Listeners: a zone, an address, a port and a protocol |
| **Routers** | For proxy services: which pool a request goes to, by host name, path or TLS name |
| **Pools** | Sets of backend servers with a balancing algorithm and a health check |
| **Middlewares** | Reusable request steps for routers: headers, rate limits, redirects and more |

![Load balancer services: the service portal listening on 203.0.113.3 port 443 in the wan zone, in packet-filter mode, with the three wizard buttons above the list](images/load-balancing.png)

The **Load balancer services** tab has three wizards above the list:
**Publish a web service…**, **Publish from a home line…** and **Load
balancing…**. They are also in the search (Ctrl K).[^wizards]

The screenshots show Brightwater Logistics' firewall `fw-hq-01`. It is a
demo node without privileges, so **Applied** says *not on this node*; a
real node says *applied*. Some **Overview** tiles (requests per second,
errors, latency) show *–* with a note while the node does not measure
them yet.[^overview]

## Two modes: packet filter or proxy

Every service has a **Mode**:[^model]

- **Packet filter (TCP/UDP, fastest)** (`kernel`): the firewall spreads
  new connections over the pool's backends with destination NAT in
  nftables. Nothing extra runs, any TCP or UDP protocol works, and the
  client's own address reaches the backend. The backends must therefore
  send their replies back through the firewall.[^kernel] The service uses
  its **Fallback pool**; routers and middlewares do not apply.
- **Proxy (HTTP, TLS, SNI)** (`proxy`): Traefik receives the
  connection, can terminate TLS with a certificate, chooses a pool by
  host name, path or TLS server name through **Routers**, and applies
  **Middlewares**. It needs Traefik installed on the node
  ([Traefik](../technologies/daemons/traefik.md)).

Use packet-filter mode for DNS, mail, databases and any plain TCP or UDP
service; use proxy mode for websites and web applications.

## Publish a web service over HTTPS

1. On **Load balancer services**, click **Publish a web service…**.
2. **What**: a **Name**, the **Host name** clients use (it must point at
   this firewall) and the **Servers behind it** as `address:port`,
   separated by commas. Several servers are balanced.
3. **Where**: the zone the clients come from.
4. **Certificate**: *Let's Encrypt* (the name must reach this firewall on
   port 443; give an e-mail address for expiry warnings) or *From the
   local authority* (clients must trust it).
5. **Review** lists every object. Create and apply them as one change.

The wizard makes the certificate, a pool with an HTTP health check of
`/`, a router for the host name that terminates TLS, and a filter rule
that lets the zone reach port 443. If a proxy service on port 443 already
exists, the router is added to it instead of making a second
one.[^wizards] Details: [Publish a web service over HTTPS](../how-to/publish-a-web-service.md).

For a line whose address changes (a home line or LTE), use **Publish from
a home line…** instead. It adds dynamic DNS for the name and checks the
line before it applies; see
[Publish services from a home line](../how-to/publish-services-from-a-home-line.md).

## Balance a TCP or UDP service

1. On **Load balancer services**, click **Load balancing…**.
2. **What**: a **Name**, the **Protocol** (*TCP*, *UDP* or *HTTP (by the
   proxy)*), the **Port** and the **Servers** as `address:port`.
3. **Where**: the zone the clients come from.
4. Review, create and apply.

TCP and UDP become a packet-filter service, HTTP a proxy service. The pool
uses weighted round robin with a TCP check for TCP, an HTTP check of `/`
for HTTP, and no check for UDP. The wizard also adds the filter rule for
the port. See [Load-balance a service](../how-to/load-balance-a-service.md).

## Work with pools and health checks

![Pools: portal-servers with weighted round robin, two backends, a TCP health check every 5 s with a 2 s timeout, and its state of 2 backends](images/load-balancing-pools.png)

Click **Create backend pool**, or open a pool to change it:[^model]

- **Algorithm**: `weighted_round_robin` or `least_connections`.
- **Backends**: each with an **Address** (`host:port`), a **Weight** (its
  share; 0 takes it out of rotation), **Drain** (finish existing sessions
  and take no new ones) and an optional **Site** (backends at the local
  site are preferred).
- **Health check**: **Type** `none`, `tcp` or `http`; for `http` a
  **Path**; **Interval** (default 10 s) and **Timeout** (default 5 s).
- **Sticky sessions (cookie)**: keep a client on the same backend.
- For proxy services: **PROXY protocol**, and **HTTPS to the backends**
  with **Backend authority** and **Backend name** when the servers only
  speak HTTPS.

To take a server out for maintenance, tick **Drain** on its backend and
click **Apply**. Open connections finish; new ones go elsewhere.

The **State** column shows the number of backends, or which are down,
such as *1 of 2 down (10.20.10.12:443)*; for proxy pools also requests,
errors and the average answer time. In packet-filter mode Testudo checks
the backends itself and leaves out one that failed two checks in a row;
the proxy checks its own backends.[^lbhealth]

## Route by host name (routers and middlewares)

A **router** sends the requests of a proxy service to a pool. Click
**Create router** on **Routers** and set:[^model]

- **Service**, **Pool** and **Priority** (the highest number wins when
  several match);
- what it matches: **Host names**, **Path prefix**, or **SNI names** when
  TLS passes through;
- **TLS**: `none`, `terminate` (with a **Certificate**) or `passthrough`;
- **Middlewares**, applied in order, and **Require login and one of**
  (groups whose members may use the application after signing in).

A **middleware** is one step of request handling. Its **Type** is
`headers`, `rate_limit`, `ip_allow_list`, `retry`, `circuit_breaker`,
`compress`, `forward_auth` or `redirect`, with **Settings** as the type
takes them.

Every change applies at once and waits 60 seconds for confirmation when
it alters what runs ([Getting started](getting-started.md)).

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| A proxy service's **State** says *no filter rule lets clients in* | No filter rule opens the port from the clients' zone | Add a rule ([Firewall rules and NAT](firewall-rules-and-nat.md)); the wizards add it for you |
| A proxy service's **State** is not *proxy running* | Traefik is not installed or does not run | See [Traefik](../technologies/daemons/traefik.md) and **System › Health** |
| A pool shows backends down | The health check fails: wrong path, the server does not answer, or a firewall blocks the check | Test the backend with [Diagnostics](diagnostics.md); check the **Path** of an `http` check |
| Packet-filter service: connections hang | The backends reply directly, not through the firewall | Give the backends a route to the clients via the firewall |
| Let's Encrypt gives no certificate | The name does not point at this firewall, or port 443 is not reachable | See [Certificates and credentials](certificates-and-credentials.md) |
| A change undid itself after a minute | It was not confirmed | See [Why did my change undo itself after a minute?](../faq/why-did-my-change-undo-itself-after-a-minute.md) |

## Related

- [Publish a web service over HTTPS](../how-to/publish-a-web-service.md)
- [Load-balance a service](../how-to/load-balance-a-service.md)
- [Publish a server](../how-to/publish-a-server.md): a plain port forward instead.
- [Why does Testudo use Traefik and not HAProxy?](../faq/why-does-testudo-use-traefik-and-not-haproxy.md)
- Feature reference: [Load balancing](../features/network/load-balancing.md), [Wizard: Publish a web service](../features/wizards/publish-web-service.md), [Wizard: Load balancing](../features/wizards/load-balancing.md).

# Citations

- `page`: [The Load balancing page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `model`: [The load-balancer kinds of the model](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `kernel`: [Balancing in the packet filter](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `lbhealth`: [The health monitor of packet-filter backends](https://github.com/dateo/testudo/blob/main/internal/lbhealth/lbhealth.go)
- `overview`: [The Load balancing overview](https://github.com/dateo/testudo/blob/main/internal/overview/defs/lb.json)

[^page]: The Load balancing page
[^model]: The load-balancer kinds of the model
[^wizards]: The wizards
[^kernel]: Balancing in the packet filter
[^lbhealth]: The health monitor of packet-filter backends
[^overview]: The Load balancing overview
