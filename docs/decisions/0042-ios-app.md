---
type: Architecture Decision
title: "ADR: the iOS app"
description: "A native iOS app, in its own repository, brings privileged access to the phone: paired devices with keys in the Secure Enclave, requests and signed approvals, a built-in WireGuard VPN whose private key never leaves the phone, and content-free push notifications through a relay run by dateo."
status: draft
tags: [ios, mobile, pam, wireguard, push, identity]
timestamp: "2026-12-06T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-06T00:00:00Z }
---

# ADR: the iOS app

Status: **proposed 2026-12-06**. It builds on
[privileged access](../user/privileged-access.md),
[ADR 0040](0040-pam-one-resource-at-a-time.md) (one resource at a time),
[ADR 0041](0041-access-from-zones-and-many-targets.md) (access from zones)
and the wall display's pairing
([ADR O6](0021-overview-dashboards.md)).

## Why

Privileged access is used where the console is not open:

- An approver is away from a desk when a request comes in.
- An engineer on call needs a resource now, from wherever they are.
- Alerts matter most when nobody is looking at the console.

A browser on the phone can do parts of this. It cannot hold a VPN tunnel,
receive a push, or keep a key in the Secure Enclave. A native app can.

## Decisions

1. **A native app, iOS first.** Swift and SwiftUI, iOS 17 or later, in its
   own repository, `dateo/testudo-ios`. It has four targets:
   - the app;
   - a packet tunnel extension (`NEPacketTunnelProvider`, WireGuardKit);
   - a notification service extension;
   - a widget.

   Android follows later, with the same server side.
2. **A paired device is a model object.** A new kind, `mobile_device`,
   records the user, a name, the platform, the public half of the device
   key and whether it is disabled.
   - Pairing starts in the console, signed in: *Settings → My account →
     Pair a phone* shows a QR code with the server's address, a one-time
     code (five minutes, good once, on every member) and the SHA-256 pins
     of the console's certificate chain. The app trusts a chain with one
     of those pins and no other. Without HTTPS there is no code.
   - The app claims the code with the public half of its key
     (`POST /api/v1/mobile/pair`). The phone is paired for the person who
     made the code, and acts as them.
   - The device key is made in the Secure Enclave and never leaves it.
   - Nobody creates or edits a phone by hand: its user, key and platform
     stay as paired. An administrator may disable or delete one; the user
     unpairs their own.
   - Disabling or deleting a phone ends its tokens at once (later: its VPN
     peer and its pushes too).
3. **Short-lived tokens, renewed by the device key.** The person proved
   who they are at the console's sign-in, with its second factor; the
   phone proves it is the paired phone with its key from then on.
   - The app signs `testudo-mobile-token\n<device id>\n<unix time>`
     (ECDSA P-256, SHA-256) and gets a device token for fifteen minutes
     (`POST /api/v1/mobile/token`). The time must be within two minutes;
     each signature is taken once.
   - The token is `Authorization: Bearer tmd_…`. It reaches the app's
     routes only (`/api/v1/me…`), never the
     configuration API or the console, and never as a cookie.
   - It carries the user's permissions, never more, worked out again when
     the model changes; a disabled user's phone gets no token.
   - A copied token is worth minutes, not a phone.
   - Signing in to the app itself, without a QR code: the app opens
     `GET /api/v1/mobile/signin` in an ephemeral browser session with a
     PKCE challenge (S256) and the redirect `testudo://signin`. The
     console's own sign-in page asks (a password with TOTP, OIDC, a
     directory), then the node makes a pairing code bound to the
     challenge, ends the browser's console session and redirects to the
     app. The app claims the code with its device key and the verifier.
     The browser must trust the console's certificate: on a managed phone
     the MDM installs the CA.
