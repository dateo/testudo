---
type: How-to
title: "Release the iOS app to TestFlight"
description: "Put a build of the Testudo iOS app with its VPN tunnel on TestFlight from a Mac: the one-time setup in App Store Connect, scripts/testflight.sh for each release, installing and pairing the TestFlight build, and what to do when signing or processing fails."
status: draft
tags: [ios, mobile, release, testflight]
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
timestamp: "2026-12-07T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-07T12:00:00Z }
---

# Release the iOS app to TestFlight

TestFlight builds come from Xcode, not from xtool. Only the Xcode project
has the packet tunnel extension and the Network Extension entitlement, so
only an Xcode build can run the VPN. The script
`scripts/testflight.sh` in the
[testudo-ios](https://github.com/dateo/testudo-ios) repository archives
the `Testudo` scheme and uploads it.[^script] It signs automatically with an
App Store Connect API key, so no Apple ID has to be signed in to Xcode.
ADR 0042 plans releases from CI later; this page is the manual way.[^adr]

## Before

- A Mac with Xcode 16 or later, and Go for WireGuardKit (`brew install go`).
- A paid Apple Developer Program membership. A personal (free) team
  cannot sign push or the Network Extension.
- `Config/Local.xcconfig` in the testudo-ios checkout with your team and
  bundle ID:[^config]

      DEVELOPMENT_TEAM = ABCDE12345
      TESTUDO_BUNDLE_ID = com.dateo.testudo

  `TESTUDO_BUNDLE_ID` defaults to `com.dateo.testudo`. The script ignores
  a `TESTUDO_ENTITLEMENTS` line there and always signs with
  `Config/Testudo.entitlements`.

## One-time setup

1. **Register the bundle IDs** in the developer portal
   (*Certificates, Identifiers & Profiles › Identifiers*), with these
   capabilities:[^config]

   | Bundle ID | Target | Capabilities |
   | --- | --- | --- |
   | `<id>` | Testudo | Push Notifications, Network Extensions |
   | `<id>.PacketTunnel` | PacketTunnel | Network Extensions |
   | `<id>.NotificationService` | NotificationService | none |
   | `<id>.TestudoWidget` | TestudoWidget | none |

   `<id>` is your `TESTUDO_BUNDLE_ID`. All four share the Keychain group
   `<team ID>.<id>.shared`; a Keychain group of your own team needs no
   capability on the App ID. The app uses no App Groups. Automatic signing
   registers missing IDs and capabilities on the first archive, but the app
   record in step 3 needs the app's ID to exist first.
2. **Check the Network Extension.** The app and the tunnel extension use
   `packet-tunnel-provider`. If the portal does not offer *Network
   Extensions* for the App ID, the account cannot sign the tunnel: ask
   the Account Holder to check the membership before you go on.
3. **Create the app record** in App Store Connect: *Apps › + › New App*,
   platform iOS, a name, a language, the bundle ID `<id>` and a SKU of
   your choice.
4. **Create an API key**: *Users and Access › Integrations › App Store
   Connect API › Team Keys › +*, access **Admin**. Automatic signing with a
   key creates the distribution certificate and the profiles, and that
   needs the Admin role. Download the `.p8` file; Apple offers it only
   once. Keep it outside the repository:

       mkdir -p ~/.appstoreconnect && mv ~/Downloads/AuthKey_*.p8 ~/.appstoreconnect/
       chmod 600 ~/.appstoreconnect/AuthKey_*.p8

   Note the key ID and the issuer ID shown above the list of keys.
5. **Decide the export compliance answer.** `Config/Info.plist` does not
   set `ITSAppUsesNonExemptEncryption`, so App Store Connect asks about
   encryption for every build and holds it as *Missing Compliance* until
   someone answers. The app uses TLS to the console and WireGuard
   (ChaCha20-Poly1305, Curve25519) for the VPN. Whether that is exempt,
   and whether a self-classification report or another filing is due, is
   a decision for the publisher, not for this guide. Once decided, set
   `INFOPLIST_KEY_ITSAppUsesNonExemptEncryption` on the app target, and
   App Store Connect stops asking.
6. **Create the internal testers group**: in the app's *TestFlight* tab,
   *Internal Testing › +*. Add the testers; each must be a user of your
   App Store Connect team. Turn on *automatic distribution* if every new
   build should go to the group without step 3 below.
7. **Push for the TestFlight build.** A TestFlight build registers for
   production push. If `<id>` is not `com.dateo.testudo`, dateo's push
   relay cannot reach it: run your own with your team's APNs key and
   `--topic <id>`, and set **Push relay** in the node settings to it
   ([Running a push relay](../user/users-groups-and-roles.md#running-a-push-relay)).

## Each release

1. **Run the script** from the testudo-ios checkout. Export the key first,
   then check with a dry run, which prints the commands without the key's
   values:

       export ASC_KEY_ID=ABC123DEFG
       export ASC_ISSUER_ID=00000000-0000-0000-0000-000000000000
       export ASC_KEY_PATH=~/.appstoreconnect/AuthKey_ABC123DEFG.p8
       scripts/testflight.sh --dry-run
       scripts/testflight.sh

   The script checks macOS, Xcode, Go, the team and the key, then archives
   (Release, `generic/platform=iOS`) and uploads.[^script] The build number
   is the UTC date and time, for example `202612071530`, set for this
   build only: no file changes. The archive and the logs are in
   `build/testflight/<build number>/`. With `--no-upload` the script only
   writes a signed `.ipa` there; `--build-number N` sets the number.
2. **Wait for processing.** The build appears in the app's *TestFlight*
   tab as *Processing*, usually within 5 to 30 minutes, and Apple sends
   an email when it is done. If it shows *Missing Compliance*, open the
   build and answer the encryption question (setup step 5).
3. **Add the build to the internal group**: open the group, *Builds › +*,
   choose the build. Skip this if the group has automatic distribution.
4. **Install on the phone.** Install the *TestFlight* app from the App
   Store and sign in with the Apple ID of the tester. Accept the
   invitation from the email, or open TestFlight, where the build shows
   up, and tap *Install*.
5. **Pair the phone again.** The TestFlight build has the bundle ID `<id>`.
   An xtool build has `XTL-<team>.com.dateo.testudo`, so both apps can be
   installed side by side, and each keeps its own pairing in its own
   Keychain group. Pair the TestFlight build as a new phone: in the
   console, **Settings › My account › Pair a phone**, then scan the QR code
   in the app ([pair a phone](../user/users-groups-and-roles.md#pair-a-phone-with-the-testudo-app)).
   Unpair the xtool build under **My phones** when you no longer use it.
6. **Check the VPN.** Open the VPN tab and connect. iOS asks once to add a
   VPN configuration. The tunnel only runs on the device.

## Troubleshooting

- **"Provisioning profile … doesn't include the Network Extensions
  capability" or "No profiles for '<id>.PacketTunnel' were found".** The
  tunnel extension's App ID lacks the capability, or the key cannot
  create profiles. Check setup steps 1 and 2 and that the key has the
  Admin role, then run the script again.
- **"… is not entitled to …networkextension" or the entitlement is
  missing from the profile.** The account cannot sign Network
  Extensions; see setup step 2. A local edit for a personal team that
  removed `PacketTunnel` from the app target makes the script stop with
  "the archive has no PacketTunnel.appex": undo it with
  `git checkout Testudo.xcodeproj`.
- **The app says "This build of Testudo has no VPN tunnel", or iOS
  answered "permission denied".** The build has no packet tunnel
  extension: an xtool build, or an Xcode build without the extension. Use
  the TestFlight build; the script refuses to upload an archive without
  the extension.[^script]
- **"The bundle version must be higher than the previously uploaded
  version" or "Redundant Binary Upload".** That build number is already
  used for this version. Run the script again, a minute later, or pass a
  higher `--build-number`. After a version has been approved for the App
  Store, raise `MARKETING_VERSION` in the project before the next upload.
- **"error: … exists already".** A build with that number was archived
  in this minute already. Wait a minute or pass `--build-number`.
- **No push in the TestFlight build.** The relay sends to the topic it
  was started with (`--topic`, default `com.dateo.testudo`); a build with
  another bundle ID needs its own relay, see setup step 7.
- **The first archive fails on the OpenAPIGenerator plugin.** The script
  passes `-skipPackagePluginValidation`; if Xcode still asks, open the
  project once in Xcode and trust the plugin.

# Citations

- `script`: [scripts/testflight.sh](https://github.com/dateo/testudo-ios/blob/main/scripts/testflight.sh)
- `config`: [The app's xcconfigs and entitlements](https://github.com/dateo/testudo-ios/tree/main/Config)
- `adr`: [ADR 0042: the iOS app](https://github.com/dateo/testudo/blob/main/docs/decisions/0042-ios-app.md)

[^script]: [scripts/testflight.sh](https://github.com/dateo/testudo-ios/blob/main/scripts/testflight.sh)
[^config]: [The app's xcconfigs and entitlements](https://github.com/dateo/testudo-ios/tree/main/Config)
[^adr]: [ADR 0042: the iOS app](https://github.com/dateo/testudo/blob/main/docs/decisions/0042-ios-app.md)
