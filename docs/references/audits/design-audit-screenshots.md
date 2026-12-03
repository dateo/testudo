---
type: Reference
title: "Screenshots: every page and SideSheet kind (baseline a858fbf)"
description: "1,652 screenshots at 1440, 1100 and 390 px in light and dark: every sidebar entry and tab, the login page, the palette, the 8 wizards, and the side sheet of all 74 kinds in view and edit state."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Screenshots: every page and SideSheet kind (baseline a858fbf)

1,652 screenshots at 1440, 1100 and 390 px in light and dark: every sidebar entry and tab, the login page, the palette, the 8 wizards, and the side sheet of all 74 kinds in view and edit state. Taken on 2026-11-23 against a throwaway console seeded with one `audit-` object of every kind. The pictures stay out of git (Devices shows the build machine's network); `scripts/ui-shots.mjs` and the run's scripts reproduce them.

Generated 2026-11-23T19:18:30.806Z from 1652 screenshots. Raw data stayed with the run (report.json).

Note: a throwaway console (127.0.0.1:18791, --privsep=false, not root). Its kernel reads fail (nft: Operation not permitted), so error notices about nftables/routing writes are environment, not UI bugs. Live views (Devices, Traffic, Sessions, Interfaces) show this machine's own LAN/interfaces.

## Notable problems (reviewed by eye)

1. **Audit log overflows at every width** - the table is 1459 px wide at 1440/1100 (1231 at 390); the Result column is cut off. `1440-light-system-changes-audit-log.png`, `390-dark-system-changes-audit-log.png`
2. **Settings > Data & first run** - reference-data table pushes the per-row "Switch" buttons off-screen at 1100 (1166-1174 px) and 390 (946 px). `1100-light-system-settings-data-and-first-run.png`
3. **Top bar at 390 drops the theme toggle** - long page titles (Authentication sources, Administrators, Integrations) push `#ctx-theme` past the edge; page 396-419 px wide on 12 pages. `390-dark-users-and-authentication-authentication-sources-saml.png`
4. **Filter rules at 390** - rule table and lookup form 769 px wide, the page scrolls sideways (also under every sheet opened from it). `390-light-policy-firewall-rules-filter-rules.png`
5. **Key/value tables at 390** - DHCP overview 806 px, Settings > Name resolution & time 807 px, Change history 426 px. `390-dark-network-dhcp-overview.png`, `390-dark-system-settings-name-resolution-and-time.png`
6. **Sheets wider than the phone** - at 390 the sheet content is wider than the sheet for wg_peer (415), saml_provider (411), infra_discovery (421), policy_set_instance (440): inputs, Close and Delete are cut. `390-light-sheet-wg-peer-edit.png`, `390-light-sheet-policy-set-instance-edit.png`
7. **Table-widget fields in sheets are squeezed** - policy set rules: Name shows "au", protocol "tc", header runs past the sheet even at 1440; HA virtual-address row's interface picker collapses to an empty arrow. `1440-light-sheet-policy-set-edit.png`, `1440-dark-sheet-ha-pair-edit.png` (also lb_backend_pool, dhcp_scope reservations)
8. **Top bar wraps at 1100** - long titles break into two lines; user name and uptime wrap too. `1100-light-users-and-authentication-authentication-sources-saml.png`, `1100-light-policy-firewall-rules-overview.png`
9. **Wizard header buttons overflow at 390** - "Load balancing..." runs off the right edge of Load balancing > services (page 407 px). `390-light-network-load-balancing-load-balancer-services.png`
10. **Console error on every WireGuard peer sheet** - GET /api/v1/wg-peers/<id>/client-config returns 422 ("tunnel has no public endpoint") and lands in the console as a failed resource. `1440-light-sheet-wg-peer-edit.png`

Also: sheet titles are truncated at 390 for ~30 kinds; sheet forms keep the two-column label/field grid at 390 (fields ~185 px); `#/data-defaults?open=<id>` does not open its sheet (every other kind does; captured by clicking the row).

### Sheet content wider than the sheet (separate pass, sheetfit.json)

| width | kind | sheet width | content scrollWidth |
|---|---|---|---|
| 390 | wg_peer | 390 | 415 |
| 390 | saml_provider | 390 | 411 |
| 390 | infra_discovery | 390 | 421 |
| 390 | policy_set_instance | 390 | 440 |

Table-widget fields overflowing inside the sheet (no sheet scroll, cut): policy_set, ha_pair, lb_backend_pool, dhcp_scope at 390 and 1100.

### Environment notes

- The build machine's own networks show up in live views (Devices, the probe charts, Interfaces); they are left out here.
- nftables / routing errors (`nft: Operation not permitted`, `writes are disabled`) are from running unprivileged with --privsep=false.
- The Logs entry carries a badge with the open-alert count; file names use `logs` without it.

## Summary

| combo | shots | horizontal overflow | with page/console errors | with clipped text |
|---|---|---|---|---|
| 1440-light | 275 | 1 | 1 | 1 |
| 1440-dark | 275 | 1 | 1 | 1 |
| 1100-light | 275 | 2 | 1 | 7 |
| 1100-dark | 275 | 2 | 1 | 7 |
| 390-light | 276 | 42 | 1 | 79 |
| 390-dark | 276 | 42 | 1 | 79 |

## Seeding

81 seed items ok; every one of the 74 kinds has an object. No kind had to be skipped.

## Horizontal overflow (document scrollWidth > innerWidth)

Scroll width shown in bold where the page overflows.

| page | 1440-light | 1440-dark | 1100-light | 1100-dark | 390-light | 390-dark | sticking out at 390 |
|---|---|---|---|---|---|---|---|
| policy-firewall-rules-filter-rules | ok | ok | ok | ok | **769** | **769** | `button.primary`→479, `table.cfg-table.rule-table`→769 |
| network-dhcp-overview | ok | ok | ok | ok | **806** | **806** | `table.cfg-table`→806 |
| network-load-balancing-load-balancer-services | ok | ok | ok | ok | **407** | **407** | `button`→407, `table.dt-table`→620 |
| users-and-authentication-authentication-sources-identity-provider | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→679 |
| users-and-authentication-authentication-sources-ldap-ad | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→574 |
| users-and-authentication-authentication-sources-radius | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→628 |
| users-and-authentication-authentication-sources-tacacs | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→614 |
| users-and-authentication-authentication-sources-saml | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→879 |
| users-and-authentication-administrators-roles | ok | ok | ok | ok | **419** | **419** | `button#ctx-theme.ctx-btn`→419, `table.dt-table`→582 |
| users-and-authentication-administrators-api-tokens | ok | ok | ok | ok | **419** | **419** | `button#ctx-theme.ctx-btn`→419, `table.dt-table`→755 |
| system-changes-change-history | ok | ok | ok | ok | **426** | **426** | `table.cfg-table`→426 |
| system-changes-audit-log | **1459** | **1459** | **1459** | **1459** | **1231** | **1231** | `table.cfg-table`→1231 |
| system-integrations-all-integrations | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396 |
| system-integrations-log-export | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→679 |
| system-integrations-snmp | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→589 |
| system-integrations-snmp-users | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→858 |
| system-settings-name-resolution-and-time | ok | ok | ok | ok | **807** | **807** | `table.cfg-table.kv`→807 |
| system-settings-data-and-first-run | ok | ok | **1166** | **1174** | **946** | **946** | `table.cfg-table`→946, `table.cfg-table`→834 |
| sheet-filter-rule-edit | ok | ok | ok | ok | **769** | **769** | `button.primary`→479, `table.cfg-table.rule-table`→769 |
| sheet-filter-rule-view | ok | ok | ok | ok | **769** | **769** | `button.primary`→479, `table.cfg-table.rule-table`→769 |
| sheet-role-edit | ok | ok | ok | ok | **419** | **419** | `button#ctx-theme.ctx-btn`→419, `table.dt-table`→582 |
| sheet-role-view | ok | ok | ok | ok | **419** | **419** | `button#ctx-theme.ctx-btn`→419, `table.dt-table`→582 |
| sheet-lb-service-edit | ok | ok | ok | ok | **407** | **407** | `button`→407, `table.dt-table`→620 |
| sheet-lb-service-view | ok | ok | ok | ok | **407** | **407** | `button`→407, `table.dt-table`→620 |
| sheet-oidc-provider-edit | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→679 |
| sheet-oidc-provider-view | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→679 |
| sheet-ldap-directory-edit | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→574 |
| sheet-ldap-directory-view | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→574 |
| sheet-radius-server-edit | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→628 |
| sheet-radius-server-view | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→628 |
| sheet-tacacs-server-edit | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→614 |
| sheet-tacacs-server-view | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→614 |
| sheet-saml-provider-edit | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→879 |
| sheet-saml-provider-view | ok | ok | ok | ok | **417** | **417** | `button#ctx-theme.ctx-btn`→417, `table.dt-table`→879 |
| sheet-api-token-edit | ok | ok | ok | ok | **419** | **419** | `button#ctx-theme.ctx-btn`→419, `table.dt-table`→755 |
| sheet-api-token-view | ok | ok | ok | ok | **419** | **419** | `button#ctx-theme.ctx-btn`→419, `table.dt-table`→755 |
| sheet-snmp-user-edit | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→858 |
| sheet-snmp-user-view | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→858 |
| sheet-snmp-agent-edit | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→589 |
| sheet-snmp-agent-view | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→589 |
| sheet-log-export-edit | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→679 |
| sheet-log-export-view | ok | ok | ok | ok | **396** | **396** | `button#ctx-theme.ctx-btn`→396, `table.dt-table`→679 |

## Page errors and console errors

- `console: Failed to load resource: the server responded with a status of N (Unprocessable Entity)` - 6× e.g. 1440-light-sheet-wg-peer-edit.png, 1440-dark-sheet-wg-peer-edit.png, 1100-light-sheet-wg-peer-edit.png

## Clipped text (scrollWidth > clientWidth), top 5 per page

Per page, the widest clip across the six combos at each width.

- **sheet-credential-edit**
  - 390 (1): `h2` "Credential audit-snmp-pass" +28px (ellipsis)
- **sheet-credential-view**
  - 390 (1): `h2` "Credential audit-snmp-pass" +28px (ellipsis)
- **sheet-data-defaults-edit**
  - 390 (1): `h2` "Credential audit-snmp-pass" +28px (ellipsis)
- **sheet-data-defaults-view**
  - 390 (1): `h2` "Credential audit-snmp-pass" +28px (ellipsis)
- **sheet-dhcpv6-client-edit**
  - 390 (1): `h2` "DHCPv6 client audit-dhcpv6" +30px (ellipsis)
- **sheet-dhcpv6-client-view**
  - 390 (1): `h2` "DHCPv6 client audit-dhcpv6" +30px (ellipsis)
- **sheet-filter-rule-edit**
  - 1100 (1): `label.cfg-field` "Servicesaudit-httpsaudit-websvcaudit-net" +11px (spills)
  - 390 (3): `label.cfg-field` "Servicesaudit-httpsaudit-websvcaudit-net" +100px (spills); `label.cfg-field` "Sourceaudit-netsaudit-dbaudit-webaudit-s" +68px (spills); `label.cfg-field` "Destinationaudit-netsaudit-dbaudit-webau" +68px (spills)
- **sheet-wg-tunnel-edit**
  - 390 (1): `h2` "WireGuard tunnel audit-wg" +19px (ellipsis)
- **sheet-wg-tunnel-view**
  - 390 (1): `h2` "WireGuard tunnel audit-wg" +19px (ellipsis)
- **sheet-wg-peer-edit**
  - 390 (1): `h2` "WireGuard peer audit-alice-phone" +50px (ellipsis)
- **sheet-wg-peer-view**
  - 390 (1): `h2` "WireGuard peer audit-alice-phone" +50px (ellipsis)
- **sheet-lb-service-edit**
  - 390 (1): `h2` "Load balancer service audit-lb" +43px (ellipsis)
- **sheet-lb-service-view**
  - 390 (1): `h2` "Load balancer service audit-lb" +43px (ellipsis)
- **sheet-lb-backend-pool-edit**
  - 1100 (1): `label.cfg-field` "BackendsAddressWeightDrainSite-audit-sit" +40px (spills)
  - 390 (3): `label.cfg-field` "BackendsAddressWeightDrainSite-audit-sit" +129px (spills); `label.cfg-field` "Health check *Type *nonetcphttpPathInter" +14px (spills); `h2` "Backend pool audit-pool" +2px (ellipsis)
- **sheet-lb-backend-pool-view**
  - 390 (1): `h2` "Backend pool audit-pool" +2px (ellipsis)
- **sheet-middleware-edit**
  - 390 (1): `h2` "Middleware audit-headers" +16px (ellipsis)
- **sheet-middleware-view**
  - 390 (1): `h2` "Middleware audit-headers" +16px (ellipsis)
- **sheet-cluster-node-edit**
  - 390 (2): `label.cfg-field` "UplinksColorAddress the other sites reac" +56px (spills); `h2` "Cluster node audit-node1" +9px (ellipsis)
- **sheet-cluster-node-view**
  - 390 (1): `h2` "Cluster node audit-node1" +9px (ellipsis)
- **sheet-firewall-policy-edit**
  - 390 (1): `h2` "Firewall policy audit-policy" +21px (ellipsis)
- **sheet-firewall-policy-view**
  - 390 (1): `h2` "Firewall policy audit-policy" +21px (ellipsis)
- **sheet-access-resource-edit**
  - 390 (1): `h2` "Access resource audit-ssh" +13px (ellipsis)
- **sheet-access-resource-view**
  - 390 (1): `h2` "Access resource audit-ssh" +13px (ellipsis)
- **sheet-policy-route-edit**
  - 390 (1): `h2` "Policy route audit-proute" +4px (ellipsis)
- **sheet-policy-route-view**
  - 390 (1): `h2` "Policy route audit-proute" +4px (ellipsis)
- **sheet-access-policy-edit**
  - 390 (1): `h2` "Access policy audit-access" +17px (ellipsis)
- **sheet-access-policy-view**
  - 390 (1): `h2` "Access policy audit-access" +17px (ellipsis)
- **sheet-oidc-provider-edit**
  - 390 (1): `h2` "OIDC provider audit-oidc" +5px (ellipsis)
- **sheet-oidc-provider-view**
  - 390 (1): `h2` "OIDC provider audit-oidc" +5px (ellipsis)
- **sheet-ldap-directory-edit**
  - 390 (1): `h2` "LDAP directory audit-ldap" +10px (ellipsis)
- **sheet-ldap-directory-view**
  - 390 (1): `h2` "LDAP directory audit-ldap" +10px (ellipsis)
- **sheet-radius-server-edit**
  - 390 (1): `h2` "RADIUS server audit-radius" +26px (ellipsis)
- **sheet-radius-server-view**
  - 390 (1): `h2` "RADIUS server audit-radius" +26px (ellipsis)
- **sheet-radius-accounting-edit**
  - 390 (1): `h2` "RADIUS accounting audit-racct" +49px (ellipsis)
- **sheet-radius-accounting-view**
  - 390 (1): `h2` "RADIUS accounting audit-racct" +49px (ellipsis)
- **sheet-ips-policy-edit**
  - 390 (1): `h2` "Intrusion prevention audit-ids" +40px (ellipsis)
- **sheet-ips-policy-view**
  - 390 (1): `h2` "Intrusion prevention audit-ids" +40px (ellipsis)
- **sheet-ips-rule-source-edit**
  - 390 (1): `h2` "IPS rule source audit-rules" +18px (ellipsis)
- **sheet-ips-rule-source-view**
  - 390 (1): `h2` "IPS rule source audit-rules" +18px (ellipsis)
- **sheet-app-rule-edit**
  - 390 (3): `label.cfg-field` "Sourceaudit-netsaudit-dbaudit-webaudit-s" +68px (spills); `label.cfg-field` "Destinationaudit-netsaudit-dbaudit-webau" +68px (spills); `h2` "Application rule audit-app" +14px (ellipsis)
- **sheet-app-rule-view**
  - 390 (1): `h2` "Application rule audit-app" +14px (ellipsis)
- **sheet-rollout-policy-edit**
  - 390 (1): `h2` "Rollout policy audit-rollout" +19px (ellipsis)
- **sheet-rollout-policy-view**
  - 390 (1): `h2` "Rollout policy audit-rollout" +19px (ellipsis)
- **sheet-xdp-filter-edit**
  - 390 (1): `label.cfg-field` "Drop fromaudit-netsaudit-dbaudit-webaudi" +68px (spills)
- **sheet-tacacs-server-edit**
  - 390 (1): `h2` "TACACS+ server audit-tacacs" +35px (ellipsis)
- **sheet-tacacs-server-view**
  - 390 (1): `h2` "TACACS+ server audit-tacacs" +35px (ellipsis)
- **sheet-saml-provider-edit**
  - 390 (1): `h2` "SAML identity provider audit-saml" +50px (ellipsis)
- **sheet-saml-provider-view**
  - 390 (1): `h2` "SAML identity provider audit-saml" +50px (ellipsis)
- **sheet-api-token-edit**
  - 390 (1): `label.cfg-field` "Expires" +23px (spills)
- **sheet-ha-pair-edit**
  - 1100 (1): `label.cfg-field` "Virtual addresses *InterfaceVirtual rout" +95px (spills)
  - 390 (1): `label.cfg-field` "Virtual addresses *InterfaceVirtual rout" +184px (spills)
- **sheet-fence-device-edit**
  - 390 (1): `h2` "Fence device audit-fence" +4px (ellipsis)
- **sheet-fence-device-view**
  - 390 (1): `h2` "Fence device audit-fence" +4px (ellipsis)
- **sheet-captive-portal-edit**
  - 390 (2): `label.cfg-field` "Walled gardenaudit-netsaudit-dbaudit-web" +68px (spills); `h2` "Captive portal audit-portal" +17px (ellipsis)
- **sheet-captive-portal-view**
  - 390 (1): `h2` "Captive portal audit-portal" +17px (ellipsis)
- **sheet-voucher-batch-edit**
  - 390 (1): `h2` "Guest vouchers audit-vouchers" +49px (ellipsis)
- **sheet-voucher-batch-view**
  - 390 (1): `h2` "Guest vouchers audit-vouchers" +49px (ellipsis)
- **sheet-dhcp-scope-edit**
  - 1100 (1): `label.cfg-field` "ReservationsHardware addressDUID (IPv6)A" +76px (spills)
  - 390 (1): `label.cfg-field` "ReservationsHardware addressDUID (IPv6)A" +165px (spills)
- **sheet-router-advert-edit**
  - 390 (1): `h2` "Router advertisement audit-ra" +43px (ellipsis)
- **sheet-router-advert-view**
  - 390 (1): `h2` "Router advertisement audit-ra" +43px (ellipsis)
- **sheet-dns-resolver-edit**
  - 390 (1): `h2` "DNS resolver audit-resolver" +25px (ellipsis)
- **sheet-dns-resolver-view**
  - 390 (1): `h2` "DNS resolver audit-resolver" +25px (ellipsis)
- **sheet-snmp-user-edit**
  - 390 (1): `h2` "SNMP user audit-snmpuser" +23px (ellipsis)
- **sheet-snmp-user-view**
  - 390 (1): `h2` "SNMP user audit-snmpuser" +23px (ellipsis)
- **sheet-access-grant-edit**
  - 390 (2): `label.cfg-field` "Ends *" +23px (spills); `h2` "Access grant audit-grant" +2px (ellipsis)
- **sheet-access-grant-view**
  - 390 (1): `h2` "Access grant audit-grant" +2px (ellipsis)
- **sheet-snmp-profile-edit**
  - 390 (1): `h2` "SNMP profile audit-profile" +14px (ellipsis)
- **sheet-snmp-profile-view**
  - 390 (1): `h2` "SNMP profile audit-profile" +14px (ellipsis)
- **sheet-infra-discovery-edit**
  - 390 (1): `h2` "Infrastructure discovery audit-infra" +50px (ellipsis)
- **sheet-infra-discovery-view**
  - 390 (1): `h2` "Infrastructure discovery audit-infra" +50px (ellipsis)
- **sheet-host-group-edit**
  - 390 (1): `h2` "Host group audit-servers" +4px (ellipsis)
- **sheet-host-group-view**
  - 390 (1): `h2` "Host group audit-servers" +4px (ellipsis)
- **sheet-service-group-edit**
  - 390 (2): `label.cfg-field` "Membersaudit-https+ service+ service gro" +30px (spills); `h2` "Service group audit-websvc" +25px (ellipsis)
- **sheet-service-group-view**
  - 390 (1): `h2` "Service group audit-websvc" +25px (ellipsis)
- **sheet-policy-set-edit**
  - 1440 (1): `label.cfg-field` "Rules *NameActionProtocolServicesPortsSo" +736px (spills)
  - 1100 (1): `label.cfg-field` "Rules *NameActionProtocolServicesPortsSo" +832px (spills)
  - 390 (2): `label.cfg-field` "Rules *NameActionProtocolServicesPortsSo" +921px (spills); `h2` "Policy set audit-baseline" +3px (ellipsis)
- **sheet-policy-set-view**
  - 390 (1): `h2` "Policy set audit-baseline" +3px (ellipsis)
- **sheet-policy-set-instance-edit**
  - 1100 (1): `h2` "Policy set instance audit-baseline-lan" +11px (ellipsis)
  - 390 (3): `h2` "Policy set instance audit-baseline-lan" +50px (ellipsis); `label.cfg-field` "Sourcesaudit-netsaudit-dbaudit-webaudit-" +18px (spills); `label.cfg-field` "Destinationsaudit-netsaudit-dbaudit-weba" +18px (spills)
- **sheet-policy-set-instance-view**
  - 1100 (1): `h2` "Policy set instance audit-baseline-lan" +11px (ellipsis)
  - 390 (1): `h2` "Policy set instance audit-baseline-lan" +50px (ellipsis)
- **sheet-scan-schedule-edit**
  - 390 (1): `h2` "Scan schedule audit-scan" +9px (ellipsis)
- **sheet-scan-schedule-view**
  - 390 (1): `h2` "Scan schedule audit-scan" +9px (ellipsis)

## Empty / loading / error states (1440 light)

| page | empty | still loading | error notice |
|---|---|---|---|
| dashboard-dashboard | Dropped by the firewall packets/sNothing recorded in the last 1 h Line / Nothing recorded in the last 1 h |  |  |
| policy-firewall-rules-overview | Nothing recorded in the last 1 h / Nothing recorded in the last 1 h / Nothing dropped |  |  |
| policy-firewall-rules-filter-rules | Nothing recorded in the last 1 h / Nothing recorded in the last 1 h / Nothing dropped |  |  |
| policy-zero-trust-access-grants | No grants yet |  |  |
| logs-and-monitoring-logs-logs | Nothing logged yet |  |  |
| logs-and-monitoring-sessions-overview | The sessions are counted, not listed / The sessions are counted, not listed |  |  |
| logs-and-monitoring-sessions-sessions | No connections in the table |  |  |
| logs-and-monitoring-traffic-overview | No traffic counted / No traffic counted / No service matched yet |  |  |
| network-routing-overview | The routing daemon does not run here |  |  |
| network-vpn-overview | The tunnels are not readable here / The tunnels are not readable here / The tunnels are not readable here |  |  |
| network-dhcp-leases | No leases yet |  |  |
| inventory-devices-devices | Nobody reported |  |  |
| inventory-devices-scans | No scans yet |  |  |
| inventory-devices-infrastructure | No infrastructure discovery yet / No devices yet / Nothing changed |  |  |
| system-cluster-and-ha-flows-across-sites | No connection seen at more than one member |  |  |
| system-diagnostics-kernel-firewall-and-nat | No kernel rules visible / No nftables tables loaded |  |  |
| system-diagnostics-captures | No captures yet |  |  |
| sheet-data-defaults-edit | Dropped by the firewall packets/sNothing recorded in the last 1 h Line / Nothing recorded in the last 1 h |  |  |
| sheet-data-defaults-view | Dropped by the firewall packets/sNothing recorded in the last 1 h Line / Nothing recorded in the last 1 h |  |  |
| sheet-filter-rule-edit |  |  | nft: Operation not permitted (you must be root) netlink: Error: cache  |
| sheet-filter-rule-view |  |  | nft: Operation not permitted (you must be root) netlink: Error: cache  |
| sheet-wg-peer-edit |  |  | tunnel "audit-wg" has no public endpoint; set one so clients know wher |
| sheet-user-edit |  |  | No password yet: this user cannot log in. |
| sheet-host-view | No scan found it |  |  |
| palette-open | Dropped by the firewall packets/sNothing recorded in the last 1 h Line / Nothing recorded in the last 1 h |  | Worst retrans11.11 %threshold 5 % |
| palette-search | Dropped by the firewall packets/sNothing recorded in the last 1 h Line / Nothing recorded in the last 1 h |  | Worst retrans11.11 %threshold 5 % |
| nav-drawer-open | Dropped by the firewall packets/sNothing recorded in the last 1 h Line / Nothing recorded in the last 1 h |  | Open alerts33372 crit · 43 err · 147 warn |
