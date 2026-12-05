---
type: How-to
title: "Guest access: captive portals and vouchers"
description: "Policy › Guest access in the console: the overview, captive portals with their sign-in methods and zones, and voucher batches with their codes and durations."
status: draft
tags: [user-guide, guest-access, captive-portal, vouchers]
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The captive portal and voucher batch kinds"
  - id: portal
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/portal.go"
    title: "The portal page and its sign-ins"
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "What the firewall does for a portal"
  - id: engine
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/portal.go"
    title: "Vouchers and portal sessions"
  - id: overview
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/guest.json"
    title: "The Guest access overview"
timestamp: "2026-12-05T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T18:00:00Z }
---

# Guest access: captive portals and vouchers

Guest access lets visitors onto a guest network without letting them
into yours. A **captive portal** holds every device on the guest zone
until its user signs in on a web page: with a voucher code, with an
account, by accepting the terms of use, or by registering an email
address.[^model] At Brightwater the reception hands visitors a voucher
from a printed batch; the code is good for a working day.

In the console it is **Policy › Guest access**.

## The page

Guest access has three tabs: **Overview**, **Captive portals** and
**Vouchers**.

![Guest access overview: the banner "The guest network is in use as usual", the cards Guests online, Voucher batches (1), Bandwidth and Blocked categories, the portal visitors and an empty Top blocked chart](images/guest-access.png)

The overview answers "how is the guest network used?".[^overview] It
shows:

- **Voucher batches**: how many batches exist.
- **Portals**: each portal with its state and description.
- **Top blocked**: the destinations of dropped connections, from the
  logs, when rules log what they match.
- **Guests online**, **Bandwidth** and **Blocked categories**: not
  counted yet in this version; the cards say so.

To see which guests are online now, open **System › Users &
authentication › Signed-in addresses**: a device signed in at a portal
shows there with *Captive portal* under **Known from**, and when its
session ends.

## What a guest goes through

Until a device signs in, it reaches only DHCP, DNS, the portal page and
the destinations of the portal's **walled garden**. Everything else
it sends through the firewall is rejected, and its plain web requests
(port 80) are sent to the portal page.[^fwrender] The page offers the
sign-in methods the portal allows:

- **Voucher**: the guest types the code and clicks **Go online**.
- **Account**: user name and password, then **Sign in**. It is the same
  sign-in as the console's and the VPN's: local users, directories and
  host accounts. When the account needs a second factor, the next step
  asks for the code from the authenticator app.
- **Single sign-on**: **Continue with** the console's identity provider
  (OIDC or SAML), which sends the guest back to the portal.
- **Register**: an email address, **Send me a code**, then the code from
  the mail.
- **Terms only**: tick *I accept the terms of use* and **Go online**.

![The portal page on a phone: Brightwater guest Wi-Fi with the terms of use, Continue with Brightwater ID, an account sign-in and a voucher](images/portal-sign-in.png)

The page is always on HTTPS: a device's plain web request goes to the
portal's **Port** (8008), which sends it on to the **HTTPS port** (8009)
at the firewall's address in the guest zone. Without a certificate of
its own the portal uses one from the cluster's local authority, so
phones show a certificate warning until they trust it.[^portal]

A guest network may be open, with no passphrase: the portal is then the
only door. A phone notices the portal by itself after joining and opens
the sign-in page. Give the portal a host name and a certificate of its
own (such as one from ACME): devices then trust the page without a
warning, and DHCP also tells them where to sign in (RFC 8910).[^portal]

