# Model annotation report

Status: audit, 2026-11-26. Generated mechanically; no production code was changed.

## Method

A throwaway reflection test (placed in `internal/model` for one run and deleted afterwards) walked every kind returned by
`model.Kinds()`, every exported field of the kind, of the embedded `Meta`, and of every nested struct of the model
package reached through a field, a pointer, a slice or a map. For each field it recorded the struct tags
(`json`, `yaml`, `validate`, `ui`, `secret`, and the target keys `doc`, `ref`, `sensitive`, `perm`, `audit`, `ai`,
`ai_risk`, `unit`, `format`, `readonly`, `generated`, `deprecated`), the parsed `ui` keys, whether the type is
`Ref[T]` / `ObjRef`, and the Go doc comment of the field (read with `go/parser`). A script then scored each field
against the target standard.

Each concern is scored twice:

* **strict**: the tag the target standard names is present (for example `sensitive:"secret"`, `unit:"bytes"`,
  `ref:"role=..."`, `doc:"..."`).
* **partial**: an existing convention carries the same information (for example `secret:"true"` for sensitive,
  `ui:"role=..."` on a `Ref[T]` for ref, `ui:"help=..."` or a Go comment for doc, a unit in the field name or
  label for unit, `widget=readonly` for readonly, a `ref=` key or a `oneof` rule as the options source).

Applicability:

* json, validate, ui.label, ui.group, ui.order, ui.widget, doc, sensitive, perm, audit, ai, ai_risk: every field.
* ui.sources: fields with a choice widget (select, multi-select, ref-picker, match-picker, catalog-picker,
  checkboxes), references, and fields validated with `oneof`.
* ref: `Ref[T]` / `ObjRef` fields, plus string fields that look like pointers (name ends in `_ref`, `_id`, `_by`,
  `group`, `owner`, `device`, and similar; see the flags).
* unit_format: numeric measurements and counts (identifiers, ports, ASNs, marks, table numbers, orders and
  priorities are excluded), strings validated as an address, prefix, duration, URL, MAC or similar, and timestamps.
* readonly / generated: fields shown with `widget=readonly` (generated excludes masked secrets).
* deprecated: inline secret fields listed in `model.MovedSecrets` (ADR 0007).

Flags are heuristics on field names and validation rules; false positives (for example BGP `communities`,
WireGuard public keys, external identifiers such as an OAuth client ID) are filtered by name, and the fields
`TestTagLint` already lists as defining a device name (`byName`) are not flagged as references. Flags are a work
list, not a verdict.

Counts are given over **unique field declarations** (a struct field counted once even when the struct is
embedded or nested in several kinds; this is the editing effort) and over **field occurrences** (every path in
every kind, `Meta` counted 87 times).

## Totals

* Kinds: 87
* Field occurrences: 2190 (of which 1392 are the 16 fields of `Meta` and `OwnerRef`/`Override` in every kind)
* Unique field declarations: 810
* References (`Ref[T]` / `ObjRef`) occurrences: 149; unique: 148

| Concern | applicable (unique) | strict | partial | applicable (occurrences) | strict | partial |
|---|---|---|---|---|---|---|
| json | 810 | 100% | 100% | 2190 | 100% | 100% |
| validate | 810 | 100% | 100% | 2190 | 100% | 100% |
| ui.label | 810 | 100% | 100% | 2190 | 100% | 100% |
| ui.group | 810 | 20% | 20% | 2190 | 47% | 47% |
| ui.order | 810 | 100% | 100% | 2190 | 100% | 100% |
| ui.widget | 810 | 50% | 50% | 2190 | 70% | 70% |
| ui.sources | 237 | 0% | 99% | 239 | 0% | 99% |
| doc | 810 | 0% | 50% | 2190 | 0% | 30% |
| ref | 178 | 0% | 83% | 437 | 0% | 34% |
| sensitive | 810 | 0% | 3% | 2190 | 0% | 1% |
| perm | 810 | 0% | 0% | 2190 | 0% | 0% |
| audit | 810 | 0% | 0% | 2190 | 0% | 0% |
| ai | 810 | 0% | 0% | 2190 | 0% | 0% |
| ai_risk | 810 | 0% | 0% | 2190 | 0% | 0% |
| unit_format | 171 | 0% | 93% | 343 | 0% | 97% |
| readonly | 49 | 0% | 100% | 651 | 0% | 100% |
| generated | 27 | 0% | 0% | 629 | 0% | 0% |
| deprecated | 16 | 0% | 0% | 16 | 0% | 0% |

Kind-level descriptor (`model.KindInfo` today: Kind, Plural, Title, Menu, Scopes):

| Descriptor key | present today as | kinds with it |
|---|---|---|
| name | `KindInfo.Kind` | 87/87 |
| label | `KindInfo.Title` | 87/87 |
| group | `KindInfo.Menu` (a UI location, not a group) | 87/87 |
| doc | Go doc comment on the struct type only; not in KindInfo, ui.json or openapi.json | 87/87 (comment), 0/87 (descriptor) |
| perm | none; the area is derived elsewhere (see authz-inventory.md) | 0/87 |
| ai | none | 0/87 |
| risk | none | 0/87 |

## Flags

* Secret-like fields without `secret:"true"`: 9 unique declarations.
* Personal-like fields (no field carries a personal marking today): 42 unique declarations.
* Numeric measurements or counts without `unit`: 32 unique declarations (20 carry the unit only in the name or label).
* Plain-string references (not `Ref[T]`): 30 unique declarations.
* Inline secrets moved to credentials (ADR 0007) without a deprecated marking: 16.

### Secret-like, not marked

| Field | Kind | Why |
|---|---|---|
| `Alias.URL` | alias | secret-like (context): URL table source; may embed credentials or a token in the query |
| `Credential.ClientID` | credential | secret-like (context): OAuth client identifier; not secret on its own but part of a credential |
| `Credential.Username` | credential | secret-like (context): part of a credential |
| `FenceDevice.Options` | fence_device | secret-like (context): free-form fence-agent options; agents take password= and similar options |
| `IPSRuleSource.URL` | ips_rule_source | secret-like (context): rule feed URL; may embed an oinkcode or token |
| `IntelSource.URL` | intel_source | secret-like (context): feed URL; may embed credentials or a token in the query |
| `Middleware.Settings` | middleware | secret-like (context): free-form key-value middleware settings (headers, auth options); values are neither masked nor checked |
| `NodeSettings.SummaryWebhook` | node_settings | secret-like (context): webhook URLs commonly embed a bearer secret; the help text says to use a credential, nothing enforces it |
| `WirelessController.Username` | wireless_controller | secret-like (context): controller login name; the password is elsewhere |

Fields already marked `secret:"true"` (22, all strings): the 16 moved inline secrets of ADR 0007 (`NodeSettings.SentryDSN`
among them), `WGTunnel.KeyRef`, `WGPeer.PresharedRef`, `Certificate.KeyRef`, `OIDCProvider.ClientSecretRef` (names of
secret-store entries, not values), `APIToken.Hash` and `WallDisplay.Hash`. Name-based matching found no unmarked field
named like a password, secret, PSK, token or private key; the remaining risk is free-form fields and URLs.

### Personal-like, not marked

| Field | Kind | Why |
|---|---|---|
| `APIToken.Owner` | api_token | personal-like, no sensitive:"personal" |
| `AccessGrant.ApprovedBy` | access_grant | personal-like, no sensitive:"personal" |
| `AccessGrant.Reason` | access_grant | personal-like (context): free text a person wrote about their access |
| `AccessResource.Login` | access_resource | personal-like, no sensitive:"personal" |
| `CaptivePortal.SMTPFrom` | captive_portal | personal-like, no sensitive:"personal" |
| `CaptivePortal.SMTPUser` | captive_portal | personal-like, no sensitive:"personal" |
| `Certificate.Email` | certificate | personal-like, no sensitive:"personal" |
| `Credential.SetBy` | credential | personal-like, no sensitive:"personal" |
| `Credential.Username` | credential | personal-like, no sensitive:"personal" |
| `DHCPReservation.Address` | dhcp_scope | personal-like (context): address bound to one device |
| `DHCPReservation.Hostname` | dhcp_scope | personal-like (context): hostname of a device, often a person's name |
| `DHCPReservation.MAC` | dhcp_scope | personal-like, no sensitive:"personal" |
| `FenceDevice.Username` | fence_device | personal-like, no sensitive:"personal" |
| `FilterRule.Owner` | filter_rule | personal-like, no sensitive:"personal" |
| `Host.Addresses` | host | personal-like (context): addresses of one device |
| `Host.MAC` | host | personal-like (context): hardware address of one device |
| `LDAPDirectory.BindDN` | ldap_directory | personal-like, no sensitive:"personal" |
| `Meta.CreatedBy` | credential | personal-like, no sensitive:"personal" |
| `Meta.UpdatedBy` | credential | personal-like, no sensitive:"personal" |
| `NACCondition.CertName` | nac_policy | personal-like (context): certificate subject, often a person |
| `NACEndpoint.CertSerial` | nac_endpoint | personal-like, no sensitive:"personal" |
| `NACEndpoint.MAC` | nac_endpoint | personal-like, no sensitive:"personal" |
| `NACEndpoint.Note` | nac_endpoint | personal-like (context): free text about a device and its owner |
| `NACEndpoint.QuarantineBy` | nac_endpoint | personal-like, no sensitive:"personal" |
| `NACEndpoint.Reason` | nac_endpoint | personal-like (context): free text about a device and its owner |
| `NACEndpoint.RegisteredBy` | nac_endpoint | personal-like, no sensitive:"personal" |
| `NodeSettings.GuacamoleAPIUser` | node_settings | personal-like, no sensitive:"personal" |
| `NodeSettings.SummaryMailFrom` | node_settings | personal-like, no sensitive:"personal" |
| `NodeSettings.SummaryMailTo` | node_settings | personal-like, no sensitive:"personal" |
| `NodeSettings.SummaryMailUser` | node_settings | personal-like, no sensitive:"personal" |
| `PPPoE.Username` | pppoe | personal-like, no sensitive:"personal" |
| `SNMPAgent.Contact` | snmp_agent | personal-like, no sensitive:"personal" |
| `SNMPProfile.Username` | snmp_profile | personal-like, no sensitive:"personal" |
| `SNMPUser.Username` | snmp_user | personal-like, no sensitive:"personal" |
| `User.Email` | user | personal-like, no sensitive:"personal" |
| `User.Groups` | user | personal-like (context): group memberships of a person |
| `User.Subject` | user | personal-like, no sensitive:"personal" |
| `User.Username` | user | personal-like, no sensitive:"personal" |
| `WGPeer.AllowedIPs` | wg_peer | personal-like (context): tunnel address of a person's device |
| `WGPeer.Endpoint` | wg_peer | personal-like (context): public address of a person's device |
| `WallDisplay.PairedBy` | wall_display | personal-like, no sensitive:"personal" |
| `WirelessController.Username` | wireless_controller | personal-like, no sensitive:"personal" |

