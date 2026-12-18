---
type: How-to
title: "Site-to-site VPN: IPsec tunnels and the site fabric"
description: "Connecting sites in the console: IPsec tunnels to another firewall, a cloud gateway or a partner on Network › VPN › IPsec, and the WireGuard fabric that joins the sites of a Testudo cluster on the Fabric tab."
status: draft
tags: [user-guide, vpn, ipsec, fabric, site-to-site]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The VPN page"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The IPsec tunnel, fabric, site and node kinds"
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The Site-to-site VPN wizard"
  - id: overview
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/vpn.json"
    title: "The VPN overview"
  - id: nat
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0048-nat-traversal.md"
    title: "ADR 0048: NAT traversal"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Site-to-site VPN: IPsec tunnels and the site fabric

A site-to-site VPN joins the networks of two places over the internet,
so that the branch reaches the head office's servers as if they were on
the same network. Testudo offers two ways:

- an **IPsec tunnel** (IKEv2) to any other firewall, a cloud VPN gateway
  or a partner;
- the **fabric**: when all sites run Testudo in one cluster, a WireGuard
  tunnel between every pair of sites, with BGP over the tunnels.

Both are on **Network › VPN**, next to the remote-access tunnels for
people on the road.[^page]

## The page

**Network › VPN** has five tabs:

| Tab | What it is for |
| --- | --- |
| **Overview** | Are tunnels up and who is connected? Site tunnels, remote users, throughput, failed handshakes |
| **Tunnels** | WireGuard tunnels, mostly for remote access ([Remote access VPN](remote-access-vpn.md)) |
| **Peers** | The devices of remote-access users |
| **IPsec** | IPsec site-to-site tunnels |
| **Fabric** | The one fabric object that joins the sites of the cluster |

![VPN: the tab bar with Overview, Tunnels, Peers, IPsec and Fabric; the Tunnels tab lists one remote-access WireGuard tunnel](images/vpn-tunnels.png)

The screenshot shows the **Tunnels** tab of Brightwater Logistics'
firewall `fw-hq-01`, which has only a remote-access tunnel. Brightwater
has no IPsec tunnel in this demo, so the **IPsec** tab would be empty.
The demo node runs without privileges, which is why the tunnel shows *not
running* and *not on this node*; a real node shows *applied*.

The **Overview** counts site tunnels (WireGuard and IPsec) that are up and
lists every tunnel with its type, state and traffic.[^overview]

## Connect a site with IPsec

The quickest way is the wizard. On the **IPsec** tab, click
**Site-to-site VPN…** (it is also in the search, Ctrl K).[^wizards]

1. **The other site**: a **Name**, **Its address** (an address or a host
   name) and **Its networks**, which are routed through the tunnel.
2. **This site**: **On the node** (the node the tunnel runs on),
   **Networks here** (empty offers everything) and **It may reach these
   zones here**.
3. **Key**: the wizard makes a pre-shared key in your browser. Copy it
   and give it to the other site now: it is not shown again.
4. **Review** lists every object it makes. Create and apply them as one
   change.

The wizard makes a zone for the tunnel (blocking by default), the IPsec
tunnel, the interface that puts the tunnel's device into that zone, and
one filter rule each way between the tunnel's zone and each zone you
picked. The full steps, what to set on the other side and how to check
the negotiation are in
[Connect a site with IPsec](../how-to/connect-a-site-with-ipsec.md).

## Edit an IPsec tunnel by hand

**Create IPsec tunnel** on the **IPsec** tab opens the full form. The
fields most often changed:[^model]

- **Peer address** (empty only answers a peer that connects) and
  **Local address** (empty uses the address the route to the peer leaves
  from).
- **Local identity** and **Peer identity**, when the other side expects
  something other than the addresses.
- **Pre-shared key**: the credential that holds the key; empty when
  certificates authenticate the tunnel.
- **Local networks** (empty is everything) and **Remote networks**.
- **IKE proposals** and **ESP proposals**: empty uses
  `aes256gcm16-prfsha384-ecp384` and `aes256-sha256-modp2048` for IKE,
  `aes256gcm16-ecp384` and `aes256-sha256-modp2048` for ESP. Match what
  the other side offers.
