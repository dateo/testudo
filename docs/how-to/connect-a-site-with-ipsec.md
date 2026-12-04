---
type: How-to
title: "Connect a site with IPsec"
description: "An IKEv2 tunnel to another site or a cloud VPN gateway, with a pre-shared key, a zone for the tunnel and the rules both ways."
status: draft
tags: [vpn, ipsec]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: ipsecstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ipsecstage/stage.go"
    title: "The IPsec stage"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Connect a site with IPsec

## With the wizard

Start **Site-to-site VPN** from Network › [VPN](../features/network/vpn.md).[^wizards]

1. **The other site:** a name, its address or host name, and its networks
   (routed through the tunnel).
2. **This site:** the node, the networks here (empty offers everything)
   and the zones here the other site may reach.
3. **Key:** a pre-shared key made in the browser. Give it to the other
   site now: it is not shown again.
4. **Review**, create and apply.

## What it makes

- a zone for the tunnel (default drop);
- the [IPsec tunnel](../model/ipsec_tunnel.md) with a device such as `ipsec123`, started
  at once;
- the interface that puts that device into the zone;
- a rule each way between the tunnel's zone and each zone you picked.

strongSwan runs as `testudo-ipsec.service` while there are tunnels.[^ipsecstage]

## Before the first tunnel

Only one charon can run. Disable the distribution's:
`systemctl disable --now strongswan-starter`.

## Check it

The VPN page shows whether each tunnel is up. `journalctl -u
testudo-ipsec` and `/var/lib/testudo/ipsec/charon.log` show the
negotiation. See [strongSwan](../technologies/daemons/strongswan.md).

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `ipsecstage`: [The IPsec stage](https://github.com/dateo/testudo/blob/main/internal/ipsecstage/stage.go)

[^wizards]: The wizards
[^ipsecstage]: The IPsec stage
