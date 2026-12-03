---
type: Reference
title: "Journeys: everything works together"
description: "States: works, partly (some effects happen), broken (the effects that happen are wrong), missing (no effect beyond the first step)."
status: stable
tags: [development, testing, reference]
timestamp: "2026-11-26T18:46:44Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:46:44Z }
---

# Journeys: everything works together

> Progress: steps 3.1 (the evidence model), 3.2 (nmap), 3.3 (DHCP, NAC,
> identity and switch evidence), 3.4 (resolved fields with their source
> in the console), 3.5 (merge and un-merge) and 3.6 (a host with its DNS,
> PTR, DHCP and services inline) and 3.7 (ownership: port forwards, NAC MAC,
> delete with detach or delete), 3.8 (the consistency checker) and 3.9
> (the remaining journeys, with real daemons in netns) are built. The
> gate `internal/integration.TestEveryJourneyHasATest` fails when a
> journey names no test or a test that does not exist. the rows say which
> part of a journey it closed.

Prompt 17, step 1. Each journey is a path through several features: one
action in one place and every place it touches. For each: the steps (the
action and every effect the system should have), the kinds it touches,
and the state today with evidence.

States: **works**, **partly** (some effects happen), **broken** (the
effects that happen are wrong), **missing** (no effect beyond the first
step).

Evidence is a test. A journey that does not work yet has a test wrapped
in `testutil.KnownBroken(t, "<journey>", …)`. That test passes while the
journey fails and fails once it works, so the marker is removed then and
the row here changes. `TESTUDO_KNOWN_BROKEN=run go test ./...` runs them
as ordinary tests and shows what each reports. UI-only gaps cite the file
and the missing control. They get Playwright tests in step 3, when there
is a control to test.

The end-to-end tests of §5 (netns with Unbound, Kea, nmap and FreeRADIUS,
and Playwright) are written per journey as it is built (step 3). The
column "Test" names the test that is evidence today.

## Summary

