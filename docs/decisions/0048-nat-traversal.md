---
type: Architecture Decision
title: "ADR: NAT traversal; the fabric finds its way through NAT, a relay carries what cannot"
description: "Sites behind port-preserving NAT already reach each other; sites behind remapping NAT learn each tunnel's mapping from a probe a reachable member sees (no STUN), punch a direct WireGuard path with the observed port, and fall back to routing through a site that reaches both; nodes without a public address serve their VPN through a relay that forwards only ciphertext over QUIC datagrams on 443/udp, on a member or, opt-in, run by dateo."
status: draft
tags: [wireguard, fabric, vpn, nat]
timestamp: "2026-12-18T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-18T00:00:00Z }
---

# ADR: NAT traversal; the fabric finds its way through NAT, a relay carries what cannot

Status: **proposed 2026-12-18** (N1 of the gap analysis against Pangolin).

## Why

Every WireGuard path in Testudo is static. A fabric node's uplink names
the address the other sites reach it at, and a road-warrior tunnel names
one endpoint that goes into every client's configuration. That holds
while one side of every path is reachable. It does not hold for two
sites behind NAT, for a box behind CGNAT, or for a client on a network
that blocks UDP.

A real-kernel test (`cmd/testudo/fabric_nat_e2e_linux_test.go`, run as
root in a Debian 13 VM on 2026-12-18) measured today's fabric with three
sites, a public n1 and n2 and n3 each behind their own NAT. The NAT boxes
drop what nobody inside asked for, as home routers do:

| Case | Port-preserving NAT (`masquerade`) | Symmetric NAT (`masquerade fully-random`) |
|---|---|---|
| public ↔ NATed | Works; n1 sees the configured ports (`100.64.2.1:52001`). | Works; n1 sees other ports (`100.64.2.1:10475`). |
| NATed ↔ NATed, direct | **Works.** Both sides send to the configured endpoints; their packets cross and open both NATs. | No tunnel. Each NAT gives the other destination yet another port. |
| NATed ↔ NATed, through n1 | Not needed. | No route. In `full_mesh` a node announces only its own networks (`internal/frrender/render.go`, `PrefixListOut = Announce`); only a `hub_spoke` hub passes on what it learns. |

A first run had NAT boxes that accepted unsolicited packets. Then the
other side's early packet stays in the box's conntrack, the box moves
the inside's mapping to another port, and even the port-preserving case
had no tunnel. A box like that also blocks a later punch until the stale
entry expires.

So what is stuck are pairs behind NATs that change the port: symmetric
NATs, and NATs (many CGNATs) that remap but keep the mapping for every
destination.

Pangolin, a comparable product, uses three tiers for this: same-LAN
detection, hole punching coordinated by its control plane, and a relay
that only forwards encrypted packets. Its clients are agents that can
switch paths. Testudo must also keep plain wg-quick peers working.

## Decisions

1. **The model holds intent, never paths.** Candidates, the chosen
   path, NAT behaviour and relay flows are runtime state of the
   WireGuard stage. They are shared between members over the member API,
   never through Raft. The model says only what is allowed:
   `fabric.no_transit` (transit is on unless it is set, decision 4), an
   uplink without an address for a node nothing reaches (it connects
   out), and the relay a tunnel uses. Punching has no switch: it touches
   only pairs without a handshake, and only their peer's endpoint. A path history
   (`local`, `direct`, `punched`, `transit`, `relay`, with timestamps) goes
   into SQLite for replay, with public keys and addresses only.

