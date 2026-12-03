---
type: Architecture Decision
title: "ADR: everything works together (prompt 17)"
description: "The journey map (journeys.md) shows one cause behind most gaps:"
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-26T19:03:33Z"
generated: { by: docs-agent/1, at: 2026-11-26T19:03:33Z }
---

# ADR: everything works together (prompt 17)

Status: **approved** 2026-11-26 (all recommendations, Q1–Q8). Built step by step; see "As built" at the end.

The journey map (`journeys.md`) shows one cause behind most gaps:

- **Copies.** A DNS record, a DHCP reservation, a NAC endpoint's MAC and
  a port forward's target each hold a *copy* of a host's address or MAC,
  so they do not follow the host.
- **An inventory keyed by address.** Discovery keeps one flat record per
  address. Each field is last-writer-wins, and there is no evidence,
  confidence or history.

The ADRs below fix the two causes and build the journeys on them.

## I1 Device evidence model and precedence

**Decision.**

- **A device is a record in the node's SQLite database, not a model
  object.** Evidence changes every few seconds, and replicating it
  through the cluster's log would cost more than it is worth. A
  member's view of a device is what that member saw. The console asks
  every member and joins the answers by device ID, as site flows do
  today.
- **The device ID is the same on every member.**
  - For a globally unique MAC (U/L bit 0): UUIDv5 of the MAC.
  - For a device without a usable MAC (routed, or randomised before any
    other evidence): a random UUID at first sight. Members that see the
    same randomised MAC agree through I2.
- **What people decide is a model object and replicates.**
  - Manual evidence: `device_note`, holding attribute, value and who set
    it.
  - Merges: `device_merge` (I2).
  - The link to a host: `Host.Devices []string`, device IDs, role
    "observed as".
- **An evidence entry** (table `device_evidence`):
  - device ID, attribute, value
  - source: `arp`, `dhcp`, `dhcp_fp`, `mdns`, `netbios`, `lldp`, `cdp`,
    `snmp`, `nmap`, `nac`, `identity`, `mac_table`, `manual`, `flow`
  - reporter: node, switch or scan job
  - first seen, last seen
  - confidence, 0–100
  - optionally the scan ID

  A new value for the same attribute and source closes the old entry,
  which stays as history. History keeps the last 50 changes per
  attribute and source, within the device retention setting.
- **The address is evidence, not the key** (`address` attribute, from
  ARP, DHCP, NDP, nmap or flows). An address change adds an entry and
  never creates a device.
- **Resolved fields** are name, OS family, OS version, kind, vendor,
  owner, addresses, open ports and services. They are computed when read,
  never stored:
  1. Manual evidence wins.
  2. Otherwise each attribute has a source ranking, a table in
     `internal/devices/precedence.go` that is also rendered into the
     docs. For name: host object > DHCP reservation > DHCP option 12 >
     NAC identity > LLDP/CDP > SNMP sysName > mDNS > NetBIOS > reverse
     DNS. For OS: nmap > DHCP fingerprint > LLDP/SNMP sysDescr > TTL
     heuristic.
  3. Within a rank: confidence × freshness, where freshness halves per
     source half-life (ARP 1 h, DHCP the lease time, nmap 7 days,
     LLDP/SNMP 1 day). A newer entry wins a tie.

  The resolved value carries its entry, so the UI says "from nmap, 2 h
  ago, 96 %" and lists the other entries on hover.
- **Ports are a set per scan, not a union.** A scan's ports replace that
  scan's earlier ports for the targets it covered. The diff against the
  previous scan is stored with the scan ("opened 443, closed 80"). Ports
  seen in flows are their own source (`flow`) and age out.
- **nmap:**
  - Parsed from `-oX` as today, plus `osmatch@accuracy`,
    `osclass` (vendor, family, generation, type) and `service@conf`,
    `cpe`.
  - Confidence is nmap's accuracy for the OS, and `conf × 10` for a
    service.
  - Profiles state their intrusiveness (passive, light, intrusive).
    `-O` runs through the privileged helper only with `scan.start` on
    the profile.