### Numeric measurements and counts without a unit

| Field | Kind | Class | unit in name or label |
|---|---|---|---|
| `BGPNeighbor.HoldTimeSecond` | bgp_neighbor | measurement | yes |
| `Bond.MIIMon` | bond | measurement | yes |
| `DHCPScope.LeaseSeconds` | dhcp_scope | measurement | yes |
| `DNSRecord.TTL` | dns_record | measurement | yes |
| `DNSResolver.BlockConfidence` | dns_resolver | measurement | no |
| `Fabric.HoldSeconds` | fabric | measurement | yes |
| `Fabric.SwitchMarginMs` | fabric | measurement | yes |
| `HAPair.AdvertMs` | ha_pair | measurement | yes |
| `IPSPolicy.Threads` | ips_policy | count | no |
| `InfraDiscovery.MaxDevices` | infra_discovery | count | no |
| `IntelSource.Confidence` | intel_source | measurement | no |
| `Interface.MTU` | interface | measurement | no |
| `NodeSettings.DNSLatencyMs` | node_settings | measurement | yes |
| `NodeSettings.ExpectedDownMbps` | node_settings | measurement | yes |
| `NodeSettings.ExpectedUpMbps` | node_settings | measurement | yes |
| `NodeSettings.FlowRetransPct` | node_settings | measurement | yes |
| `NodeSettings.IPFIXIntervalSec` | node_settings | measurement | yes |
| `NodeSettings.JitterMs` | node_settings | measurement | yes |
| `NodeSettings.MaxMindRefreshHours` | node_settings | measurement | yes |
| `NodeSettings.PacketLossPct` | node_settings | measurement | yes |
| `NodeSettings.RTTMs` | node_settings | measurement | yes |
| `NodeSettings.RetransmissionsPct` | node_settings | measurement | yes |
| `PPPoE.MTU` | pppoe | measurement | no |
| `RolloutPolicy.MaxFailed` | rollout_policy | count | no |
| `RouterAdvert.MTU` | router_advert | measurement | no |
| `SNMPProfile.Retries` | snmp_profile | count | no |
| `VoucherBatch.Count` | voucher_batch | count | no |
| `VoucherBatch.Devices` | voucher_batch | count | no |
| `WGPeer.Keepalive` | wg_peer | measurement | yes |
| `WGTunnel.MTU` | wg_tunnel | measurement | no |
| `WallDisplay.Rotate` | wall_display | measurement | yes |
| `XDPFilter.SYNRate` | xdp_filter | measurement | yes |

### Plain-string references

| Field | Kind | Note |
|---|---|---|
| `APIToken.Owner` | api_token | user by name |
| `AccessGrant.ApprovedBy` | access_grant | user by name |
| `AccessGrant.Request` | access_grant | request id as string |
| `AccessResource.BrokerRef` | access_resource | broker connection by name |
| `Certificate.DNSProvider` | certificate | DNS provider by name |
| `Certificate.KeyRef` | certificate | secret-store entry by name |
| `CertificateAuthority.Authority` | certificate_authority | CA by name |
| `Credential.SetBy` | credential | names a user by name |
| `Fabric.Colors` | fabric | fabric colour labels (ADR 0008 exception) |
| `FilterRule.Owner` | filter_rule | principal by name |
| `Gateway.Group` | gateway | gateway group by name (ADR 0008 planned a gateway_group kind) |
| `IntelSource.Service` | intel_source | service name |
| `Meta.CreatedBy` | credential | names a user by name |
| `Meta.UpdatedBy` | credential | names a user by name |
| `NACCondition.Template` | nac_policy | certificate template by name |
| `NACEndpoint.QuarantineBy` | nac_endpoint | user by name |
| `NACEndpoint.RegisteredBy` | nac_endpoint | user by name |
| `NACRole.Filter` | nac_role | filter by name |
| `NodeSettings.GuacamoleConnID` | node_settings | Guacamole connection id |
| `OIDCProvider.ClientSecretRef` | oidc_provider | secret-store entry by name |
| `OwnerRef.ID` | credential | untyped UUID; kind in a sibling field |
| `PathPolicy.Prefer` | path_policy | fabric colour label |
| `PolicyRoute.GatewayGroup` | policy_route | gateway group by name |
| `Route.GatewayGroup` | route | gateway group by name |
| `TACACSServer.Service` | tacacs_server | TACACS+ service name (external) |
| `Uplink.Color` | cluster_node | fabric colour label (ADR 0008 exception) |
| `WGPeer.PresharedRef` | wg_peer | secret-store entry by name |
| `WGTunnel.KeyRef` | wg_tunnel | secret-store entry by name |
| `WallDisplay.PairedBy` | wall_display | user by name |
| `WirelessController.Site` | wireless_controller | controller site name (external) |

## Per kind

Abbreviations: json = json, val = validate, lbl = ui.label, grp = ui.group, ord = ui.order, wdg = ui.widget, src = ui.sources, doc = doc, ref = ref, sens = sensitive, perm = perm, aud = audit, ai = ai, risk = ai_risk, unit = unit_format, ro = readonly, gen = generated, dep = deprecated.

No field carries the strict tag of these concerns, so they are left out of the per-field "missing" column to keep it readable: `ui.sources`, `doc`, `ref`, `sensitive`, `perm`, `audit`, `ai`, `ai_risk`, `unit_format`, `readonly`, `generated`, `deprecated`. "present" lists strict matches; a concern met only by an existing convention is
shown with a trailing `~` in "present". Concerns that do not apply to a field are omitted. The JSON file next to this
report lists present, partial and missing per field occurrence without omissions.

### Meta (embedded in every kind; listed once)

| Field | present | missing | flags |
|---|---|---|---|
| `id` | json val lbl grp ord wdg ro~ |  |  |
| `name` | json val lbl ord doc~ | grp wdg |  |
| `description` | json val lbl ord wdg | grp |  |
| `version` | json val lbl grp ord wdg ro~ |  |  |
| `created_at` | json val lbl grp ord wdg unit~ ro~ |  |  |
| `created_by` | json val lbl grp ord wdg ro~ |  | personal-like, no sensitive:"personal"; plain-string reference: names a user by name |
| `updated_at` | json val lbl grp ord wdg unit~ ro~ |  |  |
| `updated_by` | json val lbl grp ord wdg ro~ |  | personal-like, no sensitive:"personal"; plain-string reference: names a user by name |
| `labels` | json val lbl grp ord wdg |  |  |
| `scope` | json val lbl grp ord wdg doc~ |  |  |
| `overrides` | json val lbl grp ord wdg |  |  |
| `overrides[].scope` | json val lbl ord wdg | grp |  |
| `overrides[].values` | json val lbl ord wdg | grp |  |
| `made_with` | json val lbl grp ord wdg doc~ ro~ |  |  |
| `made_with.kind` | json val lbl ord | grp wdg |  |
| `made_with.id` | json val lbl ord | grp wdg | plain-string reference: untyped UUID; kind in a sibling field |

### credential

Go type `Credential`, title "Credential", menu `objects/credentials`, scopes global/site/node. Type comment: yes. Fields (without Meta): 12. Partial coverage: grp 36%, wdg 68%, doc 25%, sens 0%, ref 20%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `type` | json val lbl ord wdg src~ doc~ | grp |  |
| `header` | json val lbl ord doc~ | grp wdg |  |
| `param` | json val lbl ord doc~ | grp wdg |  |
| `username` | json val lbl ord | grp wdg | secret-like (context): part of a credential; personal-like, no sensitive:"personal" |
| `token_url` | json val lbl ord unit~ | grp wdg |  |
| `client_id` | json val lbl ord | grp wdg | secret-like (context): OAuth client identifier; not secret on its own but part of a credential |
| `scopes` | json val lbl ord wdg | grp |  |
| `certificate` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `expires` | json val lbl ord doc~ unit~ | grp wdg |  |
| `value_set` | json val lbl ord wdg ro~ | grp |  |
| `set_at` | json val lbl ord wdg unit~ ro~ | grp |  |
| `set_by` | json val lbl ord wdg ro~ | grp | personal-like, no sensitive:"personal"; plain-string reference: names a user by name |

### data_defaults

Go type `DataDefaults`, title "Default data", menu `system/settings`, scopes global. Type comment: yes. Fields (without Meta): 5. Partial coverage: grp 48%, wdg 71%, doc 29%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `offered` | json val lbl ord wdg doc~ ro~ | grp |  |
| `offered[].name` | json val lbl ord | grp wdg |  |
| `offered[].release` | json val lbl ord | grp wdg |  |
| `offered[].made` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |

### interface

Go type `Interface`, title "Interface", menu `interfaces/assignments`, scopes global/site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 67%, doc 29%, sens 0%, ref 40%, unit 75%.

| Field | present | missing | flags |
|---|---|---|---|
| `device` | json val lbl ord doc~ | grp wdg | listed exception in TestTagLint byName |
| `zone` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `addresses` | json val lbl ord wdg doc~ unit~ | grp |  |
| `dhcp` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `down` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `mtu` | json val lbl ord | grp wdg | numeric measurement without unit |
| `vrf` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |

### bond

Go type `Bond`, title "Bond", menu `interfaces/bonds`, scopes node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 75%, doc 33%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `device` | json val lbl ord doc~ | grp wdg | listed exception in TestTagLint byName |
| `members` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `lacp_rate` | json val lbl ord wdg src~ | grp |  |
| `hash_policy` | json val lbl ord wdg src~ | grp |  |
| `miimon` | json val lbl ord doc~ unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |
| `primary` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |

### bridge

Go type `Bridge`, title "Bridge", menu `interfaces/bridges`, scopes node. Type comment: yes. Fields (without Meta): 5. Partial coverage: grp 48%, wdg 67%, doc 19%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `device` | json val lbl ord doc~ | grp wdg | listed exception in TestTagLint byName |
| `ports` | json val lbl ord wdg src~ ref~ | grp |  |
| `stp` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `vlan_filtering` | json val lbl ord | grp wdg | validate:"-" on an editable field |

### vlan

Go type `VLAN`, title "VLAN", menu `interfaces/vlans`, scopes node. Type comment: yes. Fields (without Meta): 5. Partial coverage: grp 48%, wdg 71%, doc 24%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `device` | json val lbl ord doc~ | grp wdg | listed exception in TestTagLint byName |
| `parent` | json val lbl ord wdg src~ ref~ | grp |  |
| `vid` | json val lbl ord | grp wdg |  |
| `protocol` | json val lbl ord wdg src~ doc~ | grp |  |

