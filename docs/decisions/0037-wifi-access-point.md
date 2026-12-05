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
bridged with the LAN by default: a separate zone lets the firewall decide
what Wi-Fi clients may reach. A radio's further networks are on bridges
of their own (W10).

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
radio per device, at most eight networks per radio and one of them on the radio's own device; and on the node: hostapd is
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

**W10. A radio's further networks are on bridges the model owns (M3,
#79).** hostapd makes the device of each further network (`<radio>_1`,
`<radio>_2` …) when it starts and removes it when it stops, after the
interface stage has run; an interface on such a device would lose its
address at every restart. So a network names a `bridge`: its zone,
address and DHCP are on an interface of the bridge, which the interface
stage makes; hostapd only joins the network's device to it (`bridge=`),
and the interface stage leaves a bridge's Wi-Fi ports to hostapd. A
radio's first network may keep the radio's own device (M1, M2); at most
one network uses it. The same bridges carry the VLANs of WPA-Enterprise
and NAC, and a wired port to another access point for roaming (M5). A
card sends up to eight networks: when it sends more than one, network
*i* gets the card's address made locally administered with *i* in its
last three bits, because hostapd needs the first network's address to
start the block the others are in. Devices on the first network join
again once when the second is added.

**W11. A guest network reaches the internet only, behind the portal.**
The Guest Wi-Fi wizard makes the zone `guest` on `br-guest` with one rule
out to `wan`, the network with its devices always apart, and the
existing captive portal on the zone (vouchers, terms, or either) with a
first batch of vouchers. It offers an open network, the portal being the
door, but proposes a passphrase posted for guests so the air is
encrypted.

**W12. WPA-Enterprise through the node's own network access (M3,
#79).** A network with security `wpa2-enterprise` or `wpa3-enterprise`
has no passphrase: each user signs in.

- **RADIUS client.** hostapd asks the node's FreeRADIUS on 127.0.0.1 as
  the network's `radius_client` (vendor `hostapd`, address 127.0.0.1).
  The client's shared secret is a credential; the stage reads it from the
  secret store into hostapd's file (root only) and hides it in the plan.
  Network access decides as for a switch: scope, mode, policies, role.
- **Passwords.** EAP-TTLS checks a password with the console's sign-in
  path (local users, directories, host PAM). An account that needs a
  one-time code is refused, because 802.1X has no step to ask for it;
  such accounts use certificates (EAP-TLS). Before this, the decision
  API's password check was never wired, so EAP-TTLS refused every
  password.
- **VLANs onto bridges the model owns.** The network lists the VLANs
  network access may hand out here, each with a bridge of this node.
  hostapd puts a session's device (an AP_VLAN device `<bss>.<vid>`) into
  that bridge (its `vlan_file`, `dynamic_vlan=1`). A session given no
  VLAN stays on the network's own device or bridge; one given a VLAN not
  listed is refused. The wizard sets each role's VLAN choice for this
  access point, so network access hands out exactly the listed VLANs. A
  role without a bridge in its zone on the node gets a new bridge
  `br-v<VID>` with an address and DHCP, made by the wizard (decided
  2026-12-05).
- **Disconnect.** hostapd's DAS listens on the client's CoA port (3799)
  for 127.0.0.1 with the shared secret. Testudo sends a Disconnect-Request
  by the station's address and session only (hostapd matches every
  attribute it gets, and knows only the outer EAP identity), from the
  loopback on the node itself, on either node of a pair. The station
  joins again and gets its new role.
- **Accounting.** hostapd reports to FreeRADIUS every 60 s. The
  identity map takes the session's user at the address the neighbour
  table knows for its MAC, so user rules apply within a minute.

**W13. A configuration profile for Apple devices (M3, #79).** iPhones,
iPads and Macs joined by hand offer only PEAP and EAP-TTLS with MSCHAPv2
inside, and refuse EAP-TTLS with PAP inside, which network access uses
(W12; PEAP stays off). An Enterprise network therefore has a download,
`GET /api/v1/wifi-networks/{id}/apple-profile`: a `.mobileconfig` with
the network, EAP-TTLS with PAP inside, the RADIUS certificate's names as
the only trusted server names and the top certificate of its chain as
the anchor. It holds no secret (the device asks for the user name and
password when it is installed), so whoever may read the network may
download it and hands it out by mail or device management. Its payload
identifiers are stable per network: a newer profile replaces the old
one. It is not signed. Android joins with EAP-TTLS and PAP from its own
settings (domain: the certificate's name). Found on the FW6D with an
iPhone, 2026-12-05, together with two FreeRADIUS fixes for network access
with only EAP-TTLS (no empty `ca_file`, no inner MSCHAPv2 without PEAP)
and a FreeRADIUS directory named by its files as well as its input.

**W14. Devices are set up at the guest portal (M3, #79).** A person must
be able to join the Enterprise network without signing in to the
console first, also with single sign-on, and an iPhone joined by hand
cannot use EAP-TTLS with PAP (W13). So the captive portal of the guest
network sets devices up (`onboard`: the Enterprise network):

- **Who.** Only a sign-in that proves an account: a password with its
  second factor, the host's PAM, OIDC or SAML. Not a voucher, the terms
  or a registration. The user must exist in the model and not be
  disabled; their roles decide nothing here, network access policy
  decides what the device reaches once it is on.
- **The grant.** That sign-in's page carries a set-up token: bound to
  the device's address and the portal, ten minutes, three issues. The
  address alone is not enough (on a guest network it can be taken over);
  the token lives only in the page, served over HTTPS.
- **The certificate.** EAP-TLS, signed by Testudo's network access
  authority that the access settings trust (EAP-TLS on, a
  `certificate_authority` of source testudo). The key (RSA 2048, what
  every phone takes) is made on the node, handed out once and kept
  nowhere: Apple devices get a `.mobileconfig` with it in PKCS#12 and
  the password beside it; Android gets the PKCS#12 file once (five
  minutes, one download) and its password on the page, and the server's
  authority to check the RADIUS server against. PKCS#12 uses the older
  encryption (3DES) that every phone opens. The certificate names the
  user (CN); the EAP-TLS identity is the user.
- **The record.** Each certificate is a `device_certificate` object
  (user, network, portal, device, serial, expiry), written by the system
  through the leader. The configuration API never creates one and lets
  only its description and labels change: deleting it revokes the serial,
  so a record made by hand could revoke any certificate of the
  authority. Deleting it revokes the certificate; disabling or deleting
  the user deletes their records, and until that has gone round the
  handshake check refuses their certificates on every member. An import
  does not bring records back.
- **Revoking ends the session.** A revocation stops the next sign-in;
  each member also disconnects its own sessions that signed in with the
  certificate (CoA Disconnect), and hostapd forgets the station's cached
  key with it, so the device cannot come back without a full EAP-TLS
  handshake. Sessions are known from the sign-ins a member saw since it
  started: after a restart a device that is still on is disconnected at
  its next sign-in only. On the FW6D with an iPhone, 2026-12-05.
- **Limits.** At most ten devices per person and network. The validity
  is a setting of the network (`device_certificate_validity`, 90 days by
  default, 24 hours to 825 days).
- **The sign-in sheet.** A phone's captive-portal sheet installs no
  profile and saves no file: the page tells the person to open the
  portal in the browser.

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

hostapd's own events (failed authentications), the access point's
thresholds in node settings, and roaming between nodes (M5). In a pair,
a change of authorization for a session on the other node's access point
is not sent: each node changes its own access point's sessions. RADIUS
over TLS for the node's own access point is not needed (the loopback).