**Why not model objects for devices.** Thousands of devices, each changing
every few seconds, would flood the replicated log and the audit log. What
must survive and replicate is what a person decided, and those parts are
model objects.

## I2 Merge rules and identity across MAC randomisation

**Decision.**

- **A globally unique MAC is the identity** of a local device. The same
  MAC is the same device, whatever its addresses. A VM whose address
  changes is one device with two address entries: no merge is needed.
- **Randomised MACs** (U/L bit 1) are flagged and identified by other
  evidence, strongest first:
  1. the 802.1X identity or certificate from NAC
  2. DHCP client ID (option 61)
  3. DHCP hostname together with the option 55 fingerprint and vendor
     class

  Rules 1 and 2 are exact: a new randomised MAC with a known client ID
  or identity is **attached to that device automatically**, and the
  device records the MAC rotation as evidence. Rule 3 only **suggests**.
- **Merge suggestions** list the evidence behind them. They come from:
  - rule 3
  - wired and Wi-Fi interfaces of one machine: the same hostname and the
    same user or identity at overlapping times, on different MACs
  - the same SNMP engine ID or LLDP chassis ID behind two management
    addresses
- **A merge is a `device_merge` model object:** the members' device IDs
  plus a field choice per attribute (which member's entry wins, or "by
  precedence"). The merged device takes the ID of the first member. The
  others become aliases. Evidence stays with the member it was seen on,
  so **un-merge is deleting the object** and loses nothing.
- **Auto-attach and merges are audited.** Auto-attach also adds an entry
  that says by which identifier, so it can be undone as a split.

## I3 Ownership of derived objects

**Decision: derived objects refer to their source; they do not copy it.**

- **DNS records:** `dns_record` gets `host` (`Ref[Host]`, role
  "publishes"). With `host` set, the value is taken from the host's
  addresses when rendering: A for IPv4, AAAA for IPv6. The record's own
  `value` must then be empty. PTR records in the matching reverse zone
  are rendered for every published A/AAAA unless the record says
  `ptr: false`. These records **follow** the host.
- **DHCP reservations:** a reservation (still inline in the scope) gets
  `host`. Its MAC, address and hostname come from the host. Reservations
  **follow** the host.
- **Port forwards:** `nat_rule` gets `translate_host` beside
  `translate_to`. They **follow** the host.
- **Bound services:** already `Service.Hosts` by ID. They follow today.
- **NAC endpoints are offered, never automatic.** `NACEndpoint.MAC`
  stays its own field: a MAC is what 802.1X and MAB authorise, so it
  changes only when a person accepts it. When the host's MAC changes, the
  host form offers "update the endpoint's MAC too". Without that, the
  consistency checker reports the mismatch (I5).
- **Deleting a source:** the delete is refused as now. The form lists
  the dependents with a choice for each:
  - **cascade:** delete it in the same change set
  - **reassign:** pick another host
  - **detach:** copy the current values into the dependent and drop the
    reference

  Detach is explicit, audited, and the checker watches the result.
  Nothing is orphaned silently.
- **Existing copies are not changed by an upgrade.** The checker
  reports a record or reservation whose value equals a host's
  address/MAC, with "Link to host" as the fix.

## I4 Inline creation and combined change sets

**Decision: use the change sets that exist** (`?changeset=` drafts, one
atomic `Commit` of all ops, one confirm). No new transaction mechanism.

- **Created objects return their ID.** A write into a draft returns the
  object's ID (the API assigns it at create). A host and its new record
  can then refer to each other in one draft.
- **The ObjectPicker's "Create … from …"** opens a small form in the
  popover, or in a stacked SideSheet for larger kinds. It writes into the
  form's draft, creating one on first use, and picks the result.
- **Related objects for a host** are computed by the server:
  `POST /api/v1/hosts/related` takes a host draft and returns proposals,
  each with a consequence line, its default values and why, and its
  conflicts.
  - The proposals: A/AAAA, PTR, DHCP reservation, bound services from
    the device's open ports, group membership, NAC endpoint.
  - Default sources: the zone from the address's interface, then the
    resolver's local zone; the domain from the DHCP scope; the reverse
    zone from the subnet.
  - Conflicts: a record exists, the address is in a pool, the name is
    taken, the address is leased to another MAC. Each comes with fixes
    (reuse, update, choose another).

  The host form shows the proposals as checkboxes. The CLI and the AI
  tools call the same endpoint.
- **Saving:**
  - A host with nothing ticked saves as today.
  - Anything ticked turns the save into a draft and opens the review: a
    list of every object with its operation, the permission each needs
    (authz decides per object) and the conflicts left. Then **one apply
    and one confirm**.
  - A missing permission blocks the review line, not the host. The user
    can untick it.

## I5 Consistency checker

**Decision: a `model` family of checks in `internal/netcheck`**, the
findings framework of prompt 9. Each finding names both sides and its
consequence, offers fixes as change-set ops, and offers "Mark as
intended".

- **Runs:**
  - on the leader, every 5 minutes
  - 10 s after a commit, debounced
  - on demand

  It reads the model and the members' device summaries.
- **Checks.** Each has a positive and a negative fixture.
  - A DNS record whose address no host or device has. Fixes: delete it,
    link it to a host, or mark as intended.
  - A reservation for a MAC whose host has another address. Fix: link
    to the host.
  - A host without device evidence for 30 days (setting). Fixes: mark as
    retired, or delete.
  - Two hosts with the same address (outside host groups).
  - A record or reservation that copies a host's value (I3 migration).
    Fix: link it.
  - A NAC endpoint whose MAC differs from its host's.
  - An interface reference that still holds a device name (J10).
- **Findings carry stable IDs** (check plus subject). They appear in
  Alerts and Health like the network checks, and their changes are
  replayable.

## I6 Observation relations (§6)

**Decision.**

- **Binding history.** Table `address_bindings`: address, VRF/site,
  device ID, host ID, user ID, MAC, source, from, until.
  - Sources: DHCP leases (Kea lease events), the identity map (lanid),
    static hosts, VPN tunnel addresses, NAT mappings, device evidence.
  - Retention: the longest flow or log retention.
  - Enrichment looks up the binding valid at the observation's time.
- **Stored with each observation** (flows, sessions, log records,
  alerts, DNS queries, NAC sessions, anomalies), per endpoint:
  - IDs: device, host, user, switch and port, NAC endpoint, zone,
    interface, rule, NAT rule, service
  - a snapshot: name, user name, country
  - the quality: `exact`, `derived`, `guessed` or `unknown`

  These go in the existing `attrs` JSON, under an `ends` key per side.
- **Enrichment at ingest within the live budget.** Reverse DNS and late
  identity are filled in asynchronously, marked `filled_later`.
- **DNS name the client asked for:** Unbound writes dnstap to a Unix
  socket, Testudo reads it, and the join is on client, answer address
  and time (60 s window).
- **External flows:** an IPFIX and NetFlow v9 collector, `internal/ipfix`
  receive side. Its flows are labelled with the exporter as observer and
  resolved the same way.

## Questions for approval

| # | Question | Recommendation |
| --- | --- | --- |
| Q1 | Where devices live | Node SQLite with deterministic IDs; manual evidence, merges and host links as model objects (I1) |
| Q2 | Automatic identity for randomised MACs | Only on exact identifiers (802.1X identity/certificate, DHCP client ID); everything else is a suggestion (I2) |
| Q3 | Derived objects | References that follow (DNS, PTR, reservations, port forwards); NAC MAC only offered; delete offers cascade, reassign or detach (I3) |
| Q4 | Combined changes | The existing draft change sets plus a server-side related-objects endpoint; no new transaction API (I4) |
| Q5 | Consistency checker | A model family in netcheck, findings with fixes in Alerts and Health (I5) |
| Q6 | DNS query names | dnstap from Unbound, which adds the dnstap and protobuf Go modules. Alternative: `log-replies` text parsing, with no new module but a parser of log lines |
| Q7 | Inbound flows (F4) | IPFIX and NetFlow v9 receive in this round; sFlow later |
| Q8 | Order | As in the prompt (3.1 to 3.10). Prompt 16 (external data) waits until this round is done, unless you want it first |

## As built

### 3.1 Evidence model

- `internal/discovery/evidence.go`: `Evidence`, `Provenance`, the
  attributes, the precedence tables `rank`, `confidence` and `halfLife`,
  and `DeviceIDForMAC` (UUIDv5).
- `internal/discovery/devices.go`: the inventory is keyed by device ID,
  with an index of current addresses and aliases for folded devices.
  - Identity:
    - by MAC, except multicast;
    - else by the current owner of the address;
    - else by the LLDP chassis;
    - else a new random ID.
  - A device first seen by address only is folded into the MAC device
    when its MAC appears, and its ID stays as an alias.
  - An address claimed by another MAC closes the old device's address
    entry.
  - A scan source (`nmap`) closes the ports and services it no longer
    reports, within the range it covered (`ScannedPorts`, nmap's
    `scaninfo`; parsed in 3.2). Probes only add.
  - Resolvers (`SetHostname` with its source; `Enrich` as `classifier`)
    are evidence and do not count as a sign of life.
- Storage: `device_records` and `device_evidence` in the node's SQLite
  (`internal/storage/devices.go`). The engine stores changes every 15 s
  and loads them at start (`internal/engine/devices.go`). Retention is
  90 days, a constant until the settings carry it.
  - The old `devices` table (one row per address) was written and never
    read. It is dropped.
- Randomised MACs still identify a device while they last. Matching
  across rotations (client ID, NAC identity) is 3.3 and 3.5.
- The console's device view carries `id` and `addresses`.

### 3.2 nmap

- **Parsed from `-oX`:**
  - The best `osmatch` with its `accuracy`, which becomes the OS
    evidence's confidence.
  - Its first `osclass`: family and generation as `os_family`
    ("Linux 5.X"), and the device type mapped to a kind.
  - Each service's `conf`, × 10, as the service's confidence.
  - The TCP `scaninfo` range as the scan's `ScannedPorts`, so a scan of
    1–1000 does not close port 8080.
- **Scan jobs report as `nmap`.** Before, they reached the inventory
  with no source and counted as passive, so their ports never closed.
  The reporter is `scan:<id>`.
- **Profiles state their intrusiveness:** light, moderate or intrusive.
  The ADR said passive, light, intrusive, but no nmap scan is passive.
  The `os` profile now also runs `-sV`.
- **Raw sockets, a change to the ADR.** The `os` profile does not go
  through a separate helper. The daemon runs as root (the unit has no
  `User=`), so nmap gets raw sockets the way `tcpdump` does.
  - With CAP_NET_RAW but without root, nmap is told `--privileged`.
  - Without either, the scan is refused before nmap starts
    (`ErrNoRawSockets`), and the profile is offered disabled.
  - Intrusive profiles stay under `scan.start`; no new action was added.
- **Stored scans and the diff:** the stored scan keeps the OS family and
  accuracy. The comparison of two scans names service version changes
  and OS changes, besides ports and MAC.
- **Fixtures:** `internal/discovery/testdata/nmap/` holds a Linux server,
  a Windows host, a printer and a low-confidence router.
- **Not yet:** offering a device's services as bound services (3.6).

### 3.3 DHCP, NAC, identity and switch evidence

- **New attributes:** `client_id`, `dhcp_fingerprint`, `dhcp_vendor`,
  `user`, `nac_identity`, `nac_role`, `switch`, `switch_port`, `vlan`.
  They resolve like the others (ranks in `evidence.go`: NAC over the MAC
  table over LLDP for the port; NAC over the identity map for the user).
- **Passive DHCP listener** (`discovery.DHCPListener`, on by default,
  `DHCPListenEnabled`):
  - A packet socket per interface with a kernel filter for IPv4 UDP to
    port 67, so only DHCP requests come up.
  - From each client request it reads the name (12), client ID (61),
    the options asked for (55, kept as the fingerprint) and the vendor
    class (60). Server replies and relayed requests are ignored.
  - The vendor class names the OS only where it plainly does (`MSFT
    5.0`, `android-dhcp-N`, `dhcpcd-…:Linux-x.y`, `udhcp`), as source
    `dhcp_fp`.
  - The option 55 fingerprint is kept and not guessed from. A
    fingerprint database is external data (prompt 16).
- **Fed every minute** (`internal/engine/evidencefeed.go`):
  - Kea's active leases: MAC, address, name, and the client ID (the DUID
    for v6; Kea's `client-id` is now read).
  - NAC's sessions:
    - the identity (inner identity, outer for EAP, certificate name);
    - the role, the switch (RADIUS client) and the port;
    - the user only for 802.1X, since MAB names no person.
  - The identity map's bindings (user per address).
  - The edge port each known MAC was learned on, from the switches'
    tables (`infra.Locate`).
- **Not signs of life:** these feeds set `NotLive`. A valid lease or a
  binding is not a sign of life, so LastSeen stays.
- **Not yet:** CDP (LLDP and SNMP observe as before); WireGuard peers
  (model objects, not inventory devices).

### 3.4 Resolved fields with their source

- **Devices list** (Inventory › Devices):
  - A row is a device ID, so it keeps its row when the address changes.
  - New columns: System, Kind and Plugged in (switch, port and VLAN).
    OS family and NAC role are hidden columns and facets.
  - Name, System, Kind and Plugged in say on hover where the value
    comes from: "from nmap, 2 h ago, 96 %".
- **Device sheet** (`devicesheet.js`, `GET /api/devices/{id}`, which
  needs view on discovery). The first column opens it, and it steps
  through devices in the list's order. It shows:
  - every resolved field with its source line;
  - open ports and services;
  - every evidence entry, newest first, with history dimmed.
- **Personal data:** the user and the 802.1X identity are personal.
  They are not in the live device list at all. The sheet shows them,
  and their evidence, only with `view.personal` on discovery; otherwise
  it says they were left out. This deviates from the prompt's "all
  other evidence on hover": the list shows the winning source on hover,
  and the sheet lists all evidence.
- **Browser test:** `tests/e2e/specs/devices.spec.mjs`.
  - It needs the test hook `POST /api/test/observe`, which exists only
    with `--test-hooks`, like live-push.
  - The side sheet failed two accessibility rules: its resize separator
    had no value, and its scrolling body could not take focus. Both are
    fixed in `sheet.js` for every sheet.
  - The accessibility helper now names the elements at fault.
- **Visual test:** it clears the sidebar's pinned and recent pages
  first, so its picture does not depend on the specs that ran before.

### 3.5 Merge and un-merge

- **The merge object.** `device_merge` (`internal/model/devices.go`)
  lists the device IDs (a new validation rule, `deviceid`, takes a UUID
  of any version) and the field choices. It is global, and it is a tab of
  Devices ("Merges").
  - It changes nothing running, so it applies at once with no countdown
    (ADR 0017). The console says so, and says "confirm" only when a
    change is pending.
- **Reading merges.** The engine gives the inventory the model's merges
  whenever the model state changed since they were last read
  (`Engine.Inventory`, a pointer comparison).
- **The merged device:**
  - It is shown once, named by its first device. Its evidence is all its
    devices' evidence, each entry naming its own device.
  - A field choice makes one device's value win for that field.
  - Either device's ID or address finds it.
  - Deleting the merge separates the devices with nothing lost.
- **Private MACs attached automatically** (rules 1–2 of I2). A new
  private MAC that brings a DHCP client ID or a client certificate a
  known device has joins that device, which records `attached_mac` with
  the identifier. Later frames of that MAC (ARP) reach the same device.
  - A client ID made from the MAC itself ("01" and the MAC) names
    nothing more and does not count.
  - A global MAC is never attached, only suggested.
  - The certificate is a new attribute, `certificate`.
- **Suggestions** (`Inventory.Suggestions`, `GET
  /api/devices/suggestions`). Each states its reasons:
  - the same client ID or certificate;
  - a private MAC with the same name, DHCP options and vendor class;
  - the same name and user at the same time on two MACs (wired and
    Wi-Fi);
  - the same LLDP chassis.

  Each rule has a positive and a negative case. Merged pairs are not
  suggested again.
- **Console:**
  - a banner above the device list with up to five suggestions;
  - "Merge…" as a bulk action;
  - the merge sheet, with a choice per field where the devices disagree;
  - "Separate" on a merged device.
- **Not yet:** dismissing a suggestion. It comes back until the devices
  are merged. A "not the same" decision would need a model object of
  its own; listed for 3.9.

### 3.6 A host with what comes with it

- **References (I3)** for DNS and DHCP:
  - `dns_record.target_host`: an A or AAAA record publishes the host's
    addresses of its type, with their PTR unless `no_ptr`.
  - A reservation's `host`: the host's MAC, its address in the subnet
    and its name.
  - `confstore.RecordValues` and `FollowReservation` fill both from the
    host. The checks and the renderers use them, so they cannot
    disagree.
  - The reference index counts both: a host they use cannot be deleted.
  - Copies stay as they were (the checker offers to link them, 3.8).
- **`POST /api/v1/hosts/related`** (in OpenAPI and the contract) takes
  the host as the form has it and answers proposals, each with:
  - its consequence, where its defaults came from, and its conflicts
    with fixes;
  - whether the caller may write it, and if not, what it needs.

  The proposals:

  | Proposal | Defaults and conflicts |
  | --- | --- |
  | A and AAAA records | Domain from the scope, then the DHCP settings, then the resolver, then `home.arpa`. Conflict: a record of the name exists; fix: use it for this host. |
  | Reverse entries | Their zone from the subnet. |
  | DHCP reservation | In the scope of the address. Conflicts: the address is in a pool, reserved, or leased to another MAC. |
  | Bound services | On the ports discovery found open. |
  | Host groups | Groups the host's neighbours in the subnet are in. |
  | NAC endpoint | Only when RADIUS clients exist. A known endpoint is linked instead. |
- **The host form (`hostrelated.js`):**
  - Proposals show as checkboxes. They are ticked for a new host and
    unticked when editing, so a plain edit stays plain.
  - Anything ticked saves the host and the objects into one change set,
    lists them for review, and applies them with one confirmation.
  - The IDs are made in the browser, so they can refer to each other.
- **Make static and device to host:**
  - "Make static…" on a lease (J4) opens the host form filled from the
    lease.
  - "Make a host with DNS and DHCP…" on a device (J6) opens it filled
    from the device.
- **Browser tests:** `tests/e2e/specs/host-related.spec.mjs` covers a
  new host and a device.
- **Not yet:** a record left as a copy is not converted. The
  "Create … from …" of the ObjectPicker existed already
  (`inlineCreate`). Its writes join the form's change set only when the
  form saves into one.

### 3.7 Ownership and update propagation

- **Port forwards:** `nat_rule.translate_host` (role `forwards_to`).
  - `confstore.NATTarget` and `FollowNAT` give the host's address (IPv4
    first).
  - The firewall renderer, the policy lookup, diagnosis and the
    engine's NAT view all read through them.
  - Check: a host or an address, not both, and a host needs a single
    address.