2. **Discovery without STUN: a probe from the tunnel's own port, seen by
   a reachable member.** Every fabric pair has its own device and port
   (`internal/mesh`), and a NAT maps each port on its own. What a member
   with a reachable uplink (an *anchor*) sees of a NATed node in `wgctrl`
   is the mapping of the node's port *towards the anchor*, not of its
   port towards a third site. Kernel WireGuard owns its sockets, so no
   STUN request can leave from them either.
   - The privileged helper sends a small UDP probe from the pair's port
     through a raw socket, to a discovery port on the anchor. The NAT
     maps it like the tunnel's own packets. The anchor reports the
     source it saw, `(node, device) → address:port, seen at`, over the
     member API. Measured: the probe from B's port towards C showed
     exactly the mapping conntrack had for B → C.
   - Two probes from the same port to two anchor ports tell the NAT
     apart: the same mapping means it keeps the mapping for every
     destination (punching works), two mappings mean it is symmetric
     (transit or relay).
   - An anchor is a peer whose tunnel shook hands in the last 180 s at
     exactly its configured endpoint, on the tunnel's color. Every member
     listens on two discovery ports, `port_base - 1` and `port_base - 2`
     (firewall rule "fabric: discovery"). A node probes each tunnel from
     its port to both ports of the first anchor, or to two anchors when
     there are two, and asks the anchors over the member API
     (`POST /cluster/v1/fabric-probe`) where the probes came from. The
     probe carries `testudo-probe/1 <nonce>`; the nonce goes only into the
     probe and over the member API, so nobody can plant an answer.
   - The result per tunnel is runtime state: the address and port seen,
     and `preserves_port`, `keeps_mapping`, `symmetric`, `unknown` (one
     answer, another port), `no_answer` or `no_anchor`. It is measured
     every 5 minutes, and every 30 s for a tunnel without a handshake or
     without an answer that settles it (`no_answer`, `no_anchor`, `unknown`);
     the fabric card shows it read-only.
   - The helper's probe is narrow: from a fabric device's listen port
     only (it checks the device), to an IPv4 address and a port above
     1021, with a fixed payload.
   - Nodes also publish their LAN addresses on the fabric's colors as
     local candidates (with N1.3, which uses them). Without an anchor
     nothing can be discovered, and the console says so (`no_anchor`).

3. **Fabric pairs punch with the observed port.** For a pair without a
   handshake for 180 s, once discovery knows the coordinating end and
   found no symmetric NAT there:
   - The member with the lower fabric index coordinates (no election). It
     proposes a start time 2 s ahead over the member API
     (`POST /cluster/v1/fabric-punch`), with its end's candidates: the
     reflexive address of the pair's port from discovery, and its LAN
     address with the pair's port. The peer answers with its own.
   - From the start time on, both sides step through the same list in
     12 s steps, in lockstep: the LAN addresses when both reflexive
     addresses share one public address (one NAT), then the reflexive
     ones unless either end is behind symmetric NAT, then the configured
     ones. Each step sets only the peer's
     endpoint, through the helper's `fabric_endpoint` operation (audited).
     The engine's path probes over the tunnel make WireGuard send its
     handshakes there; the keepalive stays as it is.
   - A handshake ends the punch. The WireGuard stage leaves an endpoint
     that is an address where it is, so the punched endpoint stays while
     the pair keeps shaking hands, and WireGuard follows the peer if it
     roams.
   - A pair still without a handshake is tried again after 5 minutes,
     after 30 s while the peer's discovery has no result yet, and at once
     when this end's candidates change, because NATs rebind.
   - Measured (`TestFabricPunchThroughRemappingNAT`): NATs that move every
     port into 40000-40999 but keep one mapping per port (Linux
     masquerade with a port range) are found as `keeps_mapping`, and the
     pair punches through at the discovered ports. A node without an
     address is reached the same way (`TestFabricPunchToNodeWithoutAddress`).
   - A node with an uplink without an address has no endpoint at its
     peers: it connects out, and the pairs behind NAT reach it by
     punching.

   This works through NATs whose mapping does not depend on the
   destination. It does not work through symmetric NATs, and the path
   state says which kind the probes found. The fabric card shows the
   last punch per pair.

4. **What has no tunnel of its own routes through a site that reaches
   both (transit), and BGP decides when.** No member has to detect a
   stuck pair. In a `full_mesh` fabric every node passes on what it
   learns from the other sites, and every node takes what a peer passes
   on only as a second choice:
   - The routes for the networks the peer stands for itself keep their
     preference (100, or 200 for the measured best color). What the peer
     passes on from other sites gets local preference 50. It is never
     chosen while a direct route exists, and never shares a multipath
     set with one.
   - With different AS numbers per site, eBGP puts the passing node in as
     the next hop and its AS into the path. In one AS, passing on is route
     reflection with `next-hop-self force`, as on a hub.
   - The firewall lets traffic between the fabric's networks pass from
     one tunnel to another, ahead of the operator's rules, like the
     fabric's own input.

   When a direct tunnel dies, BGP (with BFD in about a second) withdraws
   its routes and the transit routes take over. When it comes back, they
   step aside. This needs no new data path and no runtime state.

   The transit site decrypts and encrypts again. That is acceptable: it is
   a cluster member, holds the replicated model and runs the same
   firewall. An installation that must never have plaintext on a third
   member sets `fabric.no_transit` and relays the pair instead
   (decision 5).

