---
type: Reference
title: "Prompt 17 report: everything works together"
description: "Step 4 of prompt 17: the journey map before and after, with every journey's tests and status, and what is left."
status: stable
tags: [references, history, reference]
timestamp: "2026-11-26T19:12:44Z"
generated: { by: docs-agent/1, at: 2026-11-26T19:12:44Z }
---

# Prompt 17 report: everything works together

Step 4 of prompt 17: the journey map before and after, with every
journey's tests and status, and what is left.

- **Before** is the map as first written (commit 777dfd2).
- **After** is the branch `feat/p17-journeys` as of step 3.10e.
- The details per step are under "As built" in
  [adr-journeys.md](../../decisions/0033-journeys.md).
- The map itself, with every test, is [journeys.md](../../development/testing/journeys.md).
  `internal/integration.TestEveryJourneyHasATest` keeps it honest.

## Before and after

| # | Journey | Before | After | Tests |
| --- | --- | --- | --- | --- |
| J1 | Create a host with DNS A/AAAA and PTR inline | missing | works | `confapi.TestJourneyJ1HostRelatedObjects`, `host-related.spec.mjs`, `TestServicesEndToEnd` (Unbound and Kea in netns) |
| J2 | Change a host's address | partly | works | `svcrender.TestJourneyJ3RecordsFollowTheirHost`, `TestReservationFollowsItsHost`, `fwrender.TestPortForwardFollowsItsHost`, `confapi.TestNACEndpointIsOfferedTheNewMAC`, `TestServicesEndToEnd` |
| J3 | Delete a host | partly | works | `confstore.TestDerivedObjectsOfAHost`, `confapi.TestJourneyJ3DeleteAHostWithItsDependents`, `host-related.spec.mjs` |
| J4 | A DHCP lease for a new device, Make static | missing | works | `engine.TestLeasesAsEvidence`, `discovery.TestParseDHCPRequest`, `TestServicesEndToEnd` |
| J5 | nmap with OS and services | partly | works | `discovery.TestNmapFixtures`, `TestJourneyJ5NmapOSKeepsItsAccuracy`, `TestJourneyJ5ClosedPortLeavesTheDevice`, `engine.TestCompareScansNamesVersionAndOSChanges` |
| J6 | Convert a device to a host | partly | works | `host-related.spec.mjs` |
| J7 | Several devices are one machine | broken | works | `discovery.TestJourneyJ7SameMACNewAddressIsOneDevice`, `TestMergeAndUnmerge`, `TestRotatedMACAttachesByClientID`, `TestSuggestions`, `device-merge.spec.mjs` |
| J8 | Switch, LLDP or NAC sees a device | partly | works | `discovery.TestJourneyJ8WeakerSourceDoesNotOverwrite`, `engine.TestNACAsEvidence`, `netcheck.TestConsistencyChecks` |
| J9 | A threat or anomaly hits an address | missing | works | `locate.spec.mjs` |
| J10 | Rename a zone, interface or VLAN | works by ID | works | `svcrender.TestJourneyJ10RenamedInterfaceIsFollowed`, `netcheck.TestConsistencyChecks` |
| J11 | Port forward to a host (found in the code) | partly | works | `fwrender.TestPortForwardFollowsItsHost`, `flowattr.TestInboundPortForwardShowsTheHostBehind` |
| F1 | A flow names its device, host and user | missing | works | `flowattr.TestJourneyFlowCarriesTheHost`, `TestFlowsAreResolvedAsOfTheirTime`, `TestInternalEndpointsResolve`, `flow-ends.spec.mjs` |
| F2 | Address-binding history | missing | works | `bindings.TestAddressMovesBetweenDevices`, `storage.TestBindingsRoundTrip` |
| F3 | The DNS name the client asked for | missing | works | `dnstap.TestFrameStream`, `TestJoinWithinTheWindow`, `flowattr.TestFlowCarriesTheNameAskedFor`, `TestServicesEndToEnd` (real Unbound) |
| F4 | Flows from switches and routers | missing | works | `ipfix.TestCollectorDecodesAnExporter`, `engine.TestReceivedFlowsResolveAndSayWhoSawThem` |
| F5 | A deleted host stays in its old flows | missing | works | `flowattr.TestDeletedHostStaysInOldFlows` |

## What was built, by step

| Step | What | Commit |
| --- | --- | --- |
| 1–2 | Journey map, failing tests, ADRs I1–I6 | 777dfd2 |
| 3.1 | Devices as evidence; inventory keyed by device ID; stored in SQLite | 1baf6bc |
| 3.2 | nmap OS accuracy, class, service confidence, scan range; intrusiveness; raw-socket check | fbe0ec7 |
| 3.3 | Passive DHCP listener (options 12, 55, 60, 61); leases, NAC, identity map and MAC tables as evidence | 021e2d5 |
| 3.4 | Device sheet with every entry; provenance on hover; personal data behind `view.personal` | 54d999a |
| 3.5 | `device_merge`; automatic attach of rotated private MACs; merge suggestions | 6a7cb95 |
| 3.6 | Records and reservations follow their host; `POST /hosts/related`; host form with related objects; Make static | 4cc27ec, c2ddd5a |
| 3.7 | Port forwards follow their host; NAC MAC offered; delete with detach or delete | 9e4d477 |
| 3.8 | Consistency checker: seven checks with fixes; Objects › Consistency; Health | a569d49 |
| 3.9 | J1, J2 and J4 with Unbound, Kea and dhclient in netns; host ↔ device link; who-is and quarantine; J10; the journey gate | 3d67b83 |
| 3.10 | Binding history, flow ends, dnstap, IPFIX and NetFlow v9 receive, ends in the console | 3285dd6, a5114a6, 74f0251, fe1ab33, 9adb961 |

## Where it departs from the prompt or the ADRs

Each departure is written up where it happens, in the "As built"
sections.

- **nmap `-O`** runs in the daemon, which is root, as `tcpdump` does,
  and is refused up front without raw sockets. There is no separate
  helper path.
- **Scan profiles** are light, moderate or intrusive. The ADR said
  passive, light or intrusive, but no nmap scan is passive.
- **dnstap** is read without the dnstap and protobuf modules (Q6 assumed
  them). Frame Streams and the few protobuf fields are decoded by hand.
- **Evidence on hover:** the list shows the winning source on hover; the
  sheet lists all evidence.
- **The consistency checker** runs on demand and every five minutes, not
  after every commit. It also runs on every member, which is harmless
  because it only reads.

## Open

- **Not built:**
  - dismissing a merge suggestion;
  - reassigning a host's dependents to another host;
  - opening the collector port automatically in the firewall;
  - sFlow.
- **Observations and the console:**
  - ends on sessions, log records, alerts, DNS queries and NAC sessions
    (flows have them);
  - filling ends in later (asynchronously);
  - filters by host group and by the deciding rule;
  - a flow detail listing every relation.
- **Tests:**
  - nmap against a target in netns (XML fixtures cover the parsing);
  - FreeRADIUS in netns for J8 and J9 (covered by unit tests and the lab
    run of prompt 13).
- **Prompt 16** (external data) is approved and waits. The DHCP option
  55 fingerprint database belongs there.