- **NAC endpoint:** when a host's MAC changes, the host form offers the
  host's endpoint the new MAC, unticked. A MAC changes only by a
  person's choice.
- **Deleting a host:** `GET /api/v1/hosts/{id}/release` lists what
  derives from the host. Each item offers *detach* (it keeps the host's
  values as its own) and *delete*:
  - records (detach keeps the first address);
  - the host's reservations in a scope (detach keeps them as they are
    now);
  - port forwards (detach keeps the address);
  - NAC endpoints (detach unlinks them).

  The console offers detach first and saves the choices with the delete
  as one change. References that do not derive (rules, groups,
  services) still block, as before.
- **Reassign:** not built. Pointing a derived object at another host is
  an edit of that object.

### 3.8 Consistency checker

- **Checks** (`internal/netcheck/consistency.go`). They are pure; the
  engine gathers the facts. Each has a positive and a negative fixture.

  | Check | Finds | Fix |
  | --- | --- | --- |
  | `dns-unknown-address` | A record answers an address no host or device has. | Delete the record. |
  | `copy-of-host` | A record or reservation copies a host's address or MAC. | Link it to the host. |
  | `lease-host-mismatch` | A host's MAC holds a lease at another address. | |
  | `host-without-device` | No device was seen at a host's addresses or MAC for 30 days, and the host is older than that. | |
  | `hosts-share-address` | Two hosts claim one address. | |
  | `nac-mac-mismatch` | A host's endpoint authorises another MAC. | Give it the host's MAC. |
  | `interface-by-name` | An interface reference still holds a device name (J10). | |