5. **A relay forwards only ciphertext, over QUIC datagrams on 443/udp.**
   A new kind, `wg_relay` (`type: member | dateo`), runs a UDP forwarder
   (`internal/wgrelay`) that holds no WireGuard key.
   - The node behind NAT keeps one association to the relay: QUIC with
     datagrams (RFC 9221) on 443/udp, authenticated by the member's
     identity, or by a registration token for the relay run by dateo.
   - The relay allocates a public UDP port per tunnel, maps each client's
     address and port to a flow ID, and forwards the datagrams. Flows,
     bandwidth and idle time have limits.
   - On the node, the relay client in the privileged helper opens one
     loopback UDP socket per flow. Each client therefore reaches kernel
     WireGuard from its own `127.0.0.1:<port>`, and roaming and per-peer
     state work unchanged. The collector maps those endpoints back to the
     clients' real addresses for the views and the flow engine.
   - `wg_tunnel.relay` names the relay. When the node has no reachable
     endpoint, client configurations name `relay:port`, so plain wg-quick
     peers work as before.
   - A relay on a member renders its ports into that member's input chain
     from the model, like every other port.
   - QUIC was chosen over a framed UDP protocol of its own for the
     handshake, congestion control and its standing on 443/udp.

6. **dateo runs a relay, opt-in.** It is meant for single boxes behind
   CGNAT without a member that can relay. It is off by default in
   `node_settings`, forwards ciphertext only, and learns only addresses,
   ports and byte counts. That is the same footing as the push relay of
   ADR 0042.

7. **Networks that block UDP are reached by agents only.** WireGuard over
   TCP/TLS on 443 through the relay, and choosing between a direct and a
   relayed path, need code on the client. That means the iOS app (ADR 0042)
   and, if one is built, a desktop client. A plain wg-quick peer keeps one
   static endpoint.

8. **It shows, and it alerts.** The WireGuard views (TUI and web) get a
   path column per peer and fabric pair: `local`, `direct`, `punched`,
   `transit via <site>` or `relay <name>`, and the NAT kind when known.
   - WARN when a pair falls back to transit or relay.
   - ERROR when no anchor exists.
   - INFO when a direct path recovers.
   - The handshake ladder is unchanged.
   - Relay flows, bytes and drops feed the WireGuard sub-score.
   - Path changes are a replayable event kind.

## Consequences

- An outbound-only node becomes legal and explicit: an uplink without an
  address.
  `uplinks[].endpoint` is the first candidate, not the only truth.
- The WireGuard stage owns peer endpoints at runtime. The model's
  endpoint is where it starts.
- A relay is a new dependency (a QUIC library). It goes into the
  third-party licences, and its datagram support is checked before
  milestone N1.5.
- The fabric test above is the regression test. It asserts the direct
  path behind port-preserving NATs now; once the tiers are built, it
  asserts transit or relay for symmetric NAT and reachability in both.
- The privileged helper gets one more operation: send a probe from a
  fabric device's port. It is limited to the fabric's ports and the
  anchors' discovery port, and logged like every other.
- Secrets stay where they are: a relay never sees a key, and the
  registration token for dateo's relay lives in the secret store.

## Milestones

Transit comes first (decided 2026-12-18, after the measurement): it
makes symmetric NAT work with BGP alone, while discovery and punching
help only NATs that remap the port but keep it for every destination.

1. N1.4: transit (`fabric.no_transit`, passing on behind every direct
   route, the firewall's transit rule).
2. N1.2: discovery through probes and anchors, shown read-only.
3. N1.3: hole punching for fabric pairs with the observed port and LAN
   candidates; uplinks without an address.
4. N1.5: `wg_relay` on a member, the relay client, loopback flows, firewall
   rendering; a wg-quick client reaches a node behind CGNAT.
5. N1.6: dateo's relay (opt-in); TCP/TLS fallback and path switching in
   the iOS app.

Each milestone updates the model pages, `docs/architecture/wireguard.md`
and the user guides it touches.

## Open

- Whether to build a desktop client. It is needed for decision 7 and for
  device posture beyond phones.
- Whether customers require that fabric traffic is never plaintext on a
  third member. If so, the default becomes `punch` with a relay.