### pppoe

Go type `PPPoE`, title "PPPoE link", menu `interfaces/pppoe`, scopes node. Type comment: yes. Fields (without Meta): 11. Partial coverage: grp 37%, wdg 59%, doc 30%, sens 4%, ref 40%, unit 67%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `device` | json val lbl ord doc~ | grp wdg | listed exception in TestTagLint byName |
| `parent` | json val lbl ord wdg src~ ref~ | grp |  |
| `username` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `password` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `service_name` | json val lbl ord doc~ | grp wdg |  |
| `mtu` | json val lbl ord doc~ | grp wdg | numeric measurement without unit |
| `default_route` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `peer_dns` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `ipv6` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |

### dhcpv6_client

Go type `DHCPv6Client`, title "DHCPv6 client", menu `interfaces/dhcpv6`, scopes node. Type comment: yes. Fields (without Meta): 7. Partial coverage: grp 43%, wdg 65%, doc 22%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interface` | json val lbl ord wdg src~ ref~ | grp |  |
| `address` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `prefix_length` | json val lbl ord doc~ | grp wdg |  |
| `delegate` | json val lbl ord | grp wdg |  |
| `delegate[].interface` | json val lbl ord wdg src~ ref~ | grp |  |
| `delegate[].subnet_id` | json val lbl ord doc~ | grp wdg |  |

### ipsec_tunnel

Go type `IPsecTunnel`, title "IPsec tunnel", menu `vpn/ipsec`, scopes node. Type comment: yes. Fields (without Meta): 15. Partial coverage: grp 32%, wdg 65%, doc 52%, sens 3%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `device` | json val lbl ord doc~ | grp wdg | listed exception in TestTagLint byName |
| `interface_id` | json val lbl ord doc~ | grp wdg |  |
| `local_address` | json val lbl ord doc~ unit~ | grp wdg |  |
| `remote_address` | json val lbl ord doc~ | grp wdg |  |
| `local_id` | json val lbl ord doc~ | grp wdg |  |
| `remote_id` | json val lbl ord doc~ | grp wdg |  |
| `credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `psk` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `local_networks` | json val lbl ord wdg doc~ unit~ | grp |  |
| `remote_networks` | json val lbl ord wdg doc~ unit~ | grp |  |
| `ike_proposals` | json val lbl ord wdg doc~ | grp |  |
| `esp_proposals` | json val lbl ord wdg doc~ | grp |  |
| `start_action` | json val lbl ord wdg src~ doc~ | grp |  |
| `dpd_delay` | json val lbl ord doc~ unit~ | grp wdg |  |

### zone

Go type `Zone`, title "Zone", menu `firewall/zones`, scopes global/site/node. Type comment: yes. Fields (without Meta): 3. Partial coverage: grp 53%, wdg 74%, doc 21%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `default_action` | json val lbl ord wdg src~ doc~ | grp |  |
| `intra_zone` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `anti_spoof` | json val lbl ord | grp wdg | validate:"-" on an editable field |

### alias

Go type `Alias`, title "Alias", menu `firewall/aliases`, scopes global/site/node. Type comment: yes. Fields (without Meta): 5. Partial coverage: grp 48%, wdg 76%, doc 29%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `type` | json val lbl ord wdg src~ doc~ | grp |  |
| `entries` | json val lbl ord wdg doc~ | grp |  |
| `members` | json val lbl ord wdg src~ ref~ | grp |  |
| `url` | json val lbl ord unit~ | grp wdg | secret-like (context): URL table source; may embed credentials or a token in the query |
| `refresh` | json val lbl ord doc~ unit~ | grp wdg |  |

### filter_rule

Go type `FilterRule`, title "Filter rule", menu `firewall/rules`, scopes global/site/node. Type comment: yes. Fields (without Meta): 32. Partial coverage: grp 60%, wdg 75%, doc 56%, sens 0%, ref 73%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `sequence` | json val lbl ord doc~ | grp wdg |  |
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `action` | json val lbl ord wdg src~ doc~ | grp |  |
| `from_zones` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `from_interfaces` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `from_addresses` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `from_identities` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `from_locations` | json val lbl grp ord doc~ | wdg |  |
| `from_locations.mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `from_locations.countries` | json val lbl ord wdg doc~ | grp |  |
| `from_locations.regions` | json val lbl ord wdg src~ ref~ | grp |  |
| `from_locations.asns` | json val lbl ord wdg doc~ | grp |  |
| `to_zones` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `to_interfaces` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `to_addresses` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `to_locations` | json val lbl grp ord doc~ | wdg |  |
| `to_locations.mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `to_locations.countries` | json val lbl ord wdg doc~ | grp |  |
| `to_locations.regions` | json val lbl ord wdg src~ ref~ | grp |  |
| `to_locations.asns` | json val lbl ord wdg doc~ | grp |  |
| `protocol` | json val lbl grp ord wdg src~ |  |  |
| `services` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `states` | json val lbl grp ord wdg src~ |  |  |
| `tunnel` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |
| `log` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `rate_limit` | json val lbl grp ord doc~ unit~ | wdg |  |
| `mark` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `ends_at` | json val lbl grp ord wdg doc~ unit~ |  | validate:"-" on an editable field |
| `syn_proxy` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `owner` | json val lbl grp ord wdg ro~ |  | personal-like, no sensitive:"personal"; plain-string reference: principal by name |
| `tags` | json val lbl ord wdg doc~ | grp |  |
| `ticket` | json val lbl ord doc~ | grp wdg |  |

### nat_rule

Go type `NATRule`, title "NAT rule", menu `firewall/nat`, scopes global/site/node. Type comment: yes. Fields (without Meta): 12. Partial coverage: grp 36%, wdg 64%, doc 14%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `sequence` | json val lbl ord | grp wdg |  |
| `type` | json val lbl ord wdg src~ | grp |  |
| `interface` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `zone` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `protocol` | json val lbl ord wdg src~ | grp |  |
| `source_nets` | json val lbl ord wdg unit~ | grp |  |
| `destination` | json val lbl ord unit~ | grp wdg |  |
| `port` | json val lbl ord unit~ | grp wdg |  |
| `translate_to` | json val lbl ord unit~ | grp wdg |  |
| `translate_port` | json val lbl ord unit~ | grp wdg |  |
| `reflection` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |

### gateway

Go type `Gateway`, title "Gateway", menu `routing/gateways`, scopes site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 62%, doc 21%, sens 0%, ref 33%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interface` | json val lbl ord wdg src~ ref~ | grp |  |
| `address` | json val lbl ord unit~ | grp wdg |  |
| `vrf` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `monitor` | json val lbl ord doc~ unit~ | grp wdg |  |
| `group` | json val lbl ord | grp wdg | plain-string reference: gateway group by name (ADR 0008 planned a gateway_group kind) |
| `priority` | json val lbl ord doc~ | grp wdg |  |
| `weight` | json val lbl ord | grp wdg |  |

### route

Go type `Route`, title "Static route", menu `routing/static`, scopes global/site/node. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 68%, doc 18%, sens 0%, ref 33%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `destination` | json val lbl ord unit~ | grp wdg |  |
| `gateway` | json val lbl ord wdg src~ ref~ | grp |  |
| `gateway_group` | json val lbl ord doc~ | grp wdg | plain-string reference: gateway group by name |
| `vrf` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `metric` | json val lbl ord | grp wdg |  |

### bgp_neighbor

Go type `BGPNeighbor`, title "BGP neighbor", menu `routing/bgp`, scopes site/node. Type comment: yes. Fields (without Meta): 15. Partial coverage: grp 32%, wdg 68%, doc 16%, sens 3%, ref 50%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `local_as` | json val lbl ord | grp wdg |  |
| `remote_as` | json val lbl ord | grp wdg |  |
| `address` | json val lbl ord unit~ | grp wdg |  |
| `vrf` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `update_source` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `bfd` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `rr_client` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `prefix_list_in` | json val lbl ord wdg unit~ | grp |  |
| `prefix_list_out` | json val lbl ord wdg unit~ | grp |  |
| `announce` | json val lbl ord wdg doc~ unit~ | grp |  |
| `communities` | json val lbl ord wdg | grp |  |
| `session_credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `session_secret` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of session_credential but not marked deprecated |
| `hold_time_seconds` | json val lbl ord unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |

### ospf_area

Go type `OSPFArea`, title "OSPF area", menu `routing/ospf`, scopes site/node. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 68%, doc 18%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `area` | json val lbl ord doc~ | grp wdg |  |
| `interfaces` | json val lbl ord wdg src~ ref~ | grp |  |
| `vrf` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `stub` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `ipv6` | json val lbl ord | grp wdg | validate:"-" on an editable field |

### vrf

Go type `VRF`, title "VRF", menu `routing/vrfs`, scopes global/site/node. Type comment: yes. Fields (without Meta): 3. Partial coverage: grp 53%, wdg 74%, doc 26%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `table` | json val lbl ord | grp wdg |  |
| `mesh_slot` | json val lbl ord doc~ | grp wdg |  |
| `networks` | json val lbl ord wdg doc~ unit~ | grp |  |

### wg_tunnel

Go type `WGTunnel`, title "WireGuard tunnel", menu `vpn/tunnels`, scopes site/node. Type comment: yes. Fields (without Meta): 12. Partial coverage: grp 36%, wdg 68%, doc 18%, sens 4%, ref 20%, unit 86%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `device` | json val lbl ord | grp wdg | listed exception in TestTagLint byName |
| `mode` | json val lbl ord wdg src~ | grp |  |
| `listen_port` | json val lbl ord | grp wdg |  |
| `addresses` | json val lbl ord wdg unit~ | grp |  |
| `public_key` | json val lbl ord | grp wdg |  |
| `key_ref` | json val lbl ord wdg sens~ ro~ | grp | plain-string reference: secret-store entry by name |
| `zone` | json val lbl ord wdg src~ ref~ | grp |  |
| `mtu` | json val lbl ord | grp wdg | numeric measurement without unit |
| `dns` | json val lbl ord wdg unit~ | grp |  |
| `endpoint` | json val lbl ord doc~ unit~ | grp wdg |  |
| `client_routes` | json val lbl ord wdg doc~ unit~ | grp |  |

### wg_peer

