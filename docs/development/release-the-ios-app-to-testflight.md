---
type: How-to
title: "Release the iOS app to TestFlight"
description: "Set up an Apple Developer account for the Testudo iOS app with the VPN tunnel and put builds on TestFlight from a Mac: roles, bundle IDs and capabilities, the distribution certificate, the App Store Connect API key, the APNs key for the console, scripts/testflight.sh for each release, pairing the TestFlight build, and what to do when signing or processing fails."
status: draft
tags: [ios, mobile, release, testflight, signing, certificates]
sources:
  - id: script
    resource: "https://github.com/dateo/testudo-ios/blob/main/scripts/testflight.sh"
    title: "scripts/testflight.sh"
  - id: config
    resource: "https://github.com/dateo/testudo-ios/tree/main/Config"
    title: "The app's xcconfigs and entitlements"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0042-ios-app.md"
    title: "ADR 0042: the iOS app"
  - id: roles
    resource: "https://developer.apple.com/help/account/access/roles/"
    title: "Apple Developer Program roles"
  - id: csr
    resource: "https://developer.apple.com/help/account/create-certificates/create-a-certificate-signing-request/"
    title: "Create a certificate signing request"
  - id: ascapi
    resource: "https://developer.apple.com/help/app-store-connect/get-started/app-store-connect-api/"
    title: "App Store Connect API keys"
  - id: apnskey
    resource: "https://developer.apple.com/help/account/capabilities/communicate-with-apns-using-authentication-tokens"
    title: "Communicate with APNs using authentication tokens"
  - id: pki
    resource: "https://www.apple.com/certificateauthority/"
    title: "Apple PKI: root and WWDR intermediate certificates"
  - id: export
    resource: "https://developer.apple.com/documentation/security/complying-with-encryption-export-regulations"
    title: "Complying with encryption export regulations"
timestamp: "2026-12-07T14:30:00+01:00"
generated: { by: docs-agent/1, at: 2026-12-07T14:30:00+01:00 }
---

# Release the iOS app to TestFlight

