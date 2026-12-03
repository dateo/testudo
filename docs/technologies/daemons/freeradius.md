---
type: Technology
title: "FreeRADIUS"
description: "The RADIUS server of network access control (802.1X and MAB): built by Testudo as its own package, configured from the model, deciding through Testudo."
tech: build:freeradius, deb:adduser, deb:acl, deb:winbind, go:layeh.com/radius
status: draft
tags: [nac, radius, 802.1x]
sources:
  - id: sources
    resource: "https://github.com/dateo/testudo/blob/main/packaging/freeradius/SOURCES"
    title: "The FreeRADIUS source Testudo builds"
  - id: radrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/radrender/"
    title: "The RADIUS renderer"
  - id: radstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/radstage/stage.go"
    title: "The RADIUS stage"
  - id: nac
    resource: "https://github.com/dateo/testudo/blob/main/internal/nac/"
    title: "Network access control"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# FreeRADIUS

FreeRADIUS is the most widely used RADIUS server: 802.1X with EAP-TLS, PEAP and TTLS, MAC authentication bypass, accounting.

## Why Testudo uses it

Network access control needs a RADIUS server that switches and access points speak to. FreeRADIUS does every EAP method; Testudo decides the policy and FreeRADIUS does the protocol.

## How Testudo uses it

Testudo builds FreeRADIUS from a pinned source release into the package `testudo-radius` (adduser and acl for its install scripts; winbind for `ntlm_auth` against Active Directory).[^sources] The RADIUS renderer writes its configuration, the RADIUS stage checks and applies it into `/run/testudo-radius`, and FreeRADIUS asks Testudo's decision API for each request.[^radrender][^radstage] The NAC engine and the directory checks use the layeh.com/radius library for their own RADIUS packets.[^nac] See [NAC](../../architecture/nac.md).

## Debugging

- `radiusd -XC` against the rendered configuration repeats the check; `radiusd -X` runs it in the foreground with every packet.
- `radtest` or `eapol_test` from another host send a request; the NAC log shows the decision and why.
- System › Health shows the server and the decision API.

## Upstream

- [FreeRADIUS](https://freeradius.org/)
- [layeh.com/radius](https://github.com/layeh/radius)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `FreeRADIUS` | 3.2.10, package revision 5 | GPL-2.0-or-later | `packaging/freeradius/SOURCES` |
| `adduser` | the distribution's | the package's (Debian copyright file) | `packaging/freeradius/control.in (Depends)` |
| `acl` | the distribution's | the package's (Debian copyright file) | `packaging/freeradius/control.in (Depends)` |
| `winbind` | the distribution's | the package's (Debian copyright file) | `packaging/freeradius/control.in (Suggests)` |
| `layeh.com/radius` | v0.0.0-20231213012653-1006025d24f8 | MPL-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `sources`: [The FreeRADIUS source Testudo builds](https://github.com/dateo/testudo/blob/main/packaging/freeradius/SOURCES)
- `radrender`: [The RADIUS renderer](https://github.com/dateo/testudo/blob/main/internal/radrender/)
- `radstage`: [The RADIUS stage](https://github.com/dateo/testudo/blob/main/internal/radstage/stage.go)
- `nac`: [Network access control](https://github.com/dateo/testudo/blob/main/internal/nac/)

[^sources]: The FreeRADIUS source Testudo builds
[^radrender]: The RADIUS renderer
[^radstage]: The RADIUS stage
[^nac]: Network access control