- **Start**: `start` brings the tunnel up at once, `trap` on the first
  packet, `none` waits for the peer.
- **Dead peer detection**: empty is 30 s.

Click **Apply**. Like every change that alters what runs, it waits 60
seconds for confirmation and rolls back by itself if nothing confirms it
([Getting started](getting-started.md)).

The **Tunnel** column shows the state: *IKE established · tunnel up · up
… s* when it works, *tunnel down* or *down* when it does not. **In** and
**Out** count the bytes.

## Join the sites of a cluster (the fabric)

When every site runs Testudo in one cluster, the fabric builds the
tunnels between them by itself. There is one fabric object; on the
**Fabric** tab you create it once:[^model]

1. Click **Create fabric**.
2. **Topology**: `full_mesh` joins every site with every other;
   `hub_spoke` joins spokes to hubs only.
3. **Address pool**: an IPv4 /16 used only for tunnel and loopback
   addresses.
4. **First port**: the tunnels listen on this port and the 511 after it.
5. **AS number**: for the BGP between the sites, for sites without their
   own.
6. **Colors**: the kinds of uplink, such as `internet` or `mpls` (at most
   4). Tunnels connect uplinks of the same colour.
7. **Zone of the tunnels**: the zone the filter rules name for traffic
   between the sites.
8. Optional: **BFD** (a dead tunnel is noticed in about a second instead
   of a minute and a half), **Switch margin (ms)** and **Hold time (s)**,
   which decide when traffic moves to a better path.