Go type `WGPeer`, title "WireGuard peer", menu `vpn/peers`, scopes global/site/node. Type comment: yes. Fields (without Meta): 11. Partial coverage: grp 44%, wdg 70%, doc 11%, sens 4%, ref 43%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `tunnel` | json val lbl ord wdg src~ ref~ | grp |  |
| `public_key` | json val lbl ord | grp wdg |  |
| `preshared_ref` | json val lbl ord wdg sens~ ro~ | grp | plain-string reference: secret-store entry by name |
| `allowed_ips` | json val lbl ord wdg unit~ | grp | personal-like (context): tunnel address of a person's device |
| `endpoint` | json val lbl ord unit~ | grp wdg | personal-like (context): public address of a person's device |
| `keepalive` | json val lbl ord unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |
| `full_tunnel` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `user` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |
| `groups` | json val lbl grp ord wdg src~ ref~ |  |  |
| `expires_at` | json val lbl ord wdg unit~ | grp | validate:"-" on an editable field |

### user

Go type `User`, title "User", menu `system/users`, scopes global. Type comment: yes. Fields (without Meta): 11. Partial coverage: grp 37%, wdg 78%, doc 22%, sens 0%, ref 50%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `username` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `email` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `source` | json val lbl ord wdg src~ doc~ | grp |  |
| `subject` | json val lbl ord wdg ro~ | grp | personal-like, no sensitive:"personal" |
| `groups` | json val lbl ord wdg src~ ref~ | grp | personal-like (context): group memberships of a person |
| `roles` | json val lbl ord wdg src~ ref~ | grp |  |
| `disabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `remote` | json val lbl ord wdg doc~ ro~ | grp |  |
| `mapped_groups` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `mapped_at` | json val lbl ord wdg unit~ ro~ | grp |  |
| `last_sign_in` | json val lbl ord wdg unit~ ro~ | grp |  |

### group

Go type `Group`, title "Group", menu `system/groups`, scopes global. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 73%, doc 36%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `mappings` | json val lbl ord doc~ | grp wdg |  |
| `mappings[].source` | json val lbl ord wdg src~ doc~ | grp |  |
| `mappings[].value` | json val lbl ord doc~ | grp wdg |  |
| `mappings[].label` | json val lbl ord doc~ | grp wdg |  |
| `member_of` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `roles` | json val lbl ord wdg src~ ref~ | grp |  |

### role

Go type `Role`, title "Role", menu `system/roles`, scopes global. Type comment: yes. Fields (without Meta): 1. Partial coverage: grp 59%, wdg 82%, doc 18%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `permissions` | json val lbl ord wdg | grp |  |

### certificate

Go type `Certificate`, title "Certificate", menu `system/certificates`, scopes global/site/node. Type comment: yes. Fields (without Meta): 11. Partial coverage: grp 37%, wdg 74%, doc 30%, sens 4%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `source` | json val lbl ord wdg src~ doc~ | grp |  |
| `domains` | json val lbl ord wdg | grp |  |
| `challenge` | json val lbl ord wdg src~ | grp |  |
| `email` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `staging` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `acme_directory` | json val lbl ord doc~ unit~ | grp wdg | listed exception in TestTagLint byName |
| `acme_ca` | json val lbl ord wdg doc~ | grp |  |
| `dns_provider` | json val lbl ord doc~ | grp wdg | plain-string reference: DNS provider by name |
| `chain_pem` | json val lbl ord wdg | grp |  |
| `key_ref` | json val lbl ord wdg sens~ ro~ | grp | plain-string reference: secret-store entry by name |
| `not_after` | json val lbl ord wdg unit~ ro~ | grp |  |

### lb_service

Go type `LBService`, title "Load balancer service", menu `loadbalancer/services`, scopes global/site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 75%, doc 21%, sens 0%, ref 50%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `zone` | json val lbl ord wdg src~ ref~ | grp |  |
| `address` | json val lbl ord doc~ unit~ | grp wdg |  |
| `port` | json val lbl ord | grp wdg |  |
| `protocol` | json val lbl ord wdg src~ | grp |  |
| `mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `default_pool` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `vrf` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |

### lb_backend_pool

Go type `LBBackendPool`, title "Backend pool", menu `loadbalancer/pools`, scopes global/site/node. Type comment: yes. Fields (without Meta): 13. Partial coverage: grp 34%, wdg 66%, doc 17%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `algorithm` | json val lbl ord wdg src~ | grp |  |
| `backends` | json val lbl ord wdg | grp |  |
| `backends[].address` | json val lbl ord doc~ unit~ | grp wdg |  |
| `backends[].weight` | json val lbl ord | grp wdg |  |
| `backends[].drain` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `backends[].site` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `health_check` | json val lbl ord wdg | grp |  |
| `health_check.type` | json val lbl ord wdg src~ | grp |  |
| `health_check.path` | json val lbl ord | grp wdg |  |
| `health_check.interval` | json val lbl ord unit~ | grp wdg |  |
| `health_check.timeout` | json val lbl ord unit~ | grp wdg |  |
| `sticky` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `proxy_protocol` | json val lbl ord wdg src~ | grp |  |

### lb_router

Go type `LBRouter`, title "Router", menu `loadbalancer/routers`, scopes global/site/node. Type comment: yes. Fields (without Meta): 11. Partial coverage: grp 52%, wdg 78%, doc 11%, sens 0%, ref 62%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `service` | json val lbl ord wdg src~ ref~ | grp |  |
| `priority` | json val lbl ord | grp wdg |  |
| `hosts` | json val lbl grp ord wdg |  |  |
| `path_prefix` | json val lbl grp ord | wdg |  |
| `sni` | json val lbl grp ord wdg |  |  |
| `tls` | json val lbl ord wdg src~ | grp |  |
| `certificate` | json val lbl ord wdg src~ ref~ | grp |  |
| `pool` | json val lbl ord wdg src~ ref~ | grp |  |
| `middlewares` | json val lbl ord wdg src~ ref~ | grp |  |
| `require_groups` | json val lbl grp ord wdg src~ ref~ |  |  |

### middleware

Go type `Middleware`, title "Middleware", menu `loadbalancer/middlewares`, scopes global/site/node. Type comment: yes. Fields (without Meta): 2. Partial coverage: grp 56%, wdg 83%, doc 17%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `type` | json val lbl ord wdg src~ | grp |  |
| `settings` | json val lbl ord wdg | grp | secret-like (context): free-form key-value middleware settings (headers, auth options); values are neither masked nor checked |

### site

Go type `Site`, title "Site", menu `cluster/sites`, scopes global. Type comment: yes. Fields (without Meta): 7. Partial coverage: grp 43%, wdg 65%, doc 26%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `location` | json val lbl ord | grp wdg |  |
| `voter` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `witness` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `mesh_endpoint` | json val lbl ord unit~ | grp wdg |  |
| `asn` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `networks` | json val lbl ord wdg unit~ | grp |  |
| `hub` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |

### cluster_node

Go type `ClusterNode`, title "Cluster node", menu `cluster/nodes`, scopes global. Type comment: yes. Fields (without Meta): 11. Partial coverage: grp 52%, wdg 59%, doc 33%, sens 0%, ref 20%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `site` | json val lbl ord wdg src~ ref~ | grp |  |
| `hostname` | json val lbl ord | grp wdg |  |
| `address` | json val lbl ord doc~ unit~ | grp wdg |  |
| `router_id` | json val lbl ord doc~ unit~ | grp wdg |  |
| `vrrp_priority` | json val lbl ord | grp wdg |  |
| `sync_address` | json val lbl grp ord doc~ unit~ | wdg |  |
| `mesh_index` | json val lbl grp ord doc~ | wdg |  |
| `mesh_public_key` | json val lbl grp ord wdg ro~ |  |  |
| `uplinks` | json val lbl grp ord wdg |  |  |
| `uplinks[].color` | json val lbl ord doc~ | grp wdg | plain-string reference: fabric colour label (ADR 0008 exception) |
| `uplinks[].endpoint` | json val lbl ord doc~ | grp wdg |  |

### firewall_policy

Go type `FirewallPolicy`, title "Firewall policy", menu `firewall/policy`, scopes global/site/node. Type comment: yes. Fields (without Meta): 14. Partial coverage: grp 77%, wdg 50%, doc 27%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `default_deny` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `allow_established` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `drop_invalid` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `allow_loopback` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `allow_icmp` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `allow_tcp_ports` | json val lbl grp ord wdg doc~ unit~ |  |  |
| `allow_udp_ports` | json val lbl grp ord wdg unit~ |  |  |
| `tcp_established_timeout` | json val lbl grp ord doc~ unit~ | wdg |  |
| `udp_timeout` | json val lbl grp ord doc~ unit~ | wdg |  |
| `syn_flood_guard` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `log_drops` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `log_prefix` | json val lbl grp ord | wdg |  |
| `flow_offload` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `hardware_offload` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |

### access_resource

Go type `AccessResource`, title "Access resource", menu `access/resources`, scopes global/site/node. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 68%, doc 23%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `type` | json val lbl ord wdg src~ | grp |  |
| `target` | json val lbl ord doc~ unit~ | grp wdg |  |
| `protocol` | json val lbl ord wdg src~ | grp |  |
| `ports` | json val lbl ord unit~ | grp wdg |  |
| `login` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `broker_ref` | json val lbl ord doc~ | grp wdg | plain-string reference: broker connection by name |

### policy_route

Go type `PolicyRoute`, title "Policy route", menu `routing/policy`, scopes global/site/node. Type comment: yes. Fields (without Meta): 5. Partial coverage: grp 48%, wdg 67%, doc 24%, sens 0%, ref 20%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `mark` | json val lbl ord doc~ | grp wdg |  |
| `gateway` | json val lbl ord wdg src~ ref~ | grp |  |
| `gateway_group` | json val lbl ord | grp wdg | plain-string reference: gateway group by name |
| `table` | json val lbl ord doc~ | grp wdg |  |

### access_policy

Go type `AccessPolicy`, title "Access policy", menu `access/policies`, scopes global/site/node. Type comment: yes. Fields (without Meta): 7. Partial coverage: grp 43%, wdg 70%, doc 17%, sens 0%, ref 50%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `resource` | json val lbl ord wdg src~ ref~ | grp |  |
| `users` | json val lbl ord wdg src~ ref~ | grp |  |
| `groups` | json val lbl ord wdg src~ ref~ | grp |  |
| `everyone` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `max_duration` | json val lbl ord doc~ unit~ | grp wdg |  |
| `requires_approval` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `requires_mfa` | json val lbl ord | grp wdg | validate:"-" on an editable field |

### oidc_provider

