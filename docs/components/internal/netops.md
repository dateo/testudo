---
type: Component
title: "internal/netops"
description: "Package netops wraps Linux netlink operations (interfaces, routes, firewall, NAT) behind a uniform read/write API."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T11:03:16Z"
resource: "testudo:go/internal/netops"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/"
generated: { by: process:docgen, at: 2026-12-19T11:03:16Z }
---

# internal/netops

## Responsibility

Package netops wraps Linux netlink operations (interfaces, routes, firewall, NAT) behind a uniform read/write API.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/netops` |
| Files | 34 |

## Uses

- [internal/flows](flows.md)
- [internal/nflog](nflog.md)
- [internal/pamauth](pamauth.md)
- [internal/privsep](privsep.md)
- [internal/secrets](secrets.md)
- [internal/update](update.md)
- [internal/xdp](xdp.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/collectors](collectors.md)
- [internal/confimport](confimport.md)
- [internal/diagnose](diagnose.md)
- [internal/doctor](doctor.md)
- [internal/engine](engine.md)
- [internal/firewall](firewall.md)
- [internal/flowattr](flowattr.md)
- [internal/frrstage](frrstage.md)
- [internal/fwstage](fwstage.md)
- [internal/guacstage](guacstage.md)
- [internal/hastage](hastage.md)
- [internal/ifstage](ifstage.md)
- [internal/ipfix](ipfix.md)
- [internal/ipsecstage](ipsecstage.md)
- [internal/ipsstage](ipsstage.md)
- [internal/lbstage](lbstage.md)
- [internal/pam](pam.md)
- [internal/radstage](radstage.md)
- [internal/spirestage](spirestage.md)
- [internal/svcstage](svcstage.md)
- [internal/tui](tui.md)
- [internal/web](web.md)
- [internal/wgrender](wgrender.md)
- [internal/wgstage](wgstage.md)
- [internal/wifistage](wifistage.md)
- [internal/wireguard](wireguard.md)
- [internal/xdpstage](xdpstage.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [iproute2-and-netlink](../../technologies/daemons/iproute2-and-netlink.md)
- [nftables](../../technologies/daemons/nftables.md)
- [strongswan](../../technologies/daemons/strongswan.md)
- [wireguard](../../technologies/daemons/wireguard.md)

# Citations

- `package`: [internal/netops/](https://github.com/dateo/testudo/blob/main/internal/netops/)

[^package]: The package in the repository