TestFlight builds come from Xcode, not from xtool. Only the Xcode project
has the packet tunnel extension and the Network Extension entitlement, so
only an Xcode build can run the VPN. `scripts/testflight.sh` in
[testudo-ios](https://github.com/dateo/testudo-ios) archives the
`Testudo` scheme and uploads it.[^script] It signs automatically with an
App Store Connect API key, so no Apple ID has to be signed in to Xcode.
ADR 0042 plans releases from CI later; this page is the manual way.[^adr]

The page has three parts: the [one-time setup](#one-time-setup) in the
Apple accounts, the [Mac](#prepare-the-mac), and [each release](#each-release).
A [checklist](#checklist) at the end sums it up.

## What you need

| Item | Where | Who creates it | Used by |
| --- | --- | --- | --- |
| Paid Apple Developer Program membership | [developer.apple.com/account](https://developer.apple.com/account) | Account Holder | everything below |
| Team ID | [Membership details](https://developer.apple.com/account) | — | `Config/Local.xcconfig`, the console's push settings |
| 4 bundle IDs with capabilities | [Identifiers](https://developer.apple.com/account/resources/identifiers/list) | Admin | signing |
| Apple Distribution certificate | [Certificates](https://developer.apple.com/account/resources/certificates/list) | Xcode (automatic) or an Admin | signing |
| App Store provisioning profiles | [Profiles](https://developer.apple.com/account/resources/profiles/list) | Xcode (automatic) | signing |
| App Store Connect API key (`.p8`) | [Users and Access › Integrations](https://appstoreconnect.apple.com/access/integrations/api) | Account Holder or Admin | the script |
| APNs key (`.p8`, a different key) | [Keys](https://developer.apple.com/account/resources/authkeys/list) | Account Holder or Admin | the console, for push |
| App record | [App Store Connect › Apps](https://appstoreconnect.apple.com/apps) | Admin or App Manager | uploads, TestFlight |
| Internal testers | [Users and Access](https://appstoreconnect.apple.com/access/users) and the app's TestFlight tab | Admin or App Manager | installing |

The two `.p8` files are different keys with different purposes: the
**App Store Connect API key** lets the script sign and upload; the
**APNs key** lets the console send push notices. Keep both out of every
repository.

## Roles and permissions

Apple's roles decide who can do which step.[^roles]

- **Account Holder**: accepts the program agreements, and is the only
  role that can accept new ones. When App Store Connect shows a banner
  about an agreement, nothing uploads until the Account Holder accepts it.
- **Admin**: creates bundle IDs, certificates, keys and app records. Give
  the person who does the one-time setup this role.
- **App Manager**: manages apps, builds and TestFlight, but cannot create
  team API keys or APNs keys.
- **Developer**: can run the script with a key someone else made, but
  cannot do the setup.

Testers in the internal group must be users of the App Store Connect
team, with any role. Invite them under
[Users and Access](https://appstoreconnect.apple.com/access/users).

**The API key's own role.** The script lets Xcode create the
distribution certificate and the profiles through the key
(`-allowProvisioningUpdates`). Give the key the **Admin** role. With a
lower role, Xcode cannot create a cloud-managed distribution certificate
and the archive fails with "No signing certificate". Apple's public pages
do not spell out the minimum role for this, so Admin is the safe choice.

## One-time setup

Do these steps once per team and bundle ID, signed in as Account Holder or
Admin. `<id>` stands for your bundle ID, `com.dateo.testudo` by default.

### 1. Note the team ID

Open [developer.apple.com/account](https://developer.apple.com/account),
*Membership details*. The **Team ID** has ten characters, for example
`ABCDE12345`. It goes into `Config/Local.xcconfig`
([Prepare the Mac](#prepare-the-mac)) and into the console's push settings
(step 6).

### 2. Register the bundle IDs and their capabilities

Open [Identifiers](https://developer.apple.com/account/resources/identifiers/list),
**+**, *App IDs*, *App*, and register each ID as *Explicit*:[^config]

| Bundle ID | Target | Capabilities to tick |
| --- | --- | --- |
| `<id>` | Testudo (the app) | Push Notifications, Network Extensions |
| `<id>.PacketTunnel` | the WireGuard tunnel | Network Extensions |
| `<id>.NotificationService` | the push notice extension | none |
| `<id>.TestudoWidget` | the widget | none |

All four share the Keychain group `<team ID>.<id>.shared`. A Keychain group
of your own team needs no capability on the App ID, and the app uses no
App Groups.

Automatic signing registers missing IDs on the first archive, but the app
record (step 7) needs `<id>` to exist first. Registering all four by hand
also shows any capability problem before the first build.

**Network Extensions.** The app and the tunnel use
`packet-tunnel-provider`. If *Network Extensions* is missing from the
capability list, or cannot be ticked, the membership cannot sign the
tunnel. Some capabilities need Apple to assign them to the account first
("managed capabilities").[^roles] Ask the Account Holder to check
*Capability Requests* in the account before you go on.

### 3. The distribution certificate

TestFlight builds are signed with an **Apple Distribution** certificate.
Choose one way:

- **Automatic (recommended).** Do nothing now. On the first run, Xcode
  creates a cloud-managed Apple Distribution certificate through the API
  key (step 5). It shows up under
  [Certificates](https://developer.apple.com/account/resources/certificates/list)
  as *Apple Distribution, Managed by Xcode*.
- **Manual.** When your policy wants the certificate on a known machine:
  1. On the Mac, open *Keychain Access › Certificate Assistant ›
     Request a Certificate From a Certificate Authority*. Enter your email
     and name, choose *Saved to disk*, and save the `.certSigningRequest`
     file.[^csr]
  2. In [Certificates](https://developer.apple.com/account/resources/certificates/list),
     **+**, choose **Apple Distribution**, and upload the request.
  3. Download the `.cer` file and double-click it. It lands in the
     *login* keychain with its private key.
  4. If Keychain Access marks it "not trusted", install the current
     **Apple Worldwide Developer Relations (WWDR)** intermediate
     certificate from [Apple PKI](https://www.apple.com/certificateauthority/).[^pki]

  Back up the certificate with its private key: in Keychain Access,
  select both, *Export*, as a password-protected `.p12`. Another Mac
  needs that file to sign.

A team can hold only a few distribution certificates. If Apple refuses a
new one, revoke one you no longer use.

### 4. Provisioning profiles

The script signs automatically, so Xcode creates and renews one
*App Store* profile per bundle ID itself. They show up under
[Profiles](https://developer.apple.com/account/resources/profiles/list)
named *iOS Team Store Provisioning Profile: …*. Do not create profiles by
hand for this script: automatic signing ignores them.

### 5. The App Store Connect API key (for the script)

1. Open [Users and Access › Integrations › App Store Connect API](https://appstoreconnect.apple.com/access/integrations/api).
   The first time, the Account Holder requests access there once.
2. Under *Team Keys*, **+**. Name it, for example `testudo-testflight`,
   and choose the access **Admin**.[^ascapi]
3. Download `AuthKey_<KEY ID>.p8`. Apple offers the file **once**.
4. Note the **Key ID** (in the list) and the **Issuer ID** (above the
   list).

Store the key outside every repository, readable only by you:

    mkdir -p ~/.appstoreconnect
    mv ~/Downloads/AuthKey_*.p8 ~/.appstoreconnect/
    chmod 600 ~/.appstoreconnect/AuthKey_*.p8

If the key leaks, revoke it on the same page and make a new one.

### 6. The APNs key (for the console's push notices)

The console sends push notices to the app directly, signed with an APNs
key.[^apnskey]

1. Open [Keys](https://developer.apple.com/account/resources/authkeys/list),
   **+**. Name it, tick **Apple Push Notification service (APNs)**, and
   configure it for the environment *Sandbox & Production*.
2. Download `AuthKey_<KEY ID>.p8`, once only, and note the **Key ID**.
3. In the console, store the file as a credential, then set the node
   settings ([node settings](../model/node_settings.md)):

   | Setting | Value |
   | --- | --- |
   | `apns_credential` | the credential with the `.p8` |
   | `apns_key_id` | the Key ID |
   | `apns_team_id` | the team ID from step 1 |
   | `apns_topic` | `<id>`; leave empty for `com.dateo.testudo` |

TestFlight builds register for **production** push, so the key has to
cover production.

### 7. Create the app record

In [App Store Connect › Apps](https://appstoreconnect.apple.com/apps),
**+**, *New App*: platform iOS, a name, a primary language, the bundle ID
`<id>` from the list, and a SKU of your choice, for example
`testudo-ios`. *User Access: Full Access* is fine.

### 8. Decide the export compliance answer

`Config/Info.plist` does not set `ITSAppUsesNonExemptEncryption`, so App
Store Connect asks about encryption for each build and holds it as
*Missing Compliance* until someone answers. The app uses TLS to the
console and WireGuard (ChaCha20-Poly1305, Curve25519) for the VPN.
Whether that is exempt, and whether a classification report is due, is
the publisher's decision; Apple's page explains the rules.[^export] Once
decided, set `INFOPLIST_KEY_ITSAppUsesNonExemptEncryption` on the app
target, and App Store Connect stops asking.

### 9. Create the internal testers group

In the app, tab *TestFlight*, *Internal Testing* **+**: name the group
and add testers (step 2 of [Roles and permissions](#roles-and-permissions)).
Turn on **automatic distribution** to send every new build to the group.

## Prepare the Mac

Once per Mac:

1. Install Xcode 16 or later from the App Store, open it once, and accept
   the licence. Install Go for WireGuardKit: `brew install go`.
2. Clone [testudo-ios](https://github.com/dateo/testudo-ios) and create
   `Config/Local.xcconfig` (git ignores it) with the team and the bundle
   ID:[^config]

       DEVELOPMENT_TEAM = ABCDE12345
       TESTUDO_BUNDLE_ID = com.dateo.testudo

   The script ignores a `TESTUDO_ENTITLEMENTS` line there and always signs
   with `Config/Testudo.entitlements`.
3. Put the API key's values into your shell profile, or export them
   before each run:

       export ASC_KEY_ID=ABC123DEFG
       export ASC_ISSUER_ID=00000000-0000-0000-0000-000000000000
       export ASC_KEY_PATH=~/.appstoreconnect/AuthKey_ABC123DEFG.p8

4. Check everything without building:

       scripts/testflight.sh --dry-run

   It checks macOS, Xcode, Go, the team and the key, and prints the
   commands it would run, without the key's values.

## Each release

1. **Run the script** from the testudo-ios checkout:

       scripts/testflight.sh

   It archives (Release, `generic/platform=iOS`), checks that the archive
   holds the tunnel, the widget and the notification extension, and
   uploads.[^script] The build number is the UTC date and time, for
   example `202612071530`, set for this build only: no file changes. The
   archive and the logs are in `build/testflight/<build number>/`.
   `--no-upload` only writes a signed `.ipa` there; `--build-number N`
   sets the number.
2. **Wait for processing.** The build appears in the app's *TestFlight*
   tab as *Processing*, usually within 5 to 30 minutes, and Apple sends
   an email when it is done. If it shows *Missing Compliance*, open it and
   answer the encryption question (setup step 8).
3. **Give it to the testers**: in the group, *Builds* **+**, choose the
   build. Skip this with automatic distribution.
4. **Install on the phone.** Install *TestFlight* from the App Store, sign
   in with the tester's Apple ID, accept the invitation, and tap
   *Install*.
5. **Pair the phone.** The TestFlight build has the bundle ID `<id>`; an
   xtool build has `XTL-<team>.com.dateo.testudo`. Both can be installed
   side by side, and each keeps its own pairing. Pair the TestFlight build
   as a new phone: in the console, **Settings › My account › Pair a
   phone**, then scan the QR code with the app
   ([pair a phone](../user/users-groups-and-roles.md#pair-a-phone-with-the-testudo-app)).
   Unpair the xtool build under **My phones** when you no longer use it.
6. **Check the VPN.** Open the VPN tab and tap *Set up VPN*. iOS asks once
   to add a VPN configuration; confirm with the passcode. The tunnel only
   runs on a real device.

## Checklist

One-time, in the Apple accounts:

- [ ] Team ID noted
- [ ] `<id>`, `<id>.PacketTunnel`, `<id>.NotificationService`,
      `<id>.TestudoWidget` registered; Push Notifications and Network
      Extensions ticked where the table says
- [ ] Distribution certificate: automatic, or a manual Apple Distribution
      certificate installed and backed up as `.p12`
- [ ] App Store Connect API key with Admin access, `.p8` stored with mode
      600, Key ID and Issuer ID noted
- [ ] APNs key made and set in the console's node settings
- [ ] App record for `<id>`
- [ ] Export compliance decided
- [ ] Internal testers group with its testers

Once per Mac: Xcode 16+, Go, `Config/Local.xcconfig`, the three `ASC_*`
variables, and a clean `--dry-run`.

Each release: run the script, wait for processing, give the build to the
group, install, pair, check the VPN.

## Troubleshooting

- **"No signing certificate 'iOS Distribution' found" or "No Account for
  Team".** The API key cannot create the certificate: give it the Admin
  role, or install a manual Apple Distribution certificate (setup step
  3), then run the script again.
- **"You have already reached the maximum allowed number of
  certificates".** Revoke an old Apple Distribution certificate under
  [Certificates](https://developer.apple.com/account/resources/certificates/list).
- **The certificate is "not trusted" in Keychain Access.** Install the
  current WWDR intermediate certificate from
  [Apple PKI](https://www.apple.com/certificateauthority/).[^pki]
- **"Provisioning profile … doesn't include the Network Extensions
  capability" or "No profiles for '<id>.PacketTunnel' were found".** The
  tunnel's App ID lacks the capability. Tick it (setup step 2) and run the
  script again; Xcode renews the profile.
- **"… is not entitled to …networkextension".** The membership cannot sign
  Network Extensions; see setup step 2. A local edit that removed
  `PacketTunnel` from the app target makes the script stop with "the
  archive has no PacketTunnel.appex": undo it with
  `git checkout Testudo.xcodeproj`.
- **The upload fails with an agreement error.** The Account Holder has to
  accept the newest agreement in App Store Connect (*Business*, or the
  banner on the home page).
- **The app says "This build of Testudo has no VPN tunnel", or iOS says
  "permission denied".** The build has no packet tunnel extension: an
  xtool build. Install the TestFlight build.
- **"The bundle version must be higher than the previously uploaded
  version" or "Redundant Binary Upload".** That build number is used.
  Run the script again a minute later, or pass a higher `--build-number`.
  After a version is approved for the App Store, raise `MARKETING_VERSION`
  before the next upload.
- **"error: … exists already".** A build with that number was archived in
  this minute. Wait a minute or pass `--build-number`.
- **No push notices in the TestFlight build.** Check setup step 6:
  `apns_topic` must be the bundle ID, and the APNs key must cover
  production.
- **The first archive fails on the OpenAPIGenerator plugin.** The script
  passes `-skipPackagePluginValidation`; if Xcode still asks, open the
  project once in Xcode and trust the plugin.

# Citations

- `script`: [scripts/testflight.sh](https://github.com/dateo/testudo-ios/blob/main/scripts/testflight.sh)
- `config`: [The app's xcconfigs and entitlements](https://github.com/dateo/testudo-ios/tree/main/Config)
- `adr`: [ADR 0042: the iOS app](https://github.com/dateo/testudo/blob/main/docs/decisions/0042-ios-app.md)
- `roles`: [Apple Developer Program roles](https://developer.apple.com/help/account/access/roles/)
- `csr`: [Create a certificate signing request](https://developer.apple.com/help/account/create-certificates/create-a-certificate-signing-request/)
- `ascapi`: [App Store Connect API keys](https://developer.apple.com/help/app-store-connect/get-started/app-store-connect-api/)
- `apnskey`: [Communicate with APNs using authentication tokens](https://developer.apple.com/help/account/capabilities/communicate-with-apns-using-authentication-tokens)
- `pki`: [Apple PKI: root and WWDR intermediate certificates](https://www.apple.com/certificateauthority/)
- `export`: [Complying with encryption export regulations](https://developer.apple.com/documentation/security/complying-with-encryption-export-regulations)

[^script]: [scripts/testflight.sh](https://github.com/dateo/testudo-ios/blob/main/scripts/testflight.sh)
[^config]: [The app's xcconfigs and entitlements](https://github.com/dateo/testudo-ios/tree/main/Config)
[^adr]: [ADR 0042: the iOS app](https://github.com/dateo/testudo/blob/main/docs/decisions/0042-ios-app.md)
[^roles]: [Apple Developer Program roles](https://developer.apple.com/help/account/access/roles/)
[^csr]: [Create a certificate signing request](https://developer.apple.com/help/account/create-certificates/create-a-certificate-signing-request/)
[^ascapi]: [App Store Connect API keys](https://developer.apple.com/help/app-store-connect/get-started/app-store-connect-api/)
[^apnskey]: [Communicate with APNs using authentication tokens](https://developer.apple.com/help/account/capabilities/communicate-with-apns-using-authentication-tokens)
[^pki]: [Apple PKI: root and WWDR intermediate certificates](https://www.apple.com/certificateauthority/)
[^export]: [Complying with encryption export regulations](https://developer.apple.com/documentation/security/complying-with-encryption-export-regulations)