Go type `OIDCProvider`, title "OIDC provider", menu `system/oidc`, scopes global. Type comment: yes. Fields (without Meta): 9. Partial coverage: grp 40%, wdg 64%, doc 40%, sens 4%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `issuer` | json val lbl ord doc~ unit~ | grp wdg |  |
| `client_id` | json val lbl ord | grp wdg |  |
| `client_secret_ref` | json val lbl ord wdg doc~ sens~ ro~ | grp | plain-string reference: secret-store entry by name |
| `redirect_url` | json val lbl ord doc~ unit~ | grp wdg |  |
| `scopes` | json val lbl ord wdg doc~ | grp |  |
| `username_claim` | json val lbl ord doc~ | grp wdg |  |
| `groups_claim` | json val lbl ord doc~ | grp wdg |  |
| `signing_algs` | json val lbl ord wdg src~ doc~ | grp |  |

### ldap_directory

Go type `LDAPDirectory`, title "LDAP directory", menu `system/ldap`, scopes global. Type comment: yes. Fields (without Meta): 13. Partial coverage: grp 34%, wdg 55%, doc 38%, sens 3%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `order` | json val lbl ord doc~ | grp wdg |  |
| `url` | json val lbl ord doc~ unit~ | grp wdg |  |
| `start_tls` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `ca` | json val lbl ord wdg doc~ | grp |  |
| `bind_dn` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `bind_password` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `user_base` | json val lbl ord | grp wdg |  |
| `user_filter` | json val lbl ord doc~ | grp wdg |  |
| `group_attribute` | json val lbl ord doc~ | grp wdg |  |
| `nested_groups` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `group_base` | json val lbl ord doc~ | grp wdg |  |

### radius_server

Go type `RADIUSServer`, title "RADIUS server", menu `system/radius`, scopes global. Type comment: yes. Fields (without Meta): 7. Partial coverage: grp 43%, wdg 74%, doc 30%, sens 4%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `order` | json val lbl ord doc~ | grp wdg |  |
| `servers` | json val lbl ord wdg doc~ unit~ | grp |  |
| `credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `secret` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `nas_identifier` | json val lbl ord | grp wdg |  |
| `group_attribute` | json val lbl ord wdg src~ doc~ | grp |  |

### radius_accounting

Go type `RADIUSAccounting`, title "RADIUS accounting", menu `system/lanid`, scopes global/site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 75%, doc 38%, sens 4%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `listen` | json val lbl ord doc~ unit~ | grp wdg |  |
| `clients` | json val lbl ord wdg doc~ unit~ | grp |  |
| `credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `secret` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `group_attribute` | json val lbl ord wdg src~ doc~ | grp |  |
| `directory` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `session_timeout` | json val lbl ord doc~ unit~ | grp wdg |  |

### ips_policy

Go type `IPSPolicy`, title "Intrusion prevention", menu `firewall/ips`, scopes global/site/node. Type comment: yes. Fields (without Meta): 12. Partial coverage: grp 36%, wdg 75%, doc 46%, sens 0%, ref 40%, unit 75%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `zones` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `fail_closed` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `threads` | json val lbl ord doc~ | grp wdg | numeric count without unit |
| `queue` | json val lbl ord doc~ | grp wdg |  |
| `rule_sources` | json val lbl ord wdg src~ ref~ | grp |  |
| `drop` | json val lbl ord wdg doc~ | grp |  |
| `disable` | json val lbl ord wdg doc~ | grp |  |
| `enable` | json val lbl ord wdg doc~ | grp |  |
| `threat_categories` | json val lbl ord wdg src~ doc~ | grp |  |
| `home_nets` | json val lbl ord wdg doc~ unit~ | grp |  |

### ips_rule_source

Go type `IPSRuleSource`, title "IPS rule source", menu `firewall/ips-rules`, scopes global. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 68%, doc 32%, sens 5%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `url` | json val lbl ord doc~ unit~ | grp wdg | secret-like (context): rule feed URL; may embed an oinkcode or token |
| `token` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `credential` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `refresh` | json val lbl ord doc~ unit~ | grp wdg |  |
| `license` | json val lbl ord | grp wdg |  |

### app_rule

Go type `AppRule`, title "Application rule", menu `firewall/apps`, scopes global/site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 58%, wdg 83%, doc 33%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `action` | json val lbl ord wdg src~ doc~ | grp |  |
| `applications` | json val lbl ord wdg src~ doc~ | grp |  |
| `server_names` | json val lbl ord wdg doc~ | grp |  |
| `source` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `source_nets` | json val lbl grp ord wdg unit~ |  |  |
| `destination` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `destination_nets` | json val lbl grp ord wdg unit~ |  |  |

### rollout_policy

Go type `RolloutPolicy`, title "Rollout policy", menu `cluster/rollout`, scopes global. Type comment: yes. Fields (without Meta): 3. Partial coverage: grp 53%, wdg 79%, doc 32%, sens 0%, ref 40%, unit 67%.

| Field | present | missing | flags |
|---|---|---|---|
| `canary_node` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `canary_site` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `max_failed` | json val lbl ord doc~ | grp wdg | numeric count without unit |

### xdp_filter

Go type `XDPFilter`, title "Early drop", menu `firewall/xdp`, scopes global/site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 79%, doc 42%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interfaces` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `aliases` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `tcp_ports` | json val lbl ord wdg doc~ unit~ | grp |  |
| `udp_ports` | json val lbl ord wdg doc~ unit~ | grp |  |
| `udp_source_ports` | json val lbl ord wdg doc~ unit~ | grp |  |
| `syn_rate` | json val lbl ord doc~ unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |

### intel_source

Go type `IntelSource`, title "Intelligence source", menu `firewall/intel`, scopes global. Type comment: yes. Fields (without Meta): 20. Partial coverage: grp 47%, wdg 58%, doc 53%, sens 3%, ref 20%, unit 80%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `importer` | json val lbl ord wdg src~ doc~ | grp |  |
| `transport` | json val lbl ord wdg src~ doc~ | grp |  |
| `url` | json val lbl ord doc~ unit~ | grp wdg | secret-like (context): feed URL; may embed credentials or a token in the query |
| `entries` | json val lbl ord wdg doc~ | grp |  |
| `token` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `credential` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `refresh` | json val lbl ord doc~ unit~ | grp wdg |  |
| `category` | json val lbl ord wdg src~ doc~ | grp |  |
| `service` | json val lbl ord doc~ | grp wdg | plain-string reference: service name |
| `confidence` | json val lbl ord doc~ | grp wdg | numeric measurement without unit |
| `priority` | json val lbl ord doc~ | grp wdg |  |
| `license` | json val lbl ord doc~ | grp wdg |  |
| `value_type` | json val lbl grp ord wdg src~ doc~ |  |  |
| `value_column` | json val lbl grp ord doc~ | wdg |  |
| `category_column` | json val lbl grp ord | wdg |  |
| `tags_column` | json val lbl grp ord | wdg |  |
| `delimiter` | json val lbl grp ord wdg src~ doc~ |  |  |
| `skip_header` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `json_path` | json val lbl grp ord doc~ | wdg |  |

### tacacs_server

Go type `TACACSServer`, title "TACACS+ server", menu `system/tacacs`, scopes global. Type comment: yes. Fields (without Meta): 10. Partial coverage: grp 50%, wdg 69%, doc 42%, sens 4%, ref 33%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `order` | json val lbl ord doc~ | grp wdg |  |
| `servers` | json val lbl ord wdg doc~ unit~ | grp |  |
| `credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `secret` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `service` | json val lbl ord doc~ | grp wdg | plain-string reference: TACACS+ service name (external) |
| `group_attribute` | json val lbl ord doc~ | grp wdg |  |
| `tls` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `server_ca` | json val lbl grp ord wdg doc~ |  |  |
| `certificate` | json val lbl grp ord wdg src~ doc~ ref~ |  | validate:"-" on an editable field |

### saml_provider

Go type `SAMLProvider`, title "SAML identity provider", menu `system/saml`, scopes global. Type comment: yes. Fields (without Meta): 9. Partial coverage: grp 40%, wdg 64%, doc 44%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `console_url` | json val lbl ord doc~ unit~ | grp wdg |  |
| `entity_id` | json val lbl ord doc~ | grp wdg |  |
| `idp_metadata` | json val lbl ord wdg doc~ | grp |  |
| `idp_metadata_url` | json val lbl ord doc~ unit~ | grp wdg |  |
| `idp_metadata_signer` | json val lbl ord wdg doc~ | grp |  |
| `username_attribute` | json val lbl ord doc~ | grp wdg |  |
| `groups_attribute` | json val lbl ord doc~ | grp wdg |  |
| `certificate` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |

### api_token

