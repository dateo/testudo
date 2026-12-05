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
  - id: roaming
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0039-wifi-roaming.md"
    title: "ADR: Wi-Fi roaming and HA across two appliances"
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

A card sends up to eight networks: add guest Wi-Fi or enterprise Wi-Fi
next to it with their own wizards.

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

## Enterprise Wi-Fi

The **Enterprise Wi-Fi** wizard (on the Wi-Fi pages, under Network
access, or Ctrl K) sends a network where each person signs in with their
own account or certificate (WPA2/WPA3-Enterprise, 802.1X). Set up network
access first, with a server certificate.

- **Radio**: the node and the card.
- **Network**: the name and WPA2/WPA3-Enterprise or WPA3 only.
- **Sign-in**: account sign-in (EAP-TTLS) uses the same accounts as the
  console and the VPN. An account with a second factor can't type its code
  here: give that person a certificate (EAP-TLS) instead. **Monitor** lets
  everyone who signs in on with the default role and records what
  **Enforce** would do; **Enforce** follows your network access policies.
- **VLANs**: for each role, the bridge its devices land on: one of the
  node's bridges in the role's zone, or a new one with an address and DHCP.

![The Enterprise Wi-Fi wizard, step VLANs: the role staff (zone lan) on a new bridge with VLAN 20 and the firewall's address 10.20.0.1/24, the other roles not on this network](images/wifi-enterprise-wizard.png)

**Phones and laptops.** Android: EAP method TTLS, phase 2 PAP, your user
name and password, CA certificate "Trust on first use" (or the local
authority's certificate) and the domain of network access's server
certificate. iPhones, iPads and Macs need a profile: open the network
under **Interfaces › Wi-Fi networks** and use **Download the profile**
under *Apple devices*, then send it to the device (mail, AirDrop or your
device management). It holds no password; the device asks for it when
the profile is installed.

**Set devices up at the guest portal.** People can also set their own
devices up, without the console: they join the guest network, sign in on
its portal with their account (password with second factor, or single
sign-on) and get a certificate for that device. To offer it:

1. Under **Network access › Settings**, click **Edit settings**, turn
   **EAP-TLS** on and pick a certificate authority of Testudo (source
   *testudo*) under **Trusted for client certificates**.
2. On the guest network's captive portal, include *directory* or *sso*
   in **Sign-in** and choose the Enterprise network in **Set up devices for** (group *Onboarding*).
3. Optional: on the Enterprise network, **Device certificates last**
   (90 days by default, 24 hours to 825 days).

On the portal the person taps **iPhone, iPad or Mac** or **Android**.
Apple devices get a profile to install; Android gets a certificate file
once, with its password on the page, and the settings to enter. A phone's
sign-in window can't install either: the page says to open the portal in
the browser (Safari or Chrome). A person can set up ten devices per
network.

![The portal on a phone after signing in as alice.berg: Set up Brightwater on this device, with the buttons iPhone, iPad or Mac and Android](images/portal-set-up.png)

![The Android set-up: download the certificate once, install it as a Wi-Fi certificate with the password shown, then join with EAP method TLS, the domain radius.corp.example and the identity alice.berg](images/portal-android.png)

Each certificate is listed under **Network access › Device
certificates**. Delete one to revoke it: the device can't join any more.
Disabling or deleting a user revokes all their devices' certificates.

The firewall then knows who is behind each address within a minute, so
rules for users and groups apply on Wi-Fi as on the VPN. When you change
someone's role or quarantine a device, the access point drops it and it
joins again with its new role.

## One network across two boxes (roaming)

With two appliances in one site, clients can move between the two radios
and keep their address, their calls and, on Enterprise, their sign-in.[^roaming]

1. Make the same network on each node: the same name, security and
   passphrase credential (or the same Enterprise settings), and client
   isolation the same. Each node's network uses its own radio.
2. Bridge both into one segment: the networks' bridges carry the same
   VLAN over a wired link between the nodes. In an HA pair, the pair keeps
   a virtual address on that bridge, which is the clients' gateway, and
   the DHCP scope runs on both.
3. Under **Network › Interfaces › Wi-Fi roaming**, make a roaming group in
   the site and add the networks, one per node.

The group refuses networks that differ, two networks of one node, nodes
of another site, networks in different zones, and in an HA pair a segment
without a virtual address.

What the group turns on:

- **Fast roaming** (802.11r): a move takes milliseconds. Personal networks
  derive the keys on each box from the passphrase; Enterprise networks
  share a key of the group that lives in the secret store. Some old
  devices cannot join a network that offers it: switch **Fast roaming
  off** for them.
- **Neighbor reports** (802.11k/v): devices learn about the other box's
  radio. **Neighbor reports off** turns them off.

Give the radios channels that do not overlap (1, 6 and 11 on 2.4 GHz);
Health says so on the Wi-Fi entry when they do. Revoking a device's
certificate disconnects it on every box of the group, including the one
it roamed to.

The boxes tell each other every few seconds what their access points do.
The group's sheet shows it under **Now**, on a box of the group: each
member's address, channel, whether it sends and its clients, and the
clients that moved from one box to the other in the last hour. Health
warns on the Wi-Fi entry when another box's radio stops sending or the
box stops answering, while this box's radio sends: its clients are
coming over.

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
| An iPhone does not join an Enterprise network by hand: the sign-in fails at once | iPhones joined by hand refuse EAP-TTLS with PAP inside. Install the network's profile (**Download the profile**), or set the device up at the guest portal. |
| The portal offers no set-up after signing in | The set-up is offered only after a sign-in with an account (not a voucher or the terms), when the portal names a network under **Set up devices for**, EAP-TLS is on and a Testudo authority is trusted. A device already signed in another way: sign out and sign in again with the account. |
| The profile does not install from the phone's sign-in window | Expected: that window installs nothing. Open the address the page shows in Safari or Chrome and set the device up there. |
| A device set up at the portal stopped joining | Its certificate was revoked (its device certificate was deleted, or its user disabled or deleted) or has expired: **Network access › Device certificates**. Set the device up again at the portal. |

More: [the hostapd technology page](../technologies/daemons/hostapd.md)
and [Troubleshooting](troubleshooting.md).

# Citations

- `adr`: [ADR: Wi-Fi access point on the appliance](https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md)
- `factory`: [The factory network](https://github.com/dateo/testudo/blob/main/internal/engine/factorynet.go)
- `wizards`: [First setup and the Wi-Fi network wizard](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `stage`: [The Wi-Fi stage](https://github.com/dateo/testudo/blob/main/internal/wifistage/)
- `roaming`: [ADR: Wi-Fi roaming and HA across two appliances](https://github.com/dateo/testudo/blob/main/docs/decisions/0039-wifi-roaming.md)

[^adr]: ADR: Wi-Fi access point on the appliance
[^factory]: The factory network
[^wizards]: First setup and the Wi-Fi network wizard
[^roaming]: ADR: Wi-Fi roaming and HA across two appliances