When terms of use are set, every method asks the guest to accept them.
After signing in the page says until when the device is online and offers
**Sign out**.[^portal] When the portal sets devices up for an Enterprise
Wi-Fi network (**Set up devices for**) and the guest signed in with an account,
the page also offers a certificate for this device
([Wi-Fi: set devices up at the guest portal](wifi.md#enterprise-wi-fi)).
A signed-in device is a user on the network for
its session; from then on the filter rules of its zone decide what it may
reach. Give the guest zone a rule to the internet, or guests sign in and
still reach nothing.

## Create a captive portal

![Captive portals tab: the portal visitors, enabled, zone guest, sign-in by vouchers and terms, used by one object](images/captive-portals.png)

1. Open **Captive portals** and click **Create captive portal**.
2. Give it a **Name** and tick **Enabled**.
3. **Zones**: the guest networks the portal holds. A zone of its own for
   guests keeps them apart from the office
   ([Firewall rules and NAT](firewall-rules-and-nat.md)).
4. **Sign-in**: one or more of
   - *vouchers*: codes staff hand out;
   - *directory*: accounts, signed in as on the console (local users,
     directories, host accounts, with their second factor);
   - *sso*: the console's OIDC or SAML identity provider;
   - *terms*: accepting the terms of use;
   - *register*: a code sent to an email address.
5. Optional:
   - **Port**: where plain web requests are caught and sent on to
     HTTPS; empty is 8008.
   - **HTTPS port**: where the page is served; empty is the port above
     plus one (8009).
   - **Host name**: the portal's name, such as `wifi.example.com`.
     Single sign-on needs it, and so does a certificate of its own. A DNS
     record must point it at the firewall's guest address.
   - **Certificate**: a certificate for the host name. Devices are then
     sent to the name. Empty: the local authority issues one for the
     firewall's addresses.
   - **Title**: the page heading; empty shows *Guest network*.
   - **Terms of use**: shown on the page and accepted by every guest.
     Sign-in by *terms* needs them.
   - **Session length**: how long a sign-in lasts; empty is 8 hours. A
     voucher has its own duration.
   - **Walled garden**: lists, hosts or host groups guests may reach
     before signing in, such as the hotel's booking site.
   - **What to do in quarantine**: the text a device in network access
     quarantine sees, with the reason; such a device cannot sign in here
     ([Network access control](network-access-control.md)).
6. For *directory* and *sso*: **Directory groups** limits sign-in to
   members of these groups; empty is every account. No console role is
   needed to go online.
   For *sso*, register `https://<host name>:<HTTPS port>/portal/sso/callback`
   (OIDC) or `https://<host name>:<HTTPS port>/auth/saml/acs` (SAML) at
   the identity provider, and put the provider's hosts into the
   **Walled garden**, so guests reach it before signing in.
7. **Set up devices for** (group *Onboarding*): an Enterprise Wi-Fi
   network. Someone who signs in with an account (*directory* or *sso*)
   can then set up the device for that network and gets a certificate
   for it ([Wi-Fi: set devices up at the guest portal](wifi.md#enterprise-wi-fi)).
   Vouchers, the terms and registration never get one.
8. For *register*: **Email domains** (empty is any), **Mail server**
   (`host:port`, STARTTLS when offered), **Mail user**, **Mail password**
   (a credential) and **Sender**. Registration needs at least the mail
   server and the sender.
9. Save. The change applies at once and must be confirmed within 60 s
   ([how a change is applied](getting-started.md#how-a-change-is-applied)).

## Make a batch of vouchers

![Vouchers tab: the batch reception-december for the portal visitors, 50 codes of 8 hours each](images/vouchers.png)

A voucher batch is a set of codes for one portal. The codes are made
from a key the cluster keeps, so every member accepts them.[^engine]

1. Open **Vouchers** and click **Create guest vouchers**.
2. Give the batch a **Name** (`reception-december`) and tick
   **Enabled**.
3. **Portal**: the captive portal the codes are for. The portal must
   allow sign-in by *vouchers*.
4. **Codes**: how many, up to 1000.
5. **Duration**: how long a code lasts from its first use, such as `8h`
   or `24h`.
6. **Devices per code**: how many devices may use one code at a time;
   empty is 1.
7. **Usable until**: the last day a code can be used for the first
   time, such as `2027-06-30`; empty is no end. A code already in use
   runs to the end of its duration.
8. Save and confirm.

A code is good for its duration from the moment a guest first uses it,
not from when the batch was made. To stop every code of a batch at once,
clear **Enabled**: a disabled batch lets nobody in.

**Printing the codes.** Open the batch and click **Show the codes**
under **Codes**: one card per code, with the batch's name and how long
it lasts; a used code says since when. **Print** prints the cards of the
unused codes, nothing else of the page. Reading the codes needs
`access:write`, because they let devices onto the network, and every
look is recorded in the audit log (`voucher_batch.codes`, with who and
the batch, never the codes). The **Export** button of the Vouchers tab
exports the table rows, not the codes; the API lists them at
`GET /api/v1/voucher-batches/<id>/codes`.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| The portal page does not appear | The guest opened an HTTPS page; only plain HTTP is sent to the portal | Ask the guest to open any `http://` address, or `https://<firewall address>:8009` (or the portal's **HTTPS port**). |
| The phone warns about the certificate | The page uses the local authority's certificate | Expected without a certificate of its own: give the portal a **Host name** and a **Certificate**, or have devices trust the local authority. |
| "Single sign-on is not available here" | No provider is enabled, or the provider cannot be reached before signing in | Enable the provider in the console, and add its hosts to the **Walled garden**. |
| "This account needs a second factor that is not set up yet" | The account's role or the sign-in settings need a second factor | Set it up in the console from another network, then sign in again. |
| Signed in, but no internet | No filter rule lets the guest zone out | Add a rule from the guest zone to the internet ([Firewall rules and NAT](firewall-rules-and-nat.md)). |
| "That code does not work: unknown voucher" | The code belongs to another portal, a disabled batch, or is mistyped | Check the batch's **Portal** and **Enabled**. |
| "That code does not work: this voucher has run out" | Its duration has passed since first use | Hand out a new code. |
| "this voucher can no longer be used" | The batch's **Usable until** day has passed and the code was never used | Make a new batch. |
| "That code is in use on N devices already" | **Devices per code** is reached | Sign one device out, or raise **Devices per code**. |
| "That email address cannot register here" | The domain is not in **Email domains** | Add the domain, or leave the list empty. |
| "That account cannot sign in here" | Wrong password, or not in **Directory groups** | Check the account and the groups. |
| "This device is in quarantine" | Network access put the device in quarantine | See [Network access control](network-access-control.md). |
| Applying fails with "captive portal …: sign-in by the terms needs the terms" or "… registration needs a mail server and a sender" | A method is chosen without what it needs | Fill in **Terms of use**, or **Mail server** and **Sender**. |

## Related

- [Guest access (feature)](../features/policy/guest-access.md)
- [Network access control](network-access-control.md): registration and
  quarantine through the portal.
- [Firewall rules and NAT](firewall-rules-and-nat.md): the guest zone and
  its way out.
- [Users, groups and roles](users-groups-and-roles.md): who may sign in
  with an account, and who may change access.

# Citations

- `model`: [The captive portal and voucher batch kinds](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `portal`: [The portal page and its sign-ins](https://github.com/dateo/testudo/blob/main/internal/web/portal.go)
- `fwrender`: [What the firewall does for a portal](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `engine`: [Vouchers and portal sessions](https://github.com/dateo/testudo/blob/main/internal/engine/portal.go)
- `overview`: [The Guest access overview](https://github.com/dateo/testudo/blob/main/internal/overview/defs/guest.json)

[^model]: The captive portal and voucher batch kinds
[^portal]: The portal page and its sign-ins
[^fwrender]: What the firewall does for a portal
[^engine]: Vouchers and portal sessions
[^overview]: The Guest access overview