Go type `APIToken`, title "API token", menu `system/tokens`, scopes global. Type comment: yes. Fields (without Meta): 5. Partial coverage: grp 48%, wdg 76%, doc 14%, sens 5%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `owner` | json val lbl ord wdg ro~ | grp | personal-like, no sensitive:"personal"; plain-string reference: user by name |
| `permissions` | json val lbl ord wdg | grp |  |
| `hash` | json val lbl ord wdg sens~ ro~ | grp |  |
| `expires_at` | json val lbl ord unit~ | grp wdg | validate:"-" on an editable field |
| `disabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |

### wall_display

Go type `WallDisplay`, title "Wall display", menu `system/walls`, scopes global. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 77%, doc 32%, sens 5%, ref 20%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `site` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `overviews` | json val lbl ord wdg src~ doc~ | grp |  |
| `rotate_seconds` | json val lbl ord doc~ unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |
| `hash` | json val lbl ord wdg sens~ ro~ | grp |  |
| `paired_by` | json val lbl ord wdg ro~ | grp | personal-like, no sensitive:"personal"; plain-string reference: user by name |
| `disabled` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |

### fabric

Go type `Fabric`, title "Fabric", menu `cluster/fabric`, scopes global. Type comment: yes. Fields (without Meta): 10. Partial coverage: grp 38%, wdg 62%, doc 38%, sens 0%, ref 20%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `topology` | json val lbl ord wdg src~ | grp |  |
| `pool` | json val lbl ord doc~ unit~ | grp wdg | listed exception in TestTagLint byName |
| `port_base` | json val lbl ord doc~ | grp wdg |  |
| `asn` | json val lbl ord doc~ | grp wdg |  |
| `colors` | json val lbl ord wdg doc~ | grp | plain-string reference: fabric colour labels (ADR 0008 exception) |
| `zone` | json val lbl ord wdg src~ ref~ | grp |  |
| `bfd` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `switch_margin_ms` | json val lbl ord doc~ unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |
| `hold_seconds` | json val lbl ord doc~ unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |

### path_policy

Go type `PathPolicy`, title "Path policy", menu `routing/paths`, scopes global/site/node. Type comment: yes. Fields (without Meta): 4. Partial coverage: grp 50%, wdg 65%, doc 30%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `mark` | json val lbl ord doc~ | grp wdg |  |
| `prefer` | json val lbl ord doc~ | grp wdg | plain-string reference: fabric colour label |
| `table` | json val lbl ord doc~ | grp wdg |  |

### ha_pair

Go type `HAPair`, title "HA pair", menu `cluster/ha`, scopes site. Type comment: yes. Fields (without Meta): 12. Partial coverage: grp 46%, wdg 68%, doc 39%, sens 0%, ref 50%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `nodes` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `instances` | json val lbl ord wdg | grp |  |
| `instances[].interface` | json val lbl ord wdg src~ ref~ | grp |  |
| `instances[].vrid` | json val lbl ord doc~ | grp wdg |  |
| `instances[].virtual_ips` | json val lbl ord wdg doc~ unit~ | grp |  |
| `sync_interface` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `advert_ms` | json val lbl ord doc~ unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |
| `preempt` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `witnesses` | json val lbl grp ord wdg doc~ unit~ |  |  |
| `fence_on_cluster` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `stonith` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |

### fence_device

Go type `FenceDevice`, title "Fence device", menu `cluster/fence`, scopes global. Type comment: yes. Fields (without Meta): 13. Partial coverage: grp 34%, wdg 69%, doc 45%, sens 3%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `node` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `type` | json val lbl ord wdg src~ doc~ | grp |  |
| `address` | json val lbl ord doc~ | grp wdg |  |
| `username` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `password` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of credential but not marked deprecated |
| `system` | json val lbl ord doc~ | grp wdg |  |
| `ca` | json val lbl ord wdg doc~ | grp |  |
| `insecure` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `agent` | json val lbl ord doc~ | grp wdg |  |
| `options` | json val lbl ord wdg doc~ | grp | secret-like (context): free-form fence-agent options; agents take password= and similar options |
| `action` | json val lbl ord wdg src~ doc~ | grp |  |

### captive_portal

Go type `CaptivePortal`, title "Captive portal", menu `access/portals`, scopes global/site/node. Type comment: yes. Fields (without Meta): 16. Partial coverage: grp 53%, wdg 69%, doc 44%, sens 3%, ref 57%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `zones` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `methods` | json val lbl ord wdg src~ doc~ | grp |  |
| `port` | json val lbl ord doc~ | grp wdg |  |
| `title` | json val lbl ord | grp wdg |  |
| `terms` | json val lbl ord wdg doc~ | grp |  |
| `remediation` | json val lbl ord wdg doc~ | grp |  |
| `duration` | json val lbl ord doc~ unit~ | grp wdg |  |
| `garden` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `directory_groups` | json val lbl grp ord wdg src~ doc~ ref~ |  |  |
| `register_domains` | json val lbl grp ord wdg doc~ |  |  |
| `smtp_server` | json val lbl grp ord doc~ unit~ | wdg |  |
| `smtp_user` | json val lbl grp ord | wdg | personal-like, no sensitive:"personal" |
| `smtp_credential` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |
| `smtp_password` | json val lbl grp ord wdg doc~ sens~ ro~ |  | moved secret, deprecated in favour of smtp_credential but not marked deprecated |
| `smtp_from` | json val lbl grp ord | wdg | personal-like, no sensitive:"personal" |

### voucher_batch

Go type `VoucherBatch`, title "Guest vouchers", menu `access/vouchers`, scopes global. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 64%, doc 27%, sens 0%, ref 25%, unit 67%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `portal` | json val lbl ord wdg src~ ref~ | grp |  |
| `count` | json val lbl ord | grp wdg | numeric count without unit |
| `duration` | json val lbl ord doc~ unit~ | grp wdg |  |
| `devices` | json val lbl ord doc~ | grp wdg | numeric count without unit |
| `valid_until` | json val lbl ord doc~ unit~ | grp wdg |  |

### dhcp_scope

Go type `DHCPScope`, title "DHCP scope", menu `services/dhcp`, scopes site/node. Type comment: yes. Fields (without Meta): 15. Partial coverage: grp 32%, wdg 58%, doc 32%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interface` | json val lbl ord wdg src~ ref~ | grp |  |
| `subnet` | json val lbl ord doc~ unit~ | grp wdg |  |
| `pools` | json val lbl ord wdg doc~ unit~ | grp | listed exception in TestTagLint byName |
| `router` | json val lbl ord doc~ unit~ | grp wdg |  |
| `dns_servers` | json val lbl ord wdg doc~ unit~ | grp |  |
| `domain` | json val lbl ord doc~ | grp wdg |  |
| `ntp_servers` | json val lbl ord wdg doc~ unit~ | grp |  |
| `lease_seconds` | json val lbl ord doc~ unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |
| `reservations` | json val lbl ord wdg | grp |  |
| `reservations[].mac` | json val lbl ord unit~ | grp wdg | personal-like, no sensitive:"personal" |
| `reservations[].duid` | json val lbl ord unit~ | grp wdg |  |
| `reservations[].address` | json val lbl ord unit~ | grp wdg | personal-like (context): address bound to one device |
| `reservations[].hostname` | json val lbl ord | grp wdg | personal-like (context): hostname of a device, often a person's name |
| `register_dns` | json val lbl ord | grp wdg | validate:"-" on an editable field |

### router_advert

Go type `RouterAdvert`, title "Router advertisement", menu `services/ra`, scopes site/node. Type comment: yes. Fields (without Meta): 7. Partial coverage: grp 43%, wdg 78%, doc 26%, sens 0%, ref 25%, unit 80%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interface` | json val lbl ord wdg src~ ref~ | grp |  |
| `mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `prefixes` | json val lbl ord wdg doc~ unit~ | grp |  |
| `dns` | json val lbl ord wdg doc~ unit~ | grp |  |
| `domains` | json val lbl ord wdg | grp |  |
| `mtu` | json val lbl ord | grp wdg | numeric measurement without unit |

### dns_resolver

Go type `DNSResolver`, title "DNS resolver", menu `services/dns`, scopes global/site/node. Type comment: yes. Fields (without Meta): 15. Partial coverage: grp 45%, wdg 71%, doc 39%, sens 0%, ref 25%, unit 75%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interfaces` | json val lbl ord wdg src~ ref~ | grp |  |
| `mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `upstreams` | json val lbl ord wdg doc~ | grp |  |
| `tls` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `dnssec` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `local_domain` | json val lbl ord doc~ | grp wdg |  |
| `domain_forwards` | json val lbl ord wdg | grp |  |
| `domain_forwards[].domain` | json val lbl ord | grp wdg |  |
| `domain_forwards[].servers` | json val lbl ord wdg | grp |  |
| `allow_from` | json val lbl ord wdg doc~ unit~ | grp |  |
| `block_categories` | json val lbl grp ord wdg src~ doc~ |  |  |
| `block_confidence` | json val lbl grp ord doc~ | wdg | numeric measurement without unit |
| `block_answer` | json val lbl grp ord wdg src~ doc~ |  |  |
| `allow_domains` | json val lbl grp ord wdg doc~ |  |  |

### dns_record

Go type `DNSRecord`, title "DNS record", menu `services/dns-records`, scopes global/site/node. Type comment: yes. Fields (without Meta): 4. Partial coverage: grp 50%, wdg 70%, doc 25%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `host` | json val lbl ord doc~ | grp wdg |  |
| `type` | json val lbl ord wdg src~ | grp |  |
| `value` | json val lbl ord | grp wdg |  |
| `ttl` | json val lbl ord doc~ unit~ | grp wdg | numeric measurement without unit (unit only in name/label) |

### ntp_service

Go type `NTPService`, title "NTP service", menu `services/ntp`, scopes global/site/node. Type comment: yes. Fields (without Meta): 7. Partial coverage: grp 43%, wdg 74%, doc 35%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interfaces` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `servers` | json val lbl ord wdg doc~ unit~ | grp |  |
| `pools` | json val lbl ord wdg doc~ | grp | listed exception in TestTagLint byName |
| `nts` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `allow_from` | json val lbl ord wdg doc~ unit~ | grp |  |
| `serve_only` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |

### dhcp_relay

Go type `DHCPRelay`, title "DHCP relay", menu `services/dhcp-relay`, scopes global/site/node. Type comment: yes. Fields (without Meta): 3. Partial coverage: grp 53%, wdg 79%, doc 21%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interfaces` | json val lbl ord wdg src~ ref~ | grp |  |
| `servers` | json val lbl ord wdg doc~ unit~ | grp |  |

### snmp_user

Go type `SNMPUser`, title "SNMP user", menu `services/snmp-users`, scopes global/site/node. Type comment: yes. Fields (without Meta): 5. Partial coverage: grp 48%, wdg 81%, doc 24%, sens 10%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `username` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `auth_credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `auth_password` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of auth_credential but not marked deprecated |
| `priv_credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `priv_password` | json val lbl ord wdg doc~ sens~ ro~ | grp | moved secret, deprecated in favour of priv_credential but not marked deprecated |

### snmp_agent

Go type `SNMPAgent`, title "SNMP agent", menu `services/snmp`, scopes global/site/node. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 73%, doc 18%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `interfaces` | json val lbl ord wdg src~ ref~ | grp |  |
| `allow_from` | json val lbl ord wdg doc~ unit~ | grp |  |
| `users` | json val lbl ord wdg src~ ref~ | grp |  |
| `location` | json val lbl ord | grp wdg |  |
| `contact` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |

### access_grant

Go type `AccessGrant`, title "Access grant", menu `access/grants`, scopes global/site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 83%, doc 17%, sens 0%, ref 38%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `resource` | json val lbl ord wdg src~ ref~ | grp |  |
| `user` | json val lbl ord wdg src~ ref~ | grp |  |
| `ends` | json val lbl ord wdg unit~ | grp |  |
| `policy` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `reason` | json val lbl ord | grp wdg | personal-like (context): free text a person wrote about their access |
| `approved_by` | json val lbl ord wdg ro~ | grp | personal-like, no sensitive:"personal"; plain-string reference: user by name |
| `break_glass` | json val lbl ord wdg ro~ | grp |  |
| `request` | json val lbl ord wdg doc~ ro~ | grp | plain-string reference: request id as string |

### node_settings

