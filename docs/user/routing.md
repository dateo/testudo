---
type: How-to
title: "Routing: static routes, gateways, BGP and OSPF"
description: "Working with Network › Routing in the console: static routes, gateways with health checks and gateway groups, policy routes, BGP, OSPF, VRFs, path policies, and the live routing and neighbour tables."
status: draft
tags: [user-guide, routing, gateways, bgp, ospf, vrf]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The Routing page"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The routing kinds of the model"
  - id: frrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/frrender/render.go"
    title: "The routing renderer"
  - id: gwmon
    resource: "https://github.com/dateo/testudo/blob/main/internal/gwmon/gwmon.go"
    title: "The gateway monitor"
  - id: overview
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/routing.json"
    title: "The Routing overview"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Routing: static routes, gateways, BGP and OSPF

Routing decides which way traffic leaves the firewall: the default route
to the internet provider, routes to other sites and networks behind
routers, and dynamic routing with BGP or OSPF. Like everything else in
Testudo, routes are objects of the configuration model. The routing
service (FRR) installs them, and the console shows what the kernel
actually uses next to what you configured.[^frrender] In the console it
is **Network › Routing**.

## The page

**Network › Routing** has these tabs:[^page]

| Tab | What it is for |
| --- | --- |
| **Overview** | Are gateways and neighbours healthy? Gateways answering, latency, neighbours, routes |
| **Static routes** | Routes you set yourself: a destination and a gateway or gateway group |
| **Gateways** | Next hops, with an optional health check, grouped for failover |
| **Policy routes** | Send traffic a filter rule marked through another gateway |
| **BGP** | BGP sessions to neighbours |
| **OSPF** | OSPF areas and the interfaces in them |
| **VRFs** | Separate routing tables (routing instances) |
| **Path policies** | Steer marked traffic to other sites over a chosen kind of path |
| **Routing table** | The kernel's routing table, live |
| **Neighbours** | The kernel's ARP and NDP table, live |

The tabs from **Static routes** to **Path policies** are lists of model
objects. Each list has a filter field, filter buttons, **Columns**,
**Export** and a **Create …** button. The **Applied** column says what the
engine did with an object: *applied*, *waiting for confirmation*,
*failed*, *not on this node* or *stored only*. The **Scope** filter shows
which objects are global and which are for one site or one node.

The screenshots show Brightwater Logistics' firewall `fw-hq-01`, a demo
node that runs without privileges. It shows *not on this node* and a
*degraded* state; on a real node the objects show *applied*.

## The overview

**Overview** answers one question: *are gateways and neighbours
healthy?*[^overview] Its tiles are **Gateways ok** (monitored gateways that
answer), **Latency** (from the probes), **Neighbours up** and **Routes**
(the number of routes in the main table). Below them are a latency graph
of gateways and probe targets, **Routers nearby** (routers among the
neighbours) and the list of static routes. A gateway that stops answering
appears at the top as *Gateway … does not answer*.

## Add a gateway

A gateway is a next hop: an address on one of the firewall's interfaces.
Routes point at gateways, not at bare addresses, so a gateway can be
watched and replaced in one place.

![Gateways: isp-a on the uplink with its health not probed yet, and warehouse-router on the rack interface, not monitored](images/routing-gateways.png)

1. Open **Network › Routing › Gateways** and click **Create gateway**.
2. Fill in **Name**, **Interface** (where the gateway is reached) and
   **Address** (its address on that interface).
3. Optional: a **Monitor address**. Testudo pings it to decide whether
   the gateway is up. Often this is an address beyond the gateway, so a
   dead provider is noticed even when its router still answers.
4. Optional: a **Gateway group**, a **Tier** and a **VRF** (see below).
5. Click **Apply**.

The **Health** column shows the result: *not monitored* (no monitor
address), *not probed yet*, *up since …*, *down since …* or *unknown*
with the error. A gateway changes state only after three probes in a row
agree, so one lost packet does not move routes back and forth.[^gwmon]

## Use two internet lines (gateway groups)

To fail over between two providers, or to share the load, put their
gateways into one group:[^model]

1. Give each gateway the same **Gateway group** name, for example `wan`.
2. Set the **Tier**: lower tiers are preferred; gateways with the same
   tier share the traffic. For a primary and a backup line, give the
   primary tier 1 and the backup tier 2.
3. Give each gateway a **Monitor address**, so its health is known.
4. In the route (for example the default route `0.0.0.0/0`), choose the
   **Gateway group** instead of a single **Gateway**.

The route then uses the healthy gateways of the lowest tier. When every
gateway of a group is down, Testudo keeps routing over the lowest tier
anyway, because a route that disappears helps nobody.[^frrender]

## Add a static route

![Static routes: the default route via isp-a, installed on eth0, and a route to 10.40.0.0/16 via warehouse-router that is not in the main table](images/routing-static.png)

1. Open **Static routes** and click **Create static route**.
2. Fill in **Name** and **Destination** (a network such as
   `10.40.0.0/16`; `0.0.0.0/0` is the default route).
3. Choose either a **Gateway** or a **Gateway group**, not both.
4. Optional: **Metric** (the lowest wins) and **VRF** (empty is the main
   table).
5. Click **Apply**.

The first **Applied** column shows whether the kernel has the route:
*installed via 172.18.0.1 on eth0*, or *not in the main table*. A route
that should be in the main table but is not is marked with a red bar,
like `warehouse-south` in the screenshot. A route in a VRF is not in the
main table by design.

Routes, gateways and the other routing objects apply at once. A change
that alters what runs waits for confirmation for 60 seconds and rolls
back by itself if nothing confirms it; see
[Getting started](getting-started.md).

