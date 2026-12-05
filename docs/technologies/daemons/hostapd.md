---
type: Technology
title: "hostapd, iw and wireless-regdb"
description: "The access-point daemon Testudo runs per Wi-Fi radio, the tool the box check reads the radio with, and the regulatory database the kernel needs for the country's channels."
tech: deb:hostapd, deb:iw, deb:wireless-regdb
status: draft
tags: [wifi, hostapd, appliance]
sources:
  - id: stage
    resource: "https://github.com/dateo/testudo/blob/main/internal/wifistage/"
    title: "The Wi-Fi stage"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md"
    title: "ADR: Wi-Fi access point on the appliance"
timestamp: "2026-12-05T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T12:00:00Z }
---

# hostapd, iw and wireless-regdb

hostapd turns a Linux Wi-Fi device into an access point: it sends the
network's name, lets clients join with WPA2 or WPA3, and hands their keys
to the driver. `iw` shows and sets what the kernel knows about a radio
(nl80211). `wireless-regdb` is the database of channels and power each
country allows, which the kernel reads at boot.

## Why Testudo uses it

A small office wants one box that is router, firewall and access point.
hostapd is the access point of Linux; every driver that can be one works
with it through nl80211.[^adr]

## How Testudo uses it

The Wi-Fi stage renders one `hostapd.conf` per enabled radio from the
model's `wifi_radio` and `wifi_network` objects, checks the values in Go
(hostapd has no check of its own), and runs hostapd per radio as
`testudo-hostapd@<device>` through the privileged side.[^stage] The file
holds the passphrase from the network's credential and only root can read
it. A change restarts that radio's hostapd. The country goes in
`country_code`; the kernel applies it only if `regulatory.db` was there at
boot. `testudo-box-check` uses `iw` to say whether the card can be an
access point and on which band.

## Debugging

- `journalctl -u testudo-hostapd@wifi0` and `/var/lib/testudo/wifi/wifi0.log`: why hostapd stopped (a channel the country or the card does not allow, a device that is busy).
- `iw phy` with `info`: `AP` among the interface modes, how many networks one radio can send, and `no IR` on channels where the card may not start a network.
- `iw reg get` showing `country 00` after the country was set: `regulatory.db` was missing at boot; install `wireless-regdb` and reboot, or run `iw reg reload`.

## Upstream

- [hostapd](https://w1.fi/hostapd/)
- [iw](https://wireless.docs.kernel.org/en/latest/en/users/documentation/iw.html)
- [wireless-regdb](https://wireless.docs.kernel.org/en/latest/en/developers/regulatory/wireless-regdb.html)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `hostapd` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Suggests)` |
| `iw` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Suggests)` |
| `wireless-regdb` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Suggests)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `stage`: [The Wi-Fi stage](https://github.com/dateo/testudo/blob/main/internal/wifistage/)
- `adr`: [ADR: Wi-Fi access point on the appliance](https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md)

[^stage]: The Wi-Fi stage
[^adr]: ADR: Wi-Fi access point on the appliance