- **Fixes and marks.** A fix carries its write (`netcheck.Action.Write`)
  and applies as one change set. "Mark as intended" writes a
  `check_exception`, as the network device checks do.
  `netcheck.finish` is shared with them.
- **Where it shows:**
  - `GET /api/v1/consistency` (in OpenAPI and the contract).
  - Objects › Consistency, with the shared mismatch component, which
    now runs fix actions.
  - Every five minutes the count of open warnings becomes the subsystem
    "model consistency" in System › Health, degraded while any is open.
- **Not done:**
  - The prompt's "after each commit, debounced" run: the page asks on
    demand, and Health follows within five minutes.
  - The checks run on every member, not only the leader. They are
    read-only, so this is harmless.

### 3.9 Remaining journeys

- **J1, J2 and J4 with the real daemons.** `TestServicesEndToEnd` runs
  in netns with Kea, Unbound and dhclient:
  - The leased client becomes a host. Its record, PTR and reservation
    come from `POST /api/v1/hosts/related` and apply as one change set.
  - DHCP then hands out the reserved address, and `dig` answers the
    name and the PTR.
  - The host moves: the reservation and both records follow.
- **J6:** a host keeps the devices it was made from (`host.devices`,
  device IDs). `hostFor` finds a host by that link before MAC and
  address.
