---
type: Architecture Decision
title: "ADR: device posture from an MDM (Intune, Jamf Pro)"
description: "A device step can take its posture from an MDM instead of the phone's own report: the MDM pushes the device's serial number to the Testudo app through managed app configuration, the app sends it signed with its posture report, and Testudo looks the device up in Intune or Jamf Pro and takes managed, encryption, OS version and compliance from there, but only when the MDM's record belongs to the same person."
status: draft
tags: [pam, access, ztna, posture, mdm, intune, jamf]
timestamp: "2026-12-07T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-07T00:00:00Z }
---

# ADR: device posture from an MDM (Intune, Jamf Pro)

Status: **accepted 2026-12-07** with the recommended answers to Q1–Q3. This decision follows
[ADR 0043](0043-access-workflows-and-device-posture.md), decision 2, which
deferred MDM as a posture source to a decision of its own. It also builds on
[ADR 0042](0042-ios-app.md) (the iOS app).

## Why

Today the phone reports its own state. The device key proves that a
report comes from the paired phone and was not replayed. It does not
prove that the report is true: a modified app or a jailbroken phone can
claim `managed = true`. ADR 0043 says this plainly. Companies that already
run an MDM want the MDM's view instead, because the MDM enrolled the
device and checks it against its own compliance policies.

## Decisions

1. **Match the device through managed app configuration.** The phone
   cannot read its own serial number, and the MDM does not know Testudo's
   device id. Both MDMs can push values to a managed app, with variables
   that they fill in for each device:
   - Intune: an app configuration policy with `{{serialnumber}}`;
   - Jamf Pro: App Config with `$SERIALNUMBER`.

   The administrator pushes the key `testudo.mdm_serial` with that
   variable. The app reads it from `com.apple.configuration.managed` and
   adds it to the posture report as a new signed line, `mdm_serial`, after
   `app_version`. The report signature stays as it is otherwise. An older
   app that sends no such line still works and reports without an MDM.

   Rejected options:
   - Matching by the person alone: a person with two phones would get the
     state of the wrong one.
   - Matching by Wi-Fi MAC address: iOS uses a private address for each
     network.
   - Matching by the 802.1X certificate: the VPN does not use it.

2. **The MDM record must belong to the same person.** The serial number
   comes through the app, so a modified app could send a colleague's
   serial number. Testudo accepts an MDM record only if:
   - its user (Intune `userPrincipalName`, Jamf `username` or email)
     equals the Testudo user's username or email, compared without
     regard to case; and
   - no other paired device claims the same serial number. If two
     devices claim one serial number, both fail with *"two devices claim
     serial …"*, and the console shows the conflict.

3. **Two MDMs first: Microsoft Intune and Jamf Pro.** They are the most
   common for iPhones in the companies Testudo targets. A new kind,
   `mdm_connection`, holds one connection:
   - `type`: `intune` or `jamf`;
   - Intune: `tenant_id`, `client_id`, and the client secret in the
     secret store (`client_secret_ref`, as for OIDC providers). The app
     registration needs the application permission
     `DeviceManagementManagedDevices.Read.All`.
   - Jamf Pro: `url`, `client_id`, and the client secret in the secret
     store. The API client needs the privilege *Read Mobile Devices*.
     The token comes from `POST /api/v1/oauth/token` with
     `client_credentials`. Jamf Pro has no compliance verdict for
     phones of its own, so the connection may name a Smart Group
     (`compliance_group`) whose members count as compliant.

   Other MDMs (Kandji, Mosyle, Workspace ONE) can follow with the same
   kind. A general webhook is left out: it would trust whoever calls it.

4. **What the MDM vouches for.** On a match, Testudo builds the posture
   from the MDM record and keeps only `app_version` from the phone's
   report:

   | Attribute | Intune | Jamf Pro |
   | --- | --- | --- |
   | `managed` | the record exists | `managed` |
   | `os_version` | `osVersion` | `osVersion` |
   | `disk_encrypted` | `isEncrypted` | data protection on |
   | `screen_lock` | not reported: a step with `screen_lock` fails; require a passcode in the compliance policy and check `compliant` instead | `passcodePresent` |
   | `compliant` (new) | `complianceState = compliant` | the device is in the Smart Group the connection names; empty: not checked |
   | `jailbroken` (new) | `jailBroken = jailbroken` | `jailbreakStatus` |

   The device step gets three new fields:
   - `require_mdm`: only a posture an MDM connection built passes; the
     phone's own report does not count. Without it, either passes;
   - `compliant`: the MDM says that the device meets its policies;
   - `not_jailbroken`.

   `compliant` and `not_jailbroken` need `require_mdm`: the phone cannot
   vouch for them, and the posture endpoint ignores them when a phone
   sends them. A report from the MDM shows its age as the time of the
   MDM's last contact with the device (Intune `lastSyncDateTime`, Jamf
   `lastInventoryUpdateDate`), not as the time Testudo asked. A device
   that has not contacted the MDM within `max_report_age` fails the step.

