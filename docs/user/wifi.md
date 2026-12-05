---
type: How-to
title: "Wi-Fi: the node as an access point"
description: "Sending a Wi-Fi network from the node's own card: the Wi-Fi zone of the factory network, the Wi-Fi step of first setup, the Wi-Fi network wizard, what devices on Wi-Fi may reach, and what to do when a device cannot join."
status: draft
tags: [user-guide, wifi, hostapd, appliance]
sources:
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md"
    title: "ADR: Wi-Fi access point on the appliance"
  - id: factory
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/factorynet.go"
    title: "The factory network"
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "First setup and the Wi-Fi network wizard"
  - id: stage
    resource: "https://github.com/dateo/testudo/blob/main/internal/wifistage/"
    title: "The Wi-Fi stage"
timestamp: "2026-12-05T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T18:00:00Z }
---

# Wi-Fi: the node as an access point

A node with a Wi-Fi card can send a Wi-Fi network itself: a small office
needs no access point next to the firewall. Testudo runs hostapd for the
card and gives the network a zone of its own.[^adr] At Brightwater's
branch the box sends "Brightwater" for the staff's laptops and phones.

In the console it is **Network › Interfaces**, tabs **Wi-Fi radios** and
**Wi-Fi networks**.

## What Wi-Fi may reach

Wi-Fi follows need-to-know: a device on Wi-Fi reaches **the internet and
nothing else**.

- Wi-Fi to the LAN is dropped. To let Wi-Fi reach a printer or a server,
  add a rule for exactly that, or an access grant for the person who
  needs it.
- SSH and the console do not answer from Wi-Fi: they answer from the
  firewall policy's management zones, the LAN out of the box.
- Devices on one network are kept apart from each other (*Apart*). Choose
  *Together* only when they must find each other, such as a phone that
  casts to a TV.
