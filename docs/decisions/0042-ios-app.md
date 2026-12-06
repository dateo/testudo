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
   records the user, a name, the public half of the device key, the last
   time it was seen and whether it is revoked.
   - Pairing works like the wall display's. The console shows a QR code
     with the server's address, a one-time code and the fingerprint of the
     node's CA. The app pins that CA and trusts no other.
   - The device key is made in the Secure Enclave and never leaves it.
   - Revoking the device ends its sessions, its VPN peer and its pushes.
3. **Short-lived tokens, renewed by the device key.** After sign-in (OIDC
   with PKCE in the system browser, or a local password with TOTP), the
   device gets a short-lived token. To renew it, the device signs a
   challenge with its key. A copied token is worth minutes, not a phone.
   The token carries the user's permissions, never more.
4. **Privileged access moves into `/api/v1`.** Requests, grants
   (including *waiting*), approve, deny, revoke and break-glass get
   versioned endpoints described in the OpenAPI schema, plus
   `GET /api/v1/me` (who I am, my permissions, my grants). The app's client
   is generated from that schema (`swift-openapi-generator`). The
   `/api/pam/*` routes stay for the console until it moves over.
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
8. **Need-to-know on the phone.** The app shows only what the token's
   permissions allow. A push for an alert goes only to users who may see
   the alert's area. Nothing sensitive is cached outside the Keychain and
   the app's protected storage.

## Milestones

1. **Foundation:** `mobile_device`, pairing, device tokens, `/api/v1/me`
   and privileged access in v1 on the server; the app signs in, locks with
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