- **J9:**
  - `whoIs(address)` shows the device, host, user, switch port and NAC
    role, with Open and Quarantine. An unknown address offers Identify.
  - The anomaly sheet shows it for each address in its labels or title.
  - The device sheet has Quarantine: the MAC's NAC endpoint is made or
    marked, as the NAC page does.
- **J10:** `TestJourneyJ10RenamedInterfaceIsFollowed` renames an
  interface's device. Kea and Unbound follow it through references by
  ID.
- **The gate:** `internal/integration.TestEveryJourneyHasATest` reads
  the map. Every journey names a test that exists. F2–F5 are listed as
  having no test yet; that list may only shrink.
- **Not yet in netns:**
  - nmap against a test target (J5 is covered by the XML fixtures);
  - FreeRADIUS for J8 and J9 (covered by the evidence and NAC unit
    tests and by the lab run of prompt 13).

### 3.10a Binding history

- **`internal/bindings`:** sources report what they see now, in rounds.
  A binding lasts while its source reports it, and closes when the
  source stops or reports another identity. `Resolve(address, time)`
  joins what held then: exact sources (host, DHCP, identity map, VPN)
  win over the inventory (derived). With nothing bound, the quality is
  unknown.
- **Feeds:** every minute with the evidence feed, from the model's
  hosts, Kea's leases (with the device found at the address), the
  identity map, WireGuard peers' tunnel addresses and the inventory.