Go type `NodeSettings`, title "Node settings", menu `system/settings`, scopes global/site/node. Type comment: yes. Fields (without Meta): 55. Partial coverage: grp 92%, wdg 46%, doc 30%, sens 4%, ref 60%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `packet_loss_pct` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `dns_latency_ms` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `jitter_ms` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `rtt_ms` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `retransmissions_pct` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `flow_retrans_pct` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `incident_cooldown` | json val lbl grp ord doc~ unit~ | wdg |  |
| `expected_down_mbps` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `expected_up_mbps` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `ipfix_enabled` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `ipfix_endpoint` | json val lbl grp ord unit~ | wdg |  |
| `ipfix_interval_sec` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `ipfix_domain_id` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `ipfix_protocol` | json val lbl grp ord wdg src~ doc~ |  |  |
| `ebpf_enabled` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `sentry_credential` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |
| `sentry_dsn` | json val lbl grp ord wdg doc~ sens~ ro~ |  | moved secret, deprecated in favour of sentry_credential but not marked deprecated |
| `guacamole_url` | json val lbl grp ord unit~ | wdg |  |
| `guacamole_conn_id` | json val lbl grp ord | wdg | plain-string reference: Guacamole connection id |
| `guacamole_template` | json val lbl grp ord | wdg |  |
| `guacamole_api_user` | json val lbl grp ord | wdg | personal-like, no sensitive:"personal" |
| `guacamole_credential` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |
| `guacamole_api_password` | json val lbl grp ord wdg doc~ sens~ ro~ |  | moved secret, deprecated in favour of guacamole_credential but not marked deprecated |
| `guacamole_recording_path` | json val lbl grp ord | wdg |  |
| `guacamole_typescript_path` | json val lbl grp ord | wdg |  |
| `maxmind_enabled` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `maxmind_db_dir` | json val lbl grp ord | wdg |  |
| `maxmind_account_id` | json val lbl grp ord | wdg |  |
| `maxmind_credential` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |
| `maxmind_license_key` | json val lbl grp ord wdg doc~ sens~ ro~ |  | moved secret, deprecated in favour of maxmind_credential but not marked deprecated |
| `maxmind_editions` | json val lbl grp ord doc~ | wdg |  |
| `maxmind_auto_update` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `maxmind_refresh_hours` | json val lbl grp ord unit~ | wdg | numeric measurement without unit (unit only in name/label) |
| `dns_mode` | json val lbl grp ord wdg src~ doc~ |  |  |
| `dns_servers` | json val lbl grp ord wdg doc~ |  |  |
| `search_domains` | json val lbl grp ord wdg |  |  |
| `ntp_mode` | json val lbl grp ord wdg src~ doc~ |  |  |
| `ntp_servers` | json val lbl grp ord wdg doc~ |  |  |
| `time_zone` | json val lbl grp ord doc~ | wdg | listed exception in TestTagLint byName |
| `dhcp_default_dns` | json val lbl grp ord wdg src~ doc~ |  |  |
| `dhcp_default_dns_servers` | json val lbl grp ord wdg unit~ |  |  |
| `dhcp_default_ntp` | json val lbl grp ord wdg src~ |  |  |
| `dhcp_default_domain` | json val lbl grp ord | wdg |  |
| `dhcp_default_lease` | json val lbl grp ord doc~ unit~ | wdg |  |
| `login_notice` | json val lbl grp ord wdg doc~ |  |  |
| `login_hide_identity` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `scan_snmp_community` | json val lbl grp ord wdg src~ doc~ ref~ |  | validate:"-" on an editable field |
| `summary_at` | json val lbl grp ord doc~ unit~ | wdg |  |
| `summary_mail_to` | json val lbl grp ord wdg |  | personal-like, no sensitive:"personal" |
| `summary_mail_server` | json val lbl grp ord doc~ unit~ | wdg |  |
| `summary_mail_user` | json val lbl grp ord | wdg | personal-like, no sensitive:"personal" |
| `summary_mail_credential` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |
| `summary_mail_from` | json val lbl grp ord | wdg | personal-like, no sensitive:"personal" |
| `summary_webhook` | json val lbl grp ord doc~ unit~ | wdg | secret-like (context): webhook URLs commonly embed a bearer secret; the help text says to use a credential, nothing enforces it |
| `summary_webhook_credential` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |

### log_export

Go type `LogExport`, title "Log export", menu `system/log-export`, scopes global/site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 75%, doc 33%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `address` | json val lbl ord doc~ unit~ | grp wdg |  |
| `transport` | json val lbl ord wdg src~ | grp |  |
| `format` | json val lbl ord wdg src~ doc~ | grp |  |
| `categories` | json val lbl ord wdg src~ | grp |  |
| `facility` | json val lbl ord wdg src~ doc~ | grp |  |
| `ca` | json val lbl ord wdg doc~ | grp |  |
| `server_name` | json val lbl ord doc~ | grp wdg |  |

### geo_region

Go type `GeoRegion`, title "Region", menu `firewall/aliases`, scopes global. Type comment: yes. Fields (without Meta): 2. Partial coverage: grp 56%, wdg 83%, doc 28%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `countries` | json val lbl ord wdg doc~ | grp |  |
| `built_in` | json val lbl ord wdg doc~ ro~ | grp |  |

### device_class

Go type `DeviceClass`, title "Device class", menu `discovery/device-classes`, scopes global. Type comment: yes. Fields (without Meta): 3. Partial coverage: grp 53%, wdg 74%, doc 26%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `match` | json val lbl ord doc~ | grp wdg |  |
| `class` | json val lbl ord wdg src~ | grp |  |
| `display_name` | json val lbl ord doc~ | grp wdg |  |

### snmp_profile

Go type `SNMPProfile`, title "SNMP profile", menu `discovery/snmp-profiles`, scopes global. Type comment: yes. Fields (without Meta): 12. Partial coverage: grp 36%, wdg 71%, doc 36%, sens 0%, ref 50%, unit 75%.

| Field | present | missing | flags |
|---|---|---|---|
| `version` | json val lbl ord wdg src~ doc~ | grp |  |
| `username` | json val lbl ord | grp wdg | personal-like, no sensitive:"personal" |
| `security_level` | json val lbl ord wdg src~ doc~ | grp |  |
| `auth_protocol` | json val lbl ord wdg src~ doc~ | grp |  |
| `auth_credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `priv_protocol` | json val lbl ord wdg src~ doc~ | grp |  |
| `priv_credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `context` | json val lbl ord | grp wdg |  |
| `community_credential` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `port` | json val lbl ord doc~ | grp wdg |  |
| `timeout` | json val lbl ord doc~ unit~ | grp wdg |  |
| `retries` | json val lbl ord doc~ | grp wdg | numeric count without unit |

### infra_discovery

Go type `InfraDiscovery`, title "Infrastructure discovery", menu `discovery/infrastructure`, scopes global/site/node. Type comment: yes. Fields (without Meta): 9. Partial coverage: grp 40%, wdg 64%, doc 44%, sens 0%, ref 25%, unit 83%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `seeds` | json val lbl ord wdg doc~ unit~ | grp |  |
| `networks` | json val lbl ord wdg doc~ unit~ | grp |  |
| `profiles` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `every` | json val lbl ord doc~ unit~ | grp wdg |  |
| `follow_neighbors` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `max_devices` | json val lbl ord doc~ | grp wdg | numeric count without unit |
| `allow_v2c` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `check_public` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |

### network_device

Go type `NetworkDevice`, title "Network device", menu `discovery/network-devices`, scopes global. Type comment: yes. Fields (without Meta): 11. Partial coverage: grp 44%, wdg 63%, doc 44%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `match` | json val lbl ord doc~ | grp wdg |  |
| `address` | json val lbl ord unit~ | grp wdg |  |
| `site` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `profile` | json val lbl ord wdg src~ ref~ | grp |  |
| `allow_v2c` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `role` | json val lbl ord wdg src~ doc~ | grp |  |
| `building` | json val lbl ord doc~ | grp wdg |  |
| `floor` | json val lbl ord doc~ | grp wdg |  |
| `adapter` | json val lbl ord wdg src~ doc~ | grp |  |
| `state_every` | json val lbl grp ord doc~ unit~ | wdg |  |
| `config_every` | json val lbl grp ord doc~ unit~ | wdg |  |

### check_exception

Go type `CheckException`, title "Intended finding", menu `discovery/check-exceptions`, scopes global. Type comment: yes. Fields (without Meta): 4. Partial coverage: grp 50%, wdg 80%, doc 25%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `check` | json val lbl ord wdg src~ | grp |  |
| `subject` | json val lbl ord doc~ | grp wdg |  |
| `reason` | json val lbl ord wdg | grp |  |
| `until` | json val lbl ord wdg doc~ unit~ | grp | validate:"-" on an editable field |

### firmware_baseline

Go type `FirmwareBaseline`, title "Firmware baseline", menu `discovery/firmware`, scopes global. Type comment: yes. Fields (without Meta): 4. Partial coverage: grp 50%, wdg 65%, doc 35%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `vendor` | json val lbl ord doc~ | grp wdg |  |
| `models` | json val lbl ord doc~ | grp wdg |  |
| `minimum_version` | json val lbl ord doc~ | grp wdg |  |
| `end_of_support` | json val lbl ord doc~ unit~ | grp wdg |  |

### wireless_controller

Go type `WirelessController`, title "Wireless controller", menu `discovery/wireless-controllers`, scopes global/site/node. Type comment: yes. Fields (without Meta): 8. Partial coverage: grp 42%, wdg 62%, doc 38%, sens 0%, ref 20%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `type` | json val lbl ord wdg src~ doc~ | grp |  |
| `url` | json val lbl ord doc~ unit~ | grp wdg |  |
| `site` | json val lbl ord doc~ | grp wdg | plain-string reference: controller site name (external) |
| `username` | json val lbl ord doc~ | grp wdg | secret-like (context): controller login name; the password is elsewhere; personal-like, no sensitive:"personal" |
| `password_credential` | json val lbl ord wdg src~ ref~ | grp |  |
| `tls_fingerprint` | json val lbl ord doc~ | grp wdg |  |
| `every` | json val lbl ord doc~ unit~ | grp wdg |  |

### radius_client

Go type `RADIUSClient`, title "RADIUS client", menu `nac/clients`, scopes global/site/node. Type comment: yes. Fields (without Meta): 13. Partial coverage: grp 59%, wdg 66%, doc 48%, sens 0%, ref 50%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `device` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `addresses` | json val lbl ord wdg doc~ unit~ | grp |  |
| `secret` | json val lbl ord wdg src~ ref~ | grp |  |
| `vendor` | json val lbl ord wdg src~ doc~ | grp |  |
| `accounting_only` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `group_attribute` | json val lbl grp ord wdg src~ doc~ |  |  |
| `directory` | json val lbl grp ord wdg src~ doc~ ref~ |  | validate:"-" on an editable field |
| `session_timeout` | json val lbl grp ord doc~ unit~ | wdg |  |
| `accounting_port` | json val lbl grp ord doc~ | wdg |  |
| `coa` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `coa_port` | json val lbl grp ord doc~ | wdg |  |
| `radsec` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |

### nac_scope

