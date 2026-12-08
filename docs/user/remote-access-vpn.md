---
type: How-to
title: "Remote access VPN: tunnels and peers"
description: "WireGuard remote access in the console: the tunnel, a peer per device that belongs to a user, the configuration shown once, the handshake as the health signal, and how peers tie into firewall rules and privileged access."
status: draft
tags: [user-guide, vpn, wireguard, remote-access]
sources:
  - id: wgstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/wgstage/"
    title: "The WireGuard stage"
  - id: console
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "Tunnels and peers in the console"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Remote access VPN: tunnels and peers

Staff on the road reach the company through a WireGuard tunnel. Each of
their devices is a **peer** that belongs to a user, so the firewall knows
whose laptop a connection comes from. In the console it is
**Network › VPN**.[^wgstage] Background: [WireGuard](../wireguard.md).

## The page

| Tab | What it is for |
| --- | --- |
| **Overview** | The tunnels and their state at a glance |
| **Tunnels** | The WireGuard tunnels: device, mode, listen port, whether they run |
| **Peers** | The devices: their tunnel, user, last handshake and traffic |
| **IPsec** | Site-to-site IPsec tunnels ([Site-to-site VPN](site-to-site-vpn.md)) |
| **Fabric** | The tunnels between the sites of a cluster |

**Tunnels** lists each tunnel with its **Mode** (`road_warrior` serves
people), **Listen port**, **Running** (up or down, the port and how many
peers have a fresh handshake) and **Applied**. Brightwater has one
tunnel, `remote-staff` on `wg0`, port 51820.

![VPN tunnels: the tunnel remote-staff on wg0, port 51820, here not running on the demo node](images/vpn-tunnels.png)

On the demo node the tunnel shows *not running* and *not on this node*;
on a real node it runs.

**Peers** lists the devices with their **Handshake**, received and sent
bytes and a small trend of what they send.[^console]

![VPN peers: the staff's laptops and phones on the tunnel remote-staff](images/vpn-peers.png)

## Set up the tunnel

1. On **Tunnels**, click **Remote access VPN…**.
2. Follow the wizard: the tunnel, its zone and the zones its users may
   reach. It makes the tunnel and the rules in one go.
3. Or click **Create WireGuard tunnel** and fill in the **Listen port**,
   **Tunnel addresses**, **Zone**, the **Public endpoint** clients
   connect to, and the **Networks reachable through the tunnel**.

## Routes of a split-tunnel client

A device without **Full tunnel** routes into the tunnel only what its
user may reach, and the routes change when that changes:

- the tunnel's own network;
- the targets of the user's standing access (a policy that needs neither
  approval nor a second factor), unless a grant in force pauses it;
- the targets of the user's grants in force: added when a grant comes
  into force, gone when it ends or is revoked;
- **Routes per group**: per group of users, resources whose addresses
  the members always route into the tunnel. They only route: what a
  member may reach is still up to policies and grants;
- the **Networks reachable through the tunnel**, if you set any: every
  client routes them.

The Testudo app gets its routes from the console and gets a push when a
grant starts or ends, so it follows within one refresh. A wg-quick file
holds the routes of the moment it was downloaded. A resource behind the
proxy (https) or one that follows lookups has no routes.

## Add a device

1. On **Peers**, click **Create WireGuard peer**.
2. Pick the **Tunnel** and the **User** the device belongs to; set
   **Full tunnel** if all its traffic should go through the tunnel.
3. Click **Apply**.
4. The console shows the **Client configuration** and its QR code
   **once**: scan it on the phone or **Download** it for the laptop.

The key pair is made **in your browser**; a browser that cannot falls
back to the node, which keeps nothing. Testudo keeps only the public key:
private keys never reach its database, logs or snapshots.[^console]

## What a peer's user gives it

A peer names the **user** it belongs to. That ties it to:

- **firewall rules** that match the user's groups,
- **privileged access**: a grant opens rules for that user's devices only,
  their peers unless the policy is used from zones
  ([Privileged access](privileged-access.md)).

## Check that the tunnel works

A WireGuard interface can be *up* while the tunnel is dead. The health of
a peer is its **last handshake**:

| Last handshake | Severity |
| --- | --- |
| older than 180 s (peer with keepalive) | WARN |
| older than 300 s | ERROR |
| never | CRITICAL |

Peers in ERROR or CRITICAL are marked in the **Peers** list.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| Handshake *never* | The client does not reach the listen port | Check the path and the **Public endpoint** ([runbook](../operations/runbooks/wireguard-no-handshake.md)) |
| Packets arrive but no handshake | Keys or endpoint wrong | Make a new peer configuration |
| Handshake, but nothing reachable | Allowed IPs, or no rule or grant for the user | Check the peer's **Allowed IPs**, then the rules |
| Stale after working | The client is behind NAT without keepalive | Set **Persistent keepalive (s)**, 25 is usual |
| A grant cannot be activated | The user has no peer, and the policy is used from the VPN only | Add one for the user, or add a **from** step with zones to the policy's workflow |
| The configuration is lost | It is shown only once | Delete the peer and create a new one |

More: [Troubleshooting](troubleshooting.md).

## Related

- [Set up a remote access VPN](../how-to/remote-access-vpn.md)
- [VPN](../features/network/vpn.md), the feature
- [My WireGuard interface is up: why is the tunnel dead?](../faq/my-wireguard-interface-is-up-why-is-the-tunnel-dead.md)
- [VPNs: WireGuard and IPsec](../explanations/vpns-wireguard-and-ipsec.md), background

# Citations

- `wgstage`: [The WireGuard stage](https://github.com/dateo/testudo/blob/main/internal/wgstage/)
- `console`: [Tunnels and peers in the console](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^wgstage]: The WireGuard stage
[^console]: Tunnels and peers in the console