4. **Privileged access moves into `/api/v1`.** The resources the caller
   may request, their grants (including *waiting*), requesting and
   revoking come first (`/api/v1/me/access/requestable`, `…/grants`,
   `…/requests`, `…/grants/{id}/revoke`), plus `GET /api/v1/me` (who I am,
   my permissions, my phones, my grants). Approve, deny and break-glass
   follow with signed approvals (milestone 2).
   - They are described in the OpenAPI schema, tagged `mobile` and marked
     `x-served-by: console`; a test holds the two against each other.
   - The app's client is generated from that schema
     (`swift-openapi-generator`).
   - The `/api/pam/*` routes stay for the console until it moves over.
5. **Signed approvals.** An approval from the app is confirmed with Face
   ID and signed by the device key over the request's ID and the decision.
   The access log records both the approver and the device. The existing
   rules stay: nobody approves their own request, and break-glass is
   admin-only.
6. **The VPN is built in.** The app makes the WireGuard key pair on the
   phone and keeps the private key in the Keychain
   (`WhenUnlockedThisDeviceOnly`). It registers only the public key, as a
   `wg_peer` of the user, tied to the `mobile_device`. Private keys never
   reach the server, the logs or SQLite. Connecting on demand is an
   option.
7. **Pushes carry no content.** Apple delivers pushes only for the
   holder of the app's signing key, so a relay run by dateo sends them.
   - A node gives the relay an opaque device handle and the words
     "something new", nothing else.
   - The notification service extension fetches the details from the
     node itself, with the device's token, and shows them.
   - Neither the relay nor Apple learns what happened, or for whom.
   - Push is opt-in per node. A node with push off still works: the app
     shows what is new when it opens.
   - How the relay keeps nothing (`testudo push-relay serve`,
     `internal/pushrelay`): a node registers with it and keeps its
     credential in the secret store. When a phone registers, the node
     trades the phone's APNs token for a handle: the token sealed with
     the relay's own key (AES-256-GCM). The node keeps only the handle,
     the relay keeps no tokens, only the nodes it knows by a hash of their
     secret. A Live Activity's push token is traded the same way; its
     pushes carry the grant's state and end time, never the resource.
     The relay limits new nodes per address, requests per node and
     pushes per phone, and logs no handles or tokens.
8. **Need-to-know on the phone.** The app shows only what the token's
   permissions allow. A push for an alert goes only to users who may see
   the alert's area. Nothing sensitive is cached outside the Keychain and
   the app's protected storage.

## Milestones

1. **Foundation:** `mobile_device`, pairing, device tokens, `/api/v1/me`
   and privileged access in v1 on the server; the app pairs, locks with
   Face ID, and requests, lists and revokes grants.
2. **Approvals and push:** the relay, the node's push sender
   (`internal/push`), the notification service extension, signed
   approvals, and notices for granted, denied, waiting and ending soon.
3. **VPN:** WireGuardKit in the packet tunnel extension, keys on the
   phone, registration of the peer, connecting on demand, the state of the
   tunnel and of the grant in force.
4. **Overview:** alerts, health, WireGuard peers and the overviews the
   user may see; the active grant's countdown on the lock screen (Live
   Activity) and in a widget.
5. **Release:** TestFlight from CI (fastlane on macOS runners), App Store
   review, and managed app configuration for devices under MDM (the
   server's address, required VPN on demand).

## Consequences

- dateo runs a small relay service with the app's APNs key. Its outage
  delays notices, but nothing else depends on it.
- The App Store review sees a VPN app. It needs an organisation's
  developer account and the Network Extension entitlement.
- The server gains a new kind, device tokens and a push sender. These
  are tested like the rest: model rules, API permission tests (every route
  in `routeNeeds`) and the access log.
- A lost phone is revoked like any other credential: from the console,
  or by the user's own sign-in elsewhere.

## Open

- Android: Kotlin native, or a shared core (Kotlin Multiplatform)?
- Whether an approval from the app may also count as the approver's
  second factor for MFA-gated resources.
