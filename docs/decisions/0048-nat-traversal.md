---
type: Architecture Decision
title: "ADR: NAT traversal; the fabric finds its way through NAT, a relay carries what cannot"
description: "Sites behind NAT find each other through what a reachable member already sees of them (no STUN), punch a direct WireGuard path with the observed port, and fall back to routing through a site that reaches both; nodes without a public address serve their VPN through a relay that forwards only ciphertext over QUIC datagrams on 443/udp, on a member or, opt-in, run by dateo."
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
sites, a public n1 and n2 and n3 each behind their own NAT:

| Case | Result |
|---|---|
| public ↔ NATed | Works. n1 learns the NATed side from its keepalives: `100.64.2.1:18888`, `100.64.3.1:57238`. |
| NATed ↔ NATed, direct | No tunnel, with cone NAT (`masquerade`) and symmetric NAT (`masquerade fully-random`). n2 keeps sending to the configured `100.64.3.1:52002`, which the other NAT drops. |
| NATed ↔ NATed, through n1 | No route. In `full_mesh` a node announces only its own networks (`internal/frrender/render.go`, `PrefixListOut = Announce`); only a `hub_spoke` hub passes on what it learns. |

Even plain masquerade changed the source port. So a configured port is
never what a NATed node is reached at, and two NATed sites never find
each other by accident.

Pangolin, a comparable product, uses three tiers for this: same-LAN
detection, hole punching coordinated by its control plane, and a relay
that only forwards encrypted packets. Its clients are agents that can
switch paths. Testudo must also keep plain wg-quick peers working.

## Decisions

1. **The model holds intent, never paths.** Candidates, the chosen
   path, NAT behaviour and relay flows are runtime state of the
   WireGuard stage. They are shared between members over the member API,
   never through Raft. The model says only what is allowed:
   `fabric.traversal` (`off`, `punch`, `punch_and_transit`; default
   `punch_and_transit`), an optional uplink endpoint with
   `connects_out`, and the relay a tunnel uses. A path history
   (`local`, `direct`, `punched`, `transit`, `relay`, with timestamps) goes
   into SQLite for replay, with public keys and addresses only.

2. **Discovery without STUN: a reachable member already sees it.**
   Kernel WireGuard owns its listen socket, so a node cannot ask a STUN
   server from that port. It does not have to. A member with a reachable
   uplink (an *anchor*) that has a session with a NATed node sees in
   `wgctrl` the exact address and port the NAT mapped the node's WireGuard
   port to. That is the reflexive candidate. Anchors publish
   `(node, color) → endpoint, seen at` over the member API. Nodes also
   publish their LAN addresses on the fabric's colors as local
   candidates. Without an anchor nothing can be discovered, and the
   console says so ("no anchor: traversal impossible").

3. **Fabric pairs punch with the observed port.** For a pair where
   neither side is reachable, or that has had no handshake for two
   keepalive intervals:
   - The member with the lower `mesh_index` coordinates (no election). It
     proposes a start time over the member API.
   - At that time both sides set the peer's endpoint through `wgctrl`, to
     the LAN candidate first, then the reflexive one, then the configured
     uplink. They send keepalives every second for 10 s.
   - A handshake keeps the endpoint and restores the normal keepalive.
     Without one, the next candidate is tried.
   - The pair is checked again every 5 minutes and whenever a reflexive
     endpoint changes, because NATs rebind.

   This works through NATs whose mapping does not depend on the
   destination. It does not work through symmetric NATs, and the path
   state says which kind it met.

4. **What cannot punch routes through a site that reaches both.** When
   a pair has no direct path, its tunnel is marked `path: transit` in the
   mesh plan. For that pair only, the members that reach both sides pass
   on the stuck sites' networks to each other, with `next-hop-self`, and
   BGP carries the traffic. This needs no new data path.

   The transit site decrypts and encrypts again. That is acceptable: it is
   a cluster member, holds the replicated model and runs the same
   firewall. An installation that must never have plaintext on a third
   member turns transit off (`fabric.traversal: punch`) and relays the
   pair instead (decision 5).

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

- An outbound-only node becomes legal and explicit (`connects_out`).
  `uplinks[].endpoint` is the first candidate, not the only truth.
- The WireGuard stage owns peer endpoints at runtime. The model's
  endpoint is where it starts.
- A relay is a new dependency (a QUIC library). It goes into the
  third-party licences, and its datagram support is checked before
  milestone N1.5.
- The fabric test above becomes the regression test. Once the tiers are
  built, it asserts direct paths for cone NAT, transit or relay for
  symmetric NAT, and reachability in both.
- Secrets stay where they are: a relay never sees a key, and the
  registration token for dateo's relay lives in the secret store.

## Milestones

1. N1.2: LAN candidates and discovery through anchors, shown read-only.
2. N1.3: hole punching for fabric pairs; `connects_out`, optional uplink
   endpoint.
3. N1.4: transit for stuck pairs (`path: transit`, the per-pair out-list,
   alerts).
4. N1.5: `wg_relay` on a member, the relay client, loopback flows, firewall
   rendering; a wg-quick client reaches a node behind CGNAT.
5. N1.6: dateo's relay (opt-in); TCP/TLS fallback and path switching in
   the iOS app.

Each milestone updates the model pages, `docs/architecture/wireguard.md`
and the user guides it touches.

## Open

- Whether full-mesh iBGP needs a temporary reflector role on the transit
  site, or whether passing on per pair is enough. N1.4 decides this with
  the fabric test.
- Whether to build a desktop client. It is needed for decision 7 and for
  device posture beyond phones.
- Whether customers require that fabric traffic is never plaintext on a
  third member. If so, the default becomes `punch` with a relay.
