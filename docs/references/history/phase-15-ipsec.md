---
type: Reference
title: "Phase 15: IPsec site-to-site"
description: "Partners, branch offices running other vendors' firewalls and cloud VPN gateways (AWS, Azure, Google) speak IKEv2/IPsec, not WireGuard."
status: deprecated
tags: [moved]
timestamp: "2026-11-21T20:39:20Z"
generated: { by: docs-agent/1, at: 2026-11-21T20:39:20Z }
---

# Phase 15: IPsec site-to-site

Partners, branch offices running other vendors' firewalls and cloud VPN
gateways (AWS, Azure, Google) speak IKEv2/IPsec, not WireGuard. Testudo
runs strongSwan for it, as a managed daemon like FRR or Kea.

## Model

`ipsec_tunnel` (per node): the tunnel's XFRM device and interface id, the
peer's address (empty: only answer a peer that connects), local and peer
identities, a pre-shared key (a model secret, at least 20 characters), the
local and remote networks, IKE and ESP proposals (defaults: AES-GCM with
ECP-384 first, AES-SHA2 with MODP-2048 after), start action, dead peer
detection.

## How it is applied

* **Route-based.** Each tunnel has an XFRM device of its own, made by the
  interface stage (the tunnel's interface id ties its policies and SAs to
  that device). An interface of the model puts the device in a zone, so
  rules, NAT and flows treat the tunnel like any interface; FRR routes the
  remote networks through it, and BGP can announce them.
* **charon over vici.** The `ipsec` stage runs strongSwan's charon while
  there are tunnels (`testudo-ipsec.service` under systemd, so tunnels stay
  up while Testudo restarts) and the privileged side loads the connections
  and keys over charon's control socket with govici (MIT). It loads what
  the model has and unloads only what it loaded before (prefix `t-`); a
  removed tunnel's SAs are terminated. swanctl is never run.
* **Secrets.** The pre-shared keys go from the model to charon in memory;
  they are not in strongswan.conf, are masked where an artifact is shown,
  and the audit log records only the connection names.
* **Packet filter.** IKE (UDP 500 and 4500 for NAT traversal) and ESP are
  accepted from each tunnel's peer, or from anyone for a tunnel that only
  answers or names its peer by host name.
* **Peer identity.** Without an explicit identity, the peer authenticates
  as its address; the key is filed under that identity.

The console's VPN section lists each tunnel's IKE state, whether the
tunnel (child SA) is up, the peer, and the traffic.

## Tests

* Unit: defaults, the answering-only tunnel, redaction, a clash of
  interface ids and a proposal that would inject options.
* Real kernel: a tunnel from the model to a partner's policy-based
  strongSwan (configured with swanctl, in its own namespace and /run)
  comes up, a ping between the two LANs goes through the tunnel's device,
  and the tunnel and charon go when the model drops it.

## Open

* Certificate authentication (the model's PKI) and EAP for remote users.
* Policy-based tunnels without an XFRM device.