- **Storage:** `address_bindings` in the node's SQLite, saved with the
  devices and loaded at start. Kept as long as the rollups (365 days),
  the longest flow data.
- **Not a source yet:** NAT mappings. A flow carries both sides of the
  translation itself (3.10b).

### 3.10b A flow's ends

- **`flows.Attrs.Ends`**, per side (A the client, B the server):
  - device, host and user by ID, the MAC, the switch and port, the NAC
    role;
  - `behind`, the internal address a translation leads to;
  - a name snapshot (the host's, else the device's, else the user);
  - the quality.

  The ends are stored with the flow in the existing `attrs` JSON.
- **Resolution** happens at the flow's start, through the binding
  history (3.10a), with the model's hosts as exact for their own
  addresses. An inbound port forward resolves its server side to the
  host behind it, and keeps the public side in `pre_nat`.
- **External ends** keep what the intelligence sources say (country,
  AS, organisation, threat) in the existing fields. Their end is
  unknown unless a host object names the address.
- **Tests:** F1, NAT both sides, time correctness, completeness (at
  least 95 % of the fixture's internal endpoints resolve; the
  unresolved are listed with the reason), and deletion (the snapshot
  outlives the host).
- **Not yet:**
  - The ends are filled at ingest only. Nothing is "filled later"
    asynchronously.
  - Sessions, logs, alerts and NAC sessions do not carry ends; flows
    are the first observation that does.