- There is no open network for staff. Visitors get a guest network with
  the captive portal (see [Guest Wi-Fi](#guest-wi-fi) and
  [Guest access](guest-access.md)).

## Out of the box

A new appliance with a Wi-Fi card (the Protectli FW6D with its card
named `wifi0`) makes, at its first start, the zone **wifi** next to wan
and lan:[^factory]

- the card's interface `wifi0` with `192.168.50.1/24`;
- DHCP for `192.168.50.100` to `.199`, and the resolver answering there;
- the rule `wifi-to-wan`: Wi-Fi goes out through the uplink.

No network is sent yet: its name and passphrase are yours. A box without
the card gets no zone for it.

## Set up Wi-Fi in first setup

First setup has a **Wi-Fi** step when the node has the zone wifi.[^wizards]
For a home or a small office it is preselected.

![The Wi-Fi step of first setup: Set up a Wi-Fi network now, the network name, WPA2 and WPA3, the passphrase, the country DE, devices apart, and the note that Wi-Fi reaches the internet only](images/wifi-first-setup.png)

1. Leave **Set up a Wi-Fi network now** selected.
2. Type the **network name** (what phones show) and a **passphrase** of
   12 to 63 characters.
3. Keep **WPA2 and WPA3** unless an old device fails to join; then make a
   second change to *WPA2 only*.
4. Check the **country**: it decides which channels and power the radio
   may use.
5. Finish the setup and confirm the change in the bar at the top.

The passphrase becomes a credential in the node's secret store. It is
not shown again, and it is not in the model, the logs or the audit
log; only the root-readable hostapd configuration on the node holds it.

## The Wi-Fi network wizard

On **Interfaces › Wi-Fi networks**, **Wi-Fi network…** sets up a network
on any node with a card, also one without the zone wifi.

![The Wi-Fi network wizard, step Who may: the firewall's address on Wi-Fi 192.168.50.1/24, the internet yes, and no other zones picked](images/wifi-wizard.png)

1. **Radio**: the node, the card's device (`wifi0`), the band and the
   channel. A device that has a radio keeps its band and channel.
2. **Network**: the name, the security, the passphrase, the country and
   whether devices are apart.
3. **Who may**: the firewall's address on Wi-Fi (when the card has no
   interface yet), the internet, and any other zones Wi-Fi may reach.
   Pick none unless a device on Wi-Fi needs one.
4. **Review**: everything it makes, applied as one change.

A radio sends one network for now. Several networks per radio, enterprise
sign-in (802.1X) and guest Wi-Fi come later.

## Guest Wi-Fi

The **Guest Wi-Fi** wizard (on the Wi-Fi pages, under **Guests**, or
Ctrl K) sends a guest network from the same card, next to your own:

- **Radio**: the node and the card. A card sends up to eight networks.
- **Network**: the name (default *Guests*) and how guests join: with a
  passphrase you post for them (the default, the air is encrypted) or
  open, where the portal is the only door. Guests' devices never see each
  other.
- **Sign-in**: the address for guests (default `192.168.60.1/24`), how
  they get in (a voucher, the terms of use, their account, or a choice
  of two), how long a sign-in lasts, and how many vouchers to print now.
  An account signs in as on the console and the VPN, with its second
  factor.

It makes the zone **guest** on the bridge `br-guest` with DHCP and the
resolver, one rule out to the internet, the network, the captive portal
on the zone and a first batch of vouchers. Guests reach the internet and
nothing else: no other zone, no SSH, no console. Print the vouchers under
**Guests › Vouchers**.

The portal's page is on HTTPS. A phone opens it by itself after joining;
it warns about the certificate until it trusts the local authority, or
until the portal has a certificate of its own
([Guest access](guest-access.md)).

When a card sends a second network, every network gets an address of its
own, derived from the card's. Devices on your first network join again
once, by themselves.

## Change or remove a network

- **Passphrase**: open the network's credential under **System ›
  Certificates & credentials** and set a new value. hostapd restarts with
  it; every device must join again with the new passphrase.
- **Name, security, hidden, apart**: open the network on **Wi-Fi
  networks** and save. Changing the name ends every connection.
- **Off**: switch the network or its radio off. Removing the radio stops
  hostapd on the card.

A change over Wi-Fi drops your own connection: make it from the LAN, or
confirm it within a minute from the LAN, or it rolls back.

## See how Wi-Fi is doing

- **Network › Interfaces › Wireless** shows each radio that sends as an
  **Access point**: the network, the channel, how busy the channel is,
  a grade out of 100, and the connected clients by MAC address with
  their signal, bitrate, retries and traffic. Who a client is (device,
  user) is on the devices and users pages, for whoever may see them.
- **Open the access point** leads to the node's radio on the access-point
  pages, under the controller **This node**, with its clients over the
  day.
- **Health** has an entry **wifi** while the node has a radio. It is
  degraded when hostapd on a radio does not run, or runs but the radio
  does not send. The reason is in the entry. Testudo starts a stopped
  hostapd again by itself (it checks every 30 seconds), so a short
  degraded spell that clears is a radio that came back.
- **Alerts**: a radio that stops sending (WARN), a channel busy 70 % or
  more of the time (WARN), and a client whose signal falls below the
  Wi-Fi signal threshold (INFO, WARN 15 dB below it). Each is reported
  when it starts, not every few seconds.
- The **Network Quality grade** counts a sending radio by how busy its
  channel is and how well its clients hear it.

A busy channel means other networks or interference share it: pick
another of 1, 6 or 11 on the radio.

## When a device cannot join

| What you see | What to do |
| --- | --- |
| The network is not listed | Is the radio on? A change whose hostapd does not stay up rolls back by itself, with the reason under **System › Changes**. On the box: `systemctl status testudo-hostapd@wifi0`. A 5 GHz channel the card may not use stops hostapd: use 2.4 GHz. |
| The phone says the password is wrong, but it is right | The phone remembers an earlier network of the same name with another passphrase. Forget the network on the phone and join again. |
| Joined, but no address | DHCP for the zone wifi: **Network › DHCP** must have a scope on the Wi-Fi interface. |
| Joined, internet works, the printer does not | Expected: Wi-Fi does not reach the LAN. Add a rule from wifi to the printer only. |
| **Health** says wifi is degraded | Read the reason. "does not send": the card stopped; Testudo starts hostapd again by itself within half a minute; if it stays degraded, read hostapd's log on the box, `/var/lib/testudo/wifi/wifi0.log`. |
| The console does not open from Wi-Fi | Expected: the console answers from the management zones. Use the LAN or the Remote access VPN. |

More: [the hostapd technology page](../technologies/daemons/hostapd.md)
and [Troubleshooting](troubleshooting.md).

# Citations

- `adr`: [ADR: Wi-Fi access point on the appliance](https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md)
- `factory`: [The factory network](https://github.com/dateo/testudo/blob/main/internal/engine/factorynet.go)
- `wizards`: [First setup and the Wi-Fi network wizard](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `stage`: [The Wi-Fi stage](https://github.com/dateo/testudo/blob/main/internal/wifistage/)

[^adr]: ADR: Wi-Fi access point on the appliance
[^factory]: The factory network
[^wizards]: First setup and the Wi-Fi network wizard