## Send some traffic another way (policy routes)

A policy route sends traffic that a filter rule marked through a chosen
gateway or gateway group, instead of the main routing table.[^model]
For example, the guest network can leave over the second line.

1. In the filter rule that matches the traffic, set **Firewall mark**
   (under *Options*) to a number, for example `20`
   ([Firewall rules and NAT](firewall-rules-and-nat.md)).
2. Open **Policy routes**, click **Create policy route** and enter the
   same **Firewall mark**.
3. Choose a **Gateway** or a **Gateway group**. Leave **Routing table**
   empty; Testudo chooses one.
4. Click **Apply**.

## Talk BGP to a provider or a router

![BGP: one neighbour isp-a, local AS 64512, remote AS 64496, at 203.0.113.1](images/routing-bgp.png)

1. Open **BGP** and click **Create BGP neighbor**.
2. Fill in **Local AS**, **Remote AS** (the same number makes it an iBGP
   session) and **Neighbor address**.
3. Say what is exchanged: **Accepted prefixes** (empty accepts none
   unless a route map says otherwise), **Announced prefixes** and
   **Networks to originate** (announced when they are in the routing
   table).
4. Optional: **Update source**, **BFD** (a failure takes the session down
   within a second), **Route reflector client**, **Communities**,
   **Hold time (s)** and **Session password**, which names a credential
   holding the TCP MD5 password
   ([Certificates and credentials](certificates-and-credentials.md)).
5. Click **Apply**.

The **Session** column shows the state from the routing service, such as
*Established · 12 prefixes*. *the routing service is not running* means
FRR does not run on this node; *not applied by the routing service* means
FRR runs but does not have this neighbour.

## Run OSPF

1. Open **OSPF** and click **Create OSPF area**.
2. Enter the **Area ID** (a dotted quad such as `0.0.0.0`, or a number)
   and the **Interfaces** OSPF runs on.
3. Optional: **Stub area**, **OSPFv3** (for IPv6 instead of IPv4) and a
   **VRF**.
4. Click **Apply**.

The router ID for BGP and OSPF is set on the node
(**System › Cluster & HA › Nodes**, *Router ID*); it defaults to the
node's cluster address.

## Separate routing tables (VRFs)

A **VRF** is a routing instance with its own kernel **Routing table**
number. Gateways, routes, BGP sessions, OSPF areas and load-balancer
services can name a VRF; empty means the main table. In a cluster with a
site fabric, a VRF's **Fabric slot** (1 to 3) stretches it across the
sites over tunnels of its own; 0 keeps it local
([Site-to-site VPN](site-to-site-vpn.md)).

## Path policies

A **path policy** steers traffic a filter rule marked to the other sites
over a chosen kind of path. **Prefer** is `lowest_latency`, `lowest_loss`
or a colour of the fabric, such as `mpls`. It needs the site fabric; see
[Site-to-site VPN](site-to-site-vpn.md).

## Check what the kernel uses

![Routing table: the default route via 172.18.0.1 on eth0 and the directly connected 172.18.0.0/16](images/routing-table.png)

**Routing table** is the kernel's table as the firewall uses it, updated
live. It shows **Destination**, **Gateway**, **Interface**, **Family**,
**Learned from** (for example *kernel* for a connected network, *boot*,
or the routing service) and **Metric**. **Pause** stops the updates while
you read.

**Neighbours** is the ARP and NDP table: each address with its MAC,
interface and state, routers marked. An address answered by two MAC
addresses is flagged as a duplicate at the top.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| A route shows *not in the main table* | The gateway is not reachable on its interface, the interface is down, or the routing service is not running | Check the gateway's interface on **Network › Interfaces** and its **Health**; check **System › Health** for the routing service |
| BGP **Session** says *the routing service is not running* | FRR is not installed or not running on this node | Install FRR; see [FRR](../technologies/daemons/frr.md) |
| A BGP session stays down | Wrong AS number or address, a filter rule blocks TCP 179, or a password mismatch | Compare both ends; use **Diagnostics** to test the path ([Diagnostics](diagnostics.md)) |
| A gateway shows *down* although the line works | The **Monitor address** does not answer ping | Choose a monitor address that answers ICMP echo |
| The backup line takes no traffic when the primary fails | The gateways are not in the same **Gateway group**, or the primary has no monitor address | Give both the same group, different tiers, and a monitor address each |
| A change undid itself after a minute | It was not confirmed | See [Why did my change undo itself after a minute?](../faq/why-did-my-change-undo-itself-after-a-minute.md) |

## Related

- [Interfaces and DHCP](interfaces-and-dhcp.md): the interfaces gateways are reached on.
- [Firewall rules and NAT](firewall-rules-and-nat.md): the firewall mark for policy routes.
- [Site-to-site VPN](site-to-site-vpn.md): IPsec tunnels and the fabric between sites.
- [Routing (feature reference)](../features/network/routing.md)
- [FRR](../technologies/daemons/frr.md): the routing suite and how to debug it.

# Citations

- `page`: [The Routing page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `model`: [The routing kinds of the model](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `frrender`: [The routing renderer](https://github.com/dateo/testudo/blob/main/internal/frrender/render.go)
- `gwmon`: [The gateway monitor](https://github.com/dateo/testudo/blob/main/internal/gwmon/gwmon.go)
- `overview`: [The Routing overview](https://github.com/dateo/testudo/blob/main/internal/overview/defs/routing.json)

[^page]: The Routing page
[^model]: The routing kinds of the model
[^frrender]: The routing renderer
[^gwmon]: The gateway monitor
[^overview]: The Routing overview