### 3.10c DNS names from dnstap

- **Unbound writes dnstap.** With `svcrender.Options.DNSTap`, it sends
  its client responses to `/run/testudo-svc/dnstap.sock`
  (bidirectional Frame Streams). The packaged Unbound is built with
  dnstap; the netns test runs the real one with it.
- **`internal/dnstap`:**
  - It speaks the reader's side of Frame Streams.
  - It decodes the few dnstap protobuf fields it needs by hand, with
    `golang.org/x/net/dns/dnsmessage` for the DNS answer. Q6 assumed
    the dnstap and protobuf modules; none was added.
  - It keeps each client's answers for 60 s.
- **The join:** a flow's `attrs.qname` is the name its client asked
  for, when the answer held the flow's server address.
- **Proof against the real daemons:** the metric
  `testudo_dnstap_answers` counts the answers read, and
  `TestServicesEndToEnd` sees it rise after `dig`.

### 3.10d Flows from switches and routers

- **`ipfix.Collector`** receives IPFIX (RFC 7011) and NetFlow v9 (RFC
  3954) on `node_settings.flow_collector_port`.
  - It keeps templates per exporter and observation domain, and skips
    data whose template has not come yet.
  - It reads addresses, ports, the protocol, counts and times
    (IPFIX's seconds or milliseconds; NetFlow v9's uptime-relative
    times).
  - The tests decode what this package's own exporter sends, in both
    protocols.