9. Optional: **No transit through other sites**. See
   [Sites behind NAT](#sites-behind-nat) below.
10. Click **Apply**.

Each member then needs its place in the fabric, under
**System › Cluster & HA**:

- On **Nodes**, a **Fabric index** (1 to 31, unique) and its **Uplinks**:
  for each, a **Color** of the fabric and the **Address the other sites
  reach**. The node fills in its own **Fabric public key**; its private
  key never leaves it.
- On **Sites**, optionally an own **AS number**, the **Networks announced
  into the fabric** and, in a hub-and-spoke fabric, **Hub**.

**System › Cluster & HA › Cluster status** shows the card *Fabric on this
member*: every tunnel with the node it leads to, its colour, the BGP
session, latency, jitter and loss, and which path is preferred. Until a
member has a fabric index and uplinks, the card says it is not part of
the fabric yet. See [Cluster and HA](cluster-and-ha.md).

### Sites behind NAT

A site behind NAT needs no forwarded port. Give its uplink the address the
other sites reach, the NAT's public address, and its tunnels open the NAT
from the inside:

- **One side reachable:** the tunnel comes up, because the reachable side
  learns the NAT's mapping from the other side's keepalives.
- **Both sides behind NAT that keeps the port** (most home and office
  routers): the tunnel comes up too. Both sides send to the configured
  addresses, and their packets open both NATs.
- **Both sides behind NAT that changes the port, but keeps one port for
  every destination:** the pair *punches* through. The node with the
  lower fabric index agrees a start time with the other, and both send
  to the ports the probes found (below) at the same time, which opens
  both NATs.
- **Both sides behind NAT that changes the port for every destination**
  (symmetric NAT, many mobile and carrier-grade NATs): there is no
  direct tunnel. In a `full_mesh` fabric, the two sites reach each other
  through a third site that reaches both (*transit*).
- **A node that nothing reaches from outside** (behind carrier-grade
  NAT, no public address): leave **Address the other sites reach** of
  its uplink empty. Its tunnels connect out to the sites that have an
  address, and sites behind NAT reach it by punching.

Transit is on by default in a `full_mesh` fabric. Every node passes on
what it learns, but only behind each pair's own tunnel: traffic takes the
direct tunnel while it works, moves through the third site when it fails,
and comes back when it works again. The third site decrypts and encrypts
the traffic again. Where that is not allowed, set **No transit through
other sites** on the fabric. In a `hub_spoke` fabric, spokes always reach
each other through the hubs. Background: ADR 0048.[^nat]

The **NAT** column of *Fabric on this member* shows what the node found
out about the NAT in front of each tunnel. It sends a small probe from
the tunnel's port to a member that reaches it (an *anchor*) and asks the
anchor where the probe came from:

| NAT column | Meaning |
| --- | --- |
| keeps the port · address:port | The NAT keeps the tunnel's port for every destination: tunnels to other NATed sites come up directly. |
| one mapping · address:port | The NAT changes the port, but keeps one for every destination. |
| symmetric · address:port | The NAT uses another port for every destination: no direct tunnel to another NATed site; transit carries the traffic. |
| no anchor | No member reaches this one on the tunnel's colour at its configured address: there is nothing to probe against. |
| no answer | The anchors saw no probe: a firewall in between drops UDP to the discovery ports. |
| punched · address:port | The pair had no handshake and punched through NAT; it now sends to this address. |
| punch failed | The last punch found no way through; transit carries the pair, and the node tries again after 5 minutes. |

Every member listens for probes on the two UDP ports just below the
fabric's **Port base**; the firewall opens them.

To steer some traffic over a particular kind of path (lowest latency,
lowest loss, or the MPLS line), use a path policy, and to stretch a
separate routing table across the sites, give a VRF a **Fabric slot**;
both are on **Network › Routing** ([Routing](routing.md)).

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| IPsec **Tunnel** stays *down* | The peer is unreachable, the pre-shared key or identities differ, or no proposal matches | Compare both ends; read the negotiation as described in [Connect a site with IPsec](../how-to/connect-a-site-with-ipsec.md) and [strongSwan](../technologies/daemons/strongswan.md) |
| *IKE established* but *tunnel down* | The networks (traffic selectors) or ESP proposals do not match | Make **Local networks** and **Remote networks** mirror the other side's |
| The tunnel is up but nothing passes | No filter rule between the tunnel's zone and the zone here | Add rules both ways ([Firewall rules and NAT](firewall-rules-and-nat.md)) |
| The fabric card says the member is not part of the fabric | The node has no **Fabric index** or no **Uplinks** | Set both on **System › Cluster & HA › Nodes** |
| A fabric tunnel shows no session | WireGuard has no handshake, or the uplink address is not reachable | See the runbook [A WireGuard peer has no handshake](../operations/runbooks/wireguard-no-handshake.md) |
| Two sites behind NAT have no tunnel, but reach each other | Both NATs change the port; their traffic goes through a third site (transit) | Nothing to do. For a direct tunnel, forward the fabric ports to one of them |
| Two sites behind NAT do not reach each other at all | Symmetric NAT on both sides, and no transit: the fabric is `hub_spoke` without a common hub, or **No transit through other sites** is set | Forward the fabric ports to one site, or clear **No transit through other sites** |
| A site lost contact with the others | The link between the sites is down | See [A site cut off from the cluster](../operations/runbooks/site-cut-off.md) |

## Related

- [Connect a site with IPsec](../how-to/connect-a-site-with-ipsec.md): the full steps.
- [Remote access VPN](remote-access-vpn.md): WireGuard tunnels and peers for people.
- [Routing](routing.md): path policies, VRFs and BGP.
- [Cluster and HA](cluster-and-ha.md): sites, nodes and the cluster.
- Feature reference: [VPN](../features/network/vpn.md), [Wizard: Site-to-site VPN](../features/wizards/site-to-site-vpn.md).
- Background: [Cluster and HA](../architecture/cluster-and-ha.md).

# Citations

- `page`: [The VPN page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `model`: [The IPsec tunnel, fabric, site and node kinds](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `wizards`: [The Site-to-site VPN wizard](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `overview`: [The VPN overview](https://github.com/dateo/testudo/blob/main/internal/overview/defs/vpn.json)
- `nat`: [ADR 0048: NAT traversal](https://github.com/dateo/testudo/blob/main/docs/decisions/0048-nat-traversal.md)

[^page]: The VPN page
[^model]: The IPsec tunnel, fabric, site and node kinds
[^wizards]: The Site-to-site VPN wizard
[^overview]: The VPN overview
[^nat]: ADR 0048: NAT traversal