Go type `NACScope`, title "Network access scope", menu `nac/scopes`, scopes global/site/node. Type comment: yes. Fields (without Meta): 10. Partial coverage: grp 38%, wdg 77%, doc 31%, sens 0%, ref 57%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `applies` | json val lbl ord wdg src~ doc~ | grp |  |
| `mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `zone` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `ssid` | json val lbl ord | grp wdg |  |
| `client` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `ports` | json val lbl ord doc~ | grp wdg |  |
| `site` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `default_role` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `monitor_until` | json val lbl ord wdg doc~ unit~ | grp | validate:"-" on an editable field |
| `note` | json val lbl ord | grp wdg |  |

### nac_settings

Go type `NACSettings`, title "Network access settings", menu `nac/settings`, scopes global/site. Type comment: yes. Fields (without Meta): 12. Partial coverage: grp 61%, wdg 64%, doc 46%, sens 0%, ref 40%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `eap_tls` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `mab` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `peap` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `ttls` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `server_certificate` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |
| `trusted_cas` | json val lbl grp ord wdg src~ ref~ |  |  |
| `tls_min_version` | json val lbl grp ord wdg src~ doc~ |  |  |
| `reauthenticate` | json val lbl ord doc~ unit~ | grp wdg |  |
| `fail_mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `default_mode` | json val lbl ord wdg src~ doc~ | grp |  |
| `stale_groups` | json val lbl ord doc~ unit~ | grp wdg |  |

### nac_role

Go type `NACRole`, title "Access role", menu `nac/roles`, scopes global. Type comment: yes. Fields (without Meta): 10. Partial coverage: grp 38%, wdg 69%, doc 38%, sens 0%, ref 43%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `zone` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `vlans` | json val lbl ord wdg doc~ | grp |  |
| `vlans[].site` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `vlans[].client` | json val lbl ord wdg src~ doc~ ref~ | grp | validate:"-" on an editable field |
| `vlans[].vid` | json val lbl ord | grp wdg |  |
| `session_timeout` | json val lbl ord doc~ unit~ | grp wdg |  |
| `idle_timeout` | json val lbl ord unit~ | grp wdg |  |
| `filter` | json val lbl ord doc~ | grp wdg | plain-string reference: filter by name |
| `identity` | json val lbl ord doc~ | grp wdg | validate:"-" on an editable field |
| `builtin` | json val lbl ord wdg src~ doc~ ro~ | grp |  |

### nac_policy

Go type `NACPolicy`, title "Network access policy", menu `nac/policies`, scopes global/site/node. Type comment: yes. Fields (without Meta): 20. Partial coverage: grp 28%, wdg 75%, doc 19%, sens 0%, ref 67%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `sequence` | json val lbl ord | grp wdg |  |
| `when` | json val lbl ord wdg | grp | validate:"-" on an editable field |
| `when.methods` | json val lbl ord wdg src~ | grp |  |
| `when.users` | json val lbl ord wdg src~ ref~ | grp |  |
| `when.groups` | json val lbl ord wdg src~ ref~ | grp |  |
| `when.issuers` | json val lbl ord wdg src~ ref~ | grp |  |
| `when.cert_name` | json val lbl ord doc~ | grp wdg | personal-like (context): certificate subject, often a person |
| `when.cert_template` | json val lbl ord doc~ | grp wdg | plain-string reference: certificate template by name |
| `when.hosts` | json val lbl ord wdg src~ ref~ | grp |  |
| `when.device_kinds` | json val lbl ord wdg src~ ref~ | grp |  |
| `when.ouis` | json val lbl ord wdg doc~ | grp |  |
| `when.endpoint_state` | json val lbl ord wdg src~ | grp |  |
| `when.clients` | json val lbl ord wdg src~ ref~ | grp |  |
| `when.ports` | json val lbl ord | grp wdg |  |
| `when.ssids` | json val lbl ord wdg | grp |  |
| `when.sites` | json val lbl ord wdg src~ ref~ | grp |  |
| `when.schedule` | json val lbl ord doc~ | grp wdg |  |
| `result` | json val lbl ord wdg src~ | grp |  |
| `role` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |

### nac_endpoint

Go type `NACEndpoint`, title "Endpoint", menu `nac/endpoints`, scopes global. Type comment: yes. Fields (without Meta): 14. Partial coverage: grp 63%, wdg 67%, doc 30%, sens 0%, ref 44%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `mac` | json val lbl ord unit~ | grp wdg | personal-like, no sensitive:"personal" |
| `owner` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `host` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `device_kind` | json val lbl ord wdg src~ ref~ | grp | validate:"-" on an editable field |
| `registered_by` | json val lbl grp ord doc~ | wdg | personal-like, no sensitive:"personal"; plain-string reference: user by name |
| `registered_at` | json val lbl grp ord wdg unit~ ro~ |  |  |
| `registered_until` | json val lbl grp ord wdg doc~ unit~ |  | validate:"-" on an editable field |
| `quarantined` | json val lbl grp ord doc~ | wdg | validate:"-" on an editable field |
| `quarantined_by` | json val lbl grp ord doc~ | wdg | personal-like, no sensitive:"personal"; plain-string reference: user by name |
| `quarantined_at` | json val lbl grp ord wdg unit~ ro~ |  |  |
| `quarantine_reason` | json val lbl grp ord | wdg | personal-like (context): free text about a device and its owner |
| `cert_issuer` | json val lbl grp ord wdg src~ doc~ ref~ |  | validate:"-" on an editable field |
| `cert_serial` | json val lbl grp ord doc~ | wdg | personal-like, no sensitive:"personal" |
| `note` | json val lbl ord | grp wdg | personal-like (context): free text about a device and its owner |

### certificate_authority

Go type `CertificateAuthority`, title "Certificate authority", menu `system/authorities`, scopes global. Type comment: yes. Fields (without Meta): 9. Partial coverage: grp 64%, wdg 68%, doc 40%, sens 0%, ref 20%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `source` | json val lbl ord wdg src~ doc~ | grp |  |
| `authority` | json val lbl ord doc~ | grp wdg | plain-string reference: CA by name |
| `chain_pem` | json val lbl ord wdg doc~ | grp |  |
| `crl_urls` | json val lbl grp ord wdg doc~ unit~ |  |  |
| `ocsp_url` | json val lbl grp ord doc~ unit~ | wdg |  |
| `ocsp` | json val lbl grp ord | wdg | validate:"-" on an editable field |
| `crl_every` | json val lbl grp ord doc~ unit~ | wdg |  |
| `est_url` | json val lbl grp ord doc~ unit~ | wdg |  |
| `est_credential` | json val lbl grp ord wdg src~ ref~ |  | validate:"-" on an editable field |

### host

Go type `Host`, title "Host", menu `objects/hosts`, scopes global/site/node. Type comment: yes. Fields (without Meta): 4. Partial coverage: grp 50%, wdg 80%, doc 25%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `addresses` | json val lbl ord wdg doc~ unit~ | grp | personal-like (context): addresses of one device |
| `fqdns` | json val lbl ord wdg doc~ | grp |  |
| `mac` | json val lbl ord unit~ | grp wdg | personal-like (context): hardware address of one device |
| `tags` | json val lbl ord wdg | grp |  |

### host_group

Go type `HostGroup`, title "Host group", menu `objects/host-groups`, scopes global/site/node. Type comment: yes. Fields (without Meta): 2. Partial coverage: grp 56%, wdg 83%, doc 17%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `members` | json val lbl ord wdg src~ ref~ | grp |  |
| `tags` | json val lbl ord wdg | grp |  |

### service

Go type `Service`, title "Service", menu `objects/services`, scopes global/site/node. Type comment: yes. Fields (without Meta): 6. Partial coverage: grp 45%, wdg 82%, doc 27%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `protocol` | json val lbl ord wdg src~ | grp |  |
| `ports` | json val lbl ord wdg doc~ unit~ | grp |  |
| `source_ports` | json val lbl ord wdg unit~ | grp |  |
| `icmp_type` | json val lbl ord doc~ | grp wdg |  |
| `hosts` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `tags` | json val lbl ord wdg | grp |  |

### service_group

Go type `ServiceGroup`, title "Service group", menu `objects/service-groups`, scopes global/site/node. Type comment: yes. Fields (without Meta): 3. Partial coverage: grp 53%, wdg 84%, doc 21%, sens 0%, ref 25%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `members` | json val lbl ord wdg src~ ref~ | grp |  |
| `catalog` | json val lbl ord wdg doc~ | grp |  |
| `tags` | json val lbl ord wdg | grp |  |

### policy_set

Go type `PolicySet`, title "Policy set", menu `firewall/policy-sets`, scopes global/site/node. Type comment: yes. Fields (without Meta): 10. Partial coverage: grp 38%, wdg 77%, doc 19%, sens 0%, ref 50%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `rules` | json val lbl ord | grp wdg |  |
| `rules[].name` | json val lbl ord | grp wdg |  |
| `rules[].action` | json val lbl ord wdg src~ | grp |  |
| `rules[].protocol` | json val lbl ord wdg src~ | grp |  |
| `rules[].services` | json val lbl ord wdg src~ ref~ | grp |  |
| `rules[].ports` | json val lbl ord wdg unit~ | grp |  |
| `rules[].source` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `rules[].destination` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `rules[].log` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `tags` | json val lbl ord wdg | grp |  |

### policy_set_instance

Go type `PolicySetInstance`, title "Policy set instance", menu `firewall/policy-set-instances`, scopes global/site/node. Type comment: yes. Fields (without Meta): 7. Partial coverage: grp 43%, wdg 78%, doc 26%, sens 0%, ref 62%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `set` | json val lbl ord wdg src~ ref~ | grp |  |
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `from_zones` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `to_zones` | json val lbl ord wdg src~ doc~ ref~ | grp |  |
| `source` | json val lbl ord wdg src~ ref~ | grp |  |
| `destination` | json val lbl ord wdg src~ ref~ | grp |  |
| `sequence` | json val lbl ord doc~ | grp wdg |  |

### scan_schedule

Go type `ScanSchedule`, title "Scan schedule", menu `discovery/schedules`, scopes node. Type comment: yes. Fields (without Meta): 5. Partial coverage: grp 48%, wdg 67%, doc 33%, sens 0%, ref 0%, unit 100%.

| Field | present | missing | flags |
|---|---|---|---|
| `enabled` | json val lbl ord | grp wdg | validate:"-" on an editable field |
| `target` | json val lbl ord doc~ | grp wdg |  |
| `profile` | json val lbl ord wdg src~ doc~ | grp |  |
| `ports` | json val lbl ord doc~ | grp wdg |  |
| `every` | json val lbl ord doc~ unit~ | grp wdg |  |