- **The engine** moves the collector when the setting changes. Received
  flows go through the same attribution as the node's own (ends,
  quality, country), keep `attrs.observer` (the exporter), and are
  aggregated per flow, bounded at 5000.
- **`GET /api/flows/external`** (view on firewall or interfaces) lists
  them.
- **Not yet:**
  - sFlow (deferred by Q7);
  - opening the port in the firewall (a filter rule must let the
    exporters in, as the setting's help says);
  - naming the exporter from the infra inventory.

### 3.10e Ends in the console

- **Traffic › Flows.** Each end is a pill for the host, device or user
  it resolved to: its kind and quality on hover, the address in mono
  beneath. A host pill opens the host; a device pill opens the device
  sheet.
- **Unknown internal addresses** say "Unknown device · Identify", which
  opens the host form with the address.
- **Filters.** Hidden, filterable columns:
  - `clientis:` and `serveris:` for the names;
  - `device:` and `host_id:` for the IDs;
  - `country:` (also a facet), `asn:`, `qname:` (the name asked for);
  - `observer:` (who saw the flow).
- **Browser test:** `tests/e2e/specs/flow-ends.spec.mjs`. It pauses the
  table, because the engine's own updates replace pushed rows.
- **Not yet:**
  - filters by host group and by the rule that decided (flows do not
    carry the rule yet);
  - ends on sessions, log records, alerts, DNS queries and NAC sessions;
  - a flow detail that lists every relation with its quality (the pill
    titles carry kind and quality).