| # | Journey | State | Test (today) |
| --- | --- | --- | --- |
| J1 | Create a host: offer DNS A/AAAA + PTR inline, conflicts, one change set | works (3.6); with Unbound and Kea in netns: dig resolves the name and the PTR, DHCP hands out the reservation (3.9) | `confapi.TestJourneyJ1HostRelatedObjects`, `tests/e2e/specs/host-related.spec.mjs`, `TestServicesEndToEnd` |
| J2 | Change a host's address: records, reservation, services, NAC, impact | works (3.6, 3.7, netns 3.9): records, reservations and port forwards made for a host follow it; its NAC endpoint is offered a new MAC; rule impact as before | `svcrender.TestJourneyJ3RecordsFollowTheirHost`, `TestReservationFollowsItsHost`, `fwrender.TestPortForwardFollowsItsHost`, `confapi.TestNACEndpointIsOfferedTheNewMAC`, `TestServicesEndToEnd` |
| J3 | Delete a host: dependents shown and handled | works (3.7): derived objects are detached or deleted with it; rules, groups and services still block | `confstore.TestDerivedObjectsOfAHost`, `confapi.TestJourneyJ3DeleteAHostWithItsDependents`, `tests/e2e/specs/host-related.spec.mjs` |
| J4 | DHCP lease for a new device: device record, fingerprint, "Make static" | works (3.3, 3.6, 3.9 with Kea in netns) | `engine.TestLeasesAsEvidence`, `discovery.TestParseDHCPRequest`, `TestServicesEndToEnd` |
| J5 | nmap with OS and services: evidence with source, time, confidence; diff | works (3.1, 3.2 evidence, confidence and diff; 3.4 display; 3.6 services offered as bound services) | `discovery.TestJourneyJ5NmapOSKeepsItsAccuracy`, `discovery.TestJourneyJ5ClosedPortLeavesTheDevice`, `TestNmapFixtures`, `tests/e2e/specs/devices.spec.mjs` (pass) |
| J6 | Convert a device to a host: prefill, merge, DNS/DHCP, link stays | works (3.6, 3.9): the host form filled from the device offers DNS and DHCP; the host keeps the device's ID (`devices`) | `tests/e2e/specs/host-related.spec.mjs` |
| J7 | Several devices are one machine: suggest, merge, keep evidence | works (3.1, 3.5) | `discovery.TestJourneyJ7SameMACNewAddressIsOneDevice`, `TestMergeAndUnmerge`, `TestRotatedMACAttachesByClientID`, `TestSuggestions`, `tests/e2e/specs/device-merge.spec.mjs` |
| J8 | Switch, LLDP or NAC sees a device: one record, mismatches as findings | works (3.1–3.3 one record; 3.8 a NAC endpoint whose MAC differs from its host's is a finding) | `discovery.TestJourneyJ8WeakerSourceDoesNotOverwrite` (passes) |
| J9 | Threat or anomaly hits an address: device, host, user, port, NAC in one click; quarantine | works (3.9): an anomaly about an address shows who it is, Open the device and Quarantine; an unknown address offers Identify | `tests/e2e/specs/locate.spec.mjs` |
| J10 | Rename a zone, interface or VLAN: everything follows | works (3.9): by ID; references by device name are findings (3.8) | `svcrender.TestJourneyJ10RenamedInterfaceIsFollowed`, `netcheck.TestConsistencyChecks` |
| J11 | Port forward to a host: follows the host, flow shows the host | works (3.7 follows; 3.10b an inbound forward shows the public address, the forward and the host behind it) | `fwrender.TestPortForwardFollowsItsHost`, `flowattr.TestInboundPortForwardShowsTheHostBehind` |
| F1 | A flow names its device, host and user as of its time | works (3.10b): `attrs.ends` per side with IDs, switch port, NAC role, a name snapshot and the quality | `flowattr.TestJourneyFlowCarriesTheHost`, `flowattr.TestFlowsAreResolvedAsOfTheirTime`, `flowattr.TestInternalEndpointsResolve` |
| F2 | Address-binding history: old traffic stays with the old owner | works (3.10a): hosts, leases, the identity map, WireGuard peers and the inventory report who has each address; lookups take a time | `bindings.TestAddressMovesBetweenDevices`, `storage.TestBindingsRoundTrip` |
| F3 | A flow carries the DNS name the client asked for | works (3.10c): Unbound writes dnstap to the engine; a flow is joined with its client's answer of the last 60 s (`attrs.qname`) | `dnstap.TestJoinWithinTheWindow`, `dnstap.TestFrameStream`, `flowattr.TestFlowCarriesTheNameAskedFor`, `TestServicesEndToEnd` |
| F4 | Flows received from switches resolve the same way | works (3.10d): IPFIX and NetFlow v9 on the node setting's port, resolved like the node's own, `attrs.observer` names the exporter | `ipfix.TestCollectorDecodesAnExporter`, `engine.TestReceivedFlowsResolveAndSayWhoSawThem` |
| F5 | A deleted host's name stays on its old flows | works (3.10b): the snapshot is stored with the flow | `flowattr.TestDeletedHostStaysInOldFlows` |

Every journey names its tests; `internal/integration.TestEveryJourneyHasATest`
fails when one names none or a test that does not exist.

## J1 Create a host with name, FQDN and address

**Steps.** Host form: name, FQDN `nas.home.arpa`, address 192.168.1.10.
Should then: offer A/AAAA in the local zone that holds the FQDN, and a
PTR in the reverse zone of the subnet; say if a record exists or the name
is taken; save the host and its records in one change set with one
confirm.

**Objects.** host, dns_record, dns_resolver (its local zone), dhcp_scope
(the domain), change set.

**State: missing.**
- The host form has no related objects. `model.Host`
  (`internal/model/objects.go:23`) has addresses, FQDNs and MAC, and its
  FQDNs are *inputs*: "resolved through the node's resolver". A host's
  name is never published.
- `model.DNSRecord{Host, Type, Value, TTL}` holds the address as a copy
  and does not refer to a host.
- `svcrender` (`internal/svcrender/daemons.go:28`, `AddressRecords`)
  renders A and PTR for DNS records and DHCP reservations only. Reverse
  records exist for reservations, not for hosts.
- No conflict check across kinds. `confstore/checks.go` checks within a
  kind.
- A change set exists (pending changes plus a confirm), but a form saves
  one object.

## J2 Change a host's address

**Steps.** Edit the host's address .10 → .11. Should then update (or
offer to update) its DNS records, its DHCP reservation, the services
bound to it, the NAC endpoint, and show which rules' effect changes.