5. **When Testudo asks the MDM.**
   - When a posture report with `mdm_serial` comes in, Testudo looks up
     that serial number and keeps the result next to the report. The
     lookup is limited to once every 5 minutes for each device.
   - Every 15 minutes the cluster's leader looks up again every device
     with a serial number, so a device that falls out of compliance is
     paused without waiting for the phone. The grant loop of ADR 0043
     then judges it as before.
   - If the MDM cannot be reached, Testudo keeps the last result until
     `max_report_age` is over, then the step fails with *"the MDM was
     not reachable since …"*. It fails closed.
   - The connection's page shows the last lookup, its error, and how
     many devices matched.

6. **Privacy.** Testudo keeps only the attributes of the table above,
   the serial number, and the MDM's device id, and only for paired
   devices. It does not list or copy the MDM's inventory. Unpairing a
   phone deletes its MDM data.

## Delivery

1. The `mdm_connection` kind, its Intune and Jamf clients (with
   recorded test servers), and the connection test in the console.
2. `mdm_serial` in the signed report, the match by serial and by
   person, the conflict rule, and the posture the MDM builds.
3. The step's `require_mdm`, `compliant` and `not_jailbroken`, the editor,
   **Try it**, and the leader's 15-minute lookup.
4. The iOS app reads `testudo.mdm_serial` from its managed configuration
   (testudo-ios), and the user guide explains how to set up both MDMs.

## As delivered

- The client secret is a **password credential** that the connection
  names (`credential`), not a `client_secret_ref`. **Test** on the
  credential logs in to the MDM and asks about a serial number that no
  device has.
- The MDM's answer is kept next to the phone's report in the replicated
  store (`mobile-mdm-<device>`). `posture.Read` hands the MDM's view to
  every check: the gate sets, the grant loop, requests and **Try it**.
  A step that requires an MDM fails with the reason of the last lookup,
  such as *"no MDM knows serial …"* or *"… gives serial … to bob, not to
  alice"*.
- A phone's report starts a lookup only while a connection is enabled.
- Not built yet: a status view on the connection's page (last lookup,
  error, number of matched devices). For now, the reasons show in the
  access log, in **Try it** and in the step's failure.
- The Jamf Pro client reads the fields that the Jamf Pro API reference
  names, in their sections (`general`, `userAndLocation`, `security`,
  `groups`). It has been tested against a recorded test server, not yet
  against a real Jamf Pro.
- Tests: `TestDeviceStepMDM`, `TestDeviceStepRules` (model);
  `TestIntune`, `TestJamf`, `TestJailbroken` (clients);
  `TestJudgeMDM`, `TestCheckMDMEvery` (engine);
  `TestMobilePostureSerial` and `TestMobilePosture` (endpoint: a phone
  cannot claim `from_mdm` or `compliant`); `testMDMSerial` (iOS app).

## Consequences

- A company with an MDM can rely on the MDM's view of a device, which
  the phone cannot fake. Without an MDM, the step works as before.
- Setup needs work in the MDM: an app registration or API client, and an
  app configuration for the Testudo app. The guide shows both.
- The match depends on the person's username or email being the same in
  the MDM and in Testudo. Where they differ, the step fails with a
  reason that names both values.
- The app must be installed as a managed app. If it is installed from
  the App Store by hand, it gets no managed configuration and no
  serial number.

## Questions (answered 2026-12-07)

- Q1. Start with Intune and Jamf Pro? **Yes.**
- Q2. Match through managed app configuration, and require the MDM
  record's user to be the Testudo user? **Yes.**
- Q3. Add `compliant` (the MDM's own compliance verdict) and
  `not_jailbroken` to the device step? **Yes.**
