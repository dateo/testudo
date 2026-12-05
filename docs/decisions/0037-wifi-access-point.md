---
type: Architecture Decision
title: "ADR: Wi-Fi access point on the appliance"
description: "How a node runs its own Wi-Fi: wifi_radio and wifi_network objects, hostapd started per radio by the privileged side, the passphrase in a credential, Go validation as the dry run, and a zone of its own for Wi-Fi."
status: draft
tags: [wifi, hostapd, appliance, interfaces, zones]
timestamp: "2026-12-05T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T12:00:00Z }
---

# ADR: Wi-Fi access point on the appliance

Status: **accepted 2026-12-05** for the first milestone (M1, issue #77):
one radio, one network per radio, WPA2/WPA3-Personal, in a zone of its
own. Several networks per radio, WPA-Enterprise and the guest network
follow in M3 (#79), health in M4 (#80), roaming between two nodes in
M5 (#81).

## Why

Testudo watches Wi-Fi as a client (`internal/collectors/wifi.go`), but
nothing could make a radio an access point. The Protectli FW6D appliance
has a Wi-Fi card in its mPCIe slot, and a small office wants one box
that is router, firewall and access point.

The card tested on the first box is a Qualcomm Atheros AR9462 (AR5B22,
driver `ath9k`, device `wlp7s0`). `iw list` shows AP mode and at most 8
access-point interfaces on one channel. Its EEPROM holds the world
regulatory domain `0x6a`, under which the driver marks every 5 GHz
channel *no-IR*: the card can run an access point on 2.4 GHz only
(channels 1–11 in Germany). Debian's kernel has no
`CONFIG_ATH_USER_REGD` to override that, and Testudo does not try to.

## Decisions

**W1. Two kinds, node-only.** `wifi_radio` is the hardware: the device,
band, channel, width and country. `wifi_network` is what clients see:
the SSID, the security, the passphrase's credential, hidden, client
isolation. A network names its radio. Both live on the node, like bridges
and PPPoE links, because a radio is a piece of one box.

**W2. Wi-Fi gets a zone of its own.** The network's device (the radio's
device in M1) is put in a zone by an ordinary interface object, with its
address, DHCP scope, DNS and NAT as for any other network. Wi-Fi is not
bridged with the LAN by default: a bridge would need hostapd to add the
device after AP mode is up, and a separate zone lets the firewall decide
what Wi-Fi clients may reach.

**W3. hostapd per radio, through the privileged side.** The stage
`internal/wifistage` renders one `hostapd.conf` per enabled radio and
runs hostapd as the per-interface daemon `hostapd`
(`internal/netops/daemons.go`), under systemd as `testudo-hostapd@<device>`
so Wi-Fi stays up while Testudo restarts. A changed file restarts that
radio's hostapd; hostapd reads its file only at a start. The stage runs
after the interfaces and before the services.

**W4. The passphrase is a credential.** A network refers to a credential
of type `psk`. Its value is in the node's secret store and reaches only
the rendered file (mode 0600, in the stage's root-only directory), filled
in by `confstore.State.WithSecrets` like every other secret of a renderer.
The plan shows it masked (`Redact`). It is never in the model, a log or
SQLite.

**W5. The dry run is Testudo's own validation.** hostapd has no option to
check a file without starting. The stage checks instead, before anything
changes: the SSID (1–32 bytes, one line), the passphrase (8–63 printable
characters, or 64 hex digits), the channel for the band, the width for
the band and the channel, WPA3 with protected management frames, one
radio per device, one network per radio; and on the node: hostapd is
installed, the device exists and is a wireless device. A file hostapd
still refuses shows when it starts, and the apply's health check rolls the
change back.

**W6. The country is set per radio, and the regulatory database comes
with the image.** hostapd sets the country from `country_code` with
`ieee80211d`. The kernel reads `regulatory.db` once, at boot: the image
carries `wireless-regdb`, or the country cannot take effect until the
next boot. DFS channels (5 GHz, `ieee80211h`) are allowed by the model
but not offered first; a card in the world domain cannot use them anyway.

**W7. Need-to-know by default (M2, #78).** Wi-Fi reaches the internet
and nothing else until someone opens more: the factory network's zone
`wifi` has one rule, to `wan`; Wi-Fi to the LAN stays dropped; SSH and
the console answer only from the policy's management zones, which do not
include `wifi`. A new network keeps its devices apart (`isolate`), asks
for a passphrase of at least 12 characters, and the wizards offer no open
network (a guest network with a portal is M3). More reach is a rule for
exactly that, or an access grant for the person who needs it (ZTNA).

**W8. The factory network makes the zone, not the network.** With
`wifi=<device>` in `--factory-network` and the device present at the
first start (it has `phy80211`), the factory network makes the zone, the
card's interface (`192.168.50.1/24` unless `wifi-address` says
otherwise), DHCP, the resolver there and the rule out. It makes no radio
and no network: there is no passphrase it could choose that is not a
shared default. First setup's Wi-Fi step, or the Wi-Fi network wizard,
makes them with the operator's passphrase. A box without the card gets
no zone, so DHCP never waits on a device that is not there.

**W9. An access point's health is its own (M4, #80).** The Wi-Fi
collector tells a radio in access-point mode from a client card: its
clients come from nl80211's station dump, and how busy its channel is
from the survey's busy and active times between two polls. The node's
radios appear as access points of the controller **This node**, so the
access-point pages, the series `ap_clients` and the checks treat them
like a controller's. The subsystem `wifi` in Health is degraded while
hostapd on an applied radio does not run or the radio does not send.
Clients are shown by MAC only; who they are stays on the pages that
already decide who may see it (need-to-know).

## Consequences

* The appliance image gains `hostapd`, `iw`, `wireless-regdb` and
  `firmware-atheros`, a `.link` file for a stable radio name, and
  `testudo-box-check` lines for the radio.
* A change to a radio or a network restarts that radio's hostapd: Wi-Fi
  clients reconnect. A rollback over Wi-Fi drops the client that made the
  change; the docs say so.
* 5 GHz needs another card (ath10k or mt7915 with a country domain).
  That is a later decision.

## Not now

Several networks per radio (hostapd creates their devices after the
interface stage has run), WPA-Enterprise and VLANs per network, the
guest network, hostapd's own events (failed authentications), the
access point's thresholds in node settings, and roaming between nodes:
M3 and M5, and after M4.