**Objects.** host, dns_record, dhcp_scope (reservations), service
(`hosts` runs_on), nac_endpoint (`host`), filter_rule, nat_rule.

**State: partly.**
- **Follows:** what refers to the host by ID. Rules, services
  (`Service.Hosts`), host groups and NAC endpoints (`NACEndpoint.Host`)
  get the new address on the next render.
- **Does not follow:** copies.
  - A DNS record keeps `Value: 192.168.1.10`.
    `svcrender.TestJourneyJ3RecordsFollowTheirHost` fails for this.
  - A DHCP reservation (`DHCPScope.Reservations[]`, inline, with MAC,
    address and hostname) keeps its address and MAC.
  - A NAC endpoint keeps its own `MAC` when the host's MAC changes.
- No impact preview on a host edit. The rule base preview exists for
  rule changes.

## J3 Delete a host

**Steps.** Delete a host that has records, a reservation, rules, groups
and a NAC endpoint. Should list the dependents and offer cascade,
reassign or keep per dependent. Nothing dangles.

**State: partly.**
- **Works:** deleting an object that is referenced by ID is refused with
  the list (`confstore/state.go:403`, "is still used by").
- **Missing:** the copies are not dependents. A DNS record or reservation
  holding the address stays after the host is gone, and still answers.
  There is no cascade or reassign either, only the refusal.

## J4 A DHCP lease appears for a new device

**Steps.** A new phone gets a lease. Should create or update the device
(MAC, vendor, option 12 hostname, option 55 fingerprint, vendor class)
and offer "Make static", which makes the host, reservation and DNS
records in one step.

**Objects.** lease (Kea, runtime), device (discovery), host,
dhcp_scope, dns_record.

**State: missing.**
- `internal/discovery/hostname.go` reads lease files for *names* of
  devices found otherwise. A lease does not create a device. The
  fingerprint (option 55) and vendor class are not read.
- The leases view (`internal/web/assets/config.js:3257`, `leasesView`)
  has Refresh and nothing per row: no "Make static".

## J5 Run an nmap scan with OS and service detection

**Steps.** Scan profile "os" or "services" against a range. Should store
the OS with accuracy, the open ports and service versions on the device,
with source and time, then offer services as bound services and show
what changed since the last scan.

**State: partly.**
- **Works:** nmap runs with `-oX` (profiles in
  `internal/discovery/scanjob.go`; `-O` needs root, `-sV`) and is parsed
  from XML (`nmap.go`, `parseNmapXML`). Service product and version are
  kept as strings ("22/tcp ssh OpenSSH 9.6").
- **Lost:**
  - The OS match's `accuracy`: `nmapOSMatch` reads the name only.
    `TestJourneyJ5NmapOSKeepsItsAccuracy` fails for this.
  - Source and time per fact: `Device.Source` is one string for the
    whole record, and the last writer sets it.
- **Wrong:** ports only accumulate (`mergeUniqUint16`). A port closed in
  the latest scan stays open forever, and there is no "since the last
  scan". `TestJourneyJ5ClosedPortLeavesTheDevice` fails for this.
- **Missing:** offering services as bound services.

## J6 Convert a device to a host

**Steps.** From the device: prefill name, FQDN, addresses, MAC, kind, OS
and services. Merge with an existing host by MAC, address or FQDN. Offer
DNS and a DHCP reservation in the same flow. Device and host stay linked.

**State: partly.**
- **Works:** `internal/web/assets/convert.js` prefills name, address and
  MAC, and merges into an existing host by address or MAC.
- **Missing:**
  - DNS and DHCP in the flow.
  - Kind, OS and services.
  - Merge by FQDN.
  - A lasting link: the device has no ID in the model, and the host does
    not know which device it came from.

## J7 Several devices are the same machine

**Steps.** A laptop on Wi-Fi and wired; a VM whose address changes; a
phone with a randomised MAC. Should suggest a merge with the evidence,
merge with field-level choice, keep all evidence and history, and allow
un-merge.

**State: broken.**
- The inventory is keyed by address (`devices.go`:
  `m map[string]*Device // keyed by IP`). A device that changes address
  becomes a second device, and the first goes stale.
  `TestJourneyJ7SameMACNewAddressIsOneDevice` fails: one MAC with two
  addresses gives 2 devices.
- Randomised MACs are classified (`MACType`) but used for nothing.
- No merge or un-merge, and no history beyond FirstSeen and LastSeen.

## J8 A switch, LLDP or NAC sees a device

**Steps.** LLDP/CDP, SNMP, a switch's MAC table or a RADIUS session sees
a device. Should add port, VLAN, identity and role to the same device
record, and turn mismatches with the host (other MAC, other VLAN) into
findings.

**State: partly.**
- **Separate records:** LLDP and SNMP fields live on the discovery
  device (`LLDPChassisID`, `SysName` …). Switch data lives in
  `internal/infra` (crawl results). NAC lives in `nac_endpoint` objects
  and RADIUS sessions. Nothing joins them into one record, and nothing
  reports mismatches.
- **Overwrites:** every field is last-writer-wins whatever the source.
  An mDNS name replaces the name the DHCP server handed out.
  `TestJourneyJ8WeakerSourceDoesNotOverwrite` fails for this.

## J9 A threat list or anomaly hits an address

**Steps.** An anomaly or threat-list hit on 192.168.1.30. One click
should find the device, host, user, switch port and NAC endpoint, and
quarantine from there.

**State: missing.**
- `internal/web/assets/anomalies.js` and `internal/web/anomaliesapi.go`
  offer acknowledge, expected, not-caused, useful, noise, assign, mute
  and undo. There is no locate or quarantine action.
- Quarantine exists on its own: `NACEndpoint.Quarantined`, by MAC. It is
  not reachable from an address.

## J10 Rename a zone, interface or VLAN

**Steps.** Rename. Should change every reference, rendered config, DNS
view, DHCP scope and topology label with it.

**State: works by ID, partly for old references.**
- Zones, VLANs and interfaces are referenced by ID (`model.Ref`,
  `ObjRef`). A rename changes the name only, and renders read the
  current name.
- An interface reference made before IDs still holds a *device name*
  (`confstore/refs.go`, `State.Device`, `hasInterfaceNames`). It does not
  follow a change of the device. `confstore` reports such references for
  migration.
- Test in step 3: an end-to-end rename with the render diff.

## Journeys found in the code

### J11 Port forward to a host

`nat_rule.translate_to` is an address string, not a host reference. A
port forward to `nas` does not follow nas to .11. The flow shows
pre-NAT and post-NAT addresses, not the host
(`flowattr.TestJourneyFlowCarriesTheHost`). **Partly.**

### F1–F5 Observation relations (§6)

- **F1 Flows name their device, host and user.** `flows.Attrs` carries
  site, zone, VRF, tunnel/peer, user (WireGuard peers only), pre/post
  NAT, load-balancer role, country/ASN/org, service, threat, app/host
  (SNI). No device, host, switch port, NAC role, rule or resolution
  quality. **Missing.** `TestJourneyFlowCarriesTheHost` shows a flow from
  the host `nas` with `{"site":"hq","zone":"lan"}` only.
- **F2 Binding history.** `lanid.Binding` has Since and Until for the
  *current* binding. Leases, static hosts, tunnel addresses and NAT have
  no address ↔ owner history. Resolution at the observation's time is
  impossible. **Missing.**
- **F3 DNS name the client asked for.** Unbound is rendered without a
  query log (no `log-queries`/`log-replies`/dnstap in `svcrender`).
  `FlowStats.DNSName` comes from reverse lookups. **Missing.**
- **F4 Flows from switches and routers.** `internal/ipfix` is an
  exporter. No IPFIX, NetFlow or sFlow is received. **Missing.**
- **F5 Deleted objects in old observations.** The flows table stores
  `attrs` as JSON of names, not IDs with a snapshot. **Missing.**
