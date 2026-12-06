---
type: Data Model Kind
title: "Node settings (node_settings)"
description: "NodeSettings are a node's monitoring thresholds and integrations; the kind's fields, validation, references and permissions."
tags: [model, configuration, node-settings]
status: stable
timestamp: "2026-12-06T19:08:55Z"
resource: "testudo:model/node_settings"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T19:08:55Z }
---

# Node settings

NodeSettings are a node's monitoring thresholds and integrations. The object with the narrowest scope that applies to a node is the one it uses; a value left empty is the built-in default.

| | |
| --- | --- |
| Kind | `node_settings` |
| API | [`/api/v1/node-settings`](../api/node-settings.md) |
| Console | `system/settings` |
| Scopes | global, site, node |
| Permission | [`settings.node_settings`](../permissions/settings.node_settings.md) |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `apns_credential` | Ref[Credential] | - | none | integrations | read | The credential holding the APNs key file (.p8) pushes are signed with; the node sends to Apple directly. |
| `apns_key_id` | string | omitempty,max=32 | none | integrations | read | The ten characters Apple shows with the key (also in AuthKey_<KEY ID>.p8). |
| `apns_team_id` | string | omitempty,max=32 | none | integrations | read | The team ID of the Apple Developer account that signs the app. |
| `apns_topic` | string | omitempty,max=128 | none | integrations | read | Empty is com.dateo.testudo; set it when you sign the app with your own bundle ID. |
| `assistant_audit_text` | bool | - | none | assistant | read | Whether the audit log keeps the words of questions and answers (redacted); off keeps what was checked and proposed. |
| `assistant_cloud_budget` | float64 | min=0,max=1000000 | none | assistant | read | What cloud models may cost in a month, in the endpoints' price currency; empty or 0: no cloud model is asked. |
| `assistant_enabled` | bool | - | none | assistant | read | The assistant (docs/decisions/0034-ai-assistant.md, AI1): off until an endpoint is named; switched off here for a whole site at once. |
| `assistant_endpoint` | Ref[AIEndpoint] | - | none | assistant | read | The endpoint the assistant asks. |
| `assistant_local_only` | bool | - | none | assistant | read | Only local endpoints whose address is loopback or private at every call; nothing leaves the network. |
| `assistant_retention_days` | int, count | min=0,max=3650 | none | assistant | read | How many days conversations are kept; empty is 30. |
| `assistant_tokens_per_day` | int, count | min=0,max=100000000 | none | assistant | read | How many tokens a person's questions and answers may use in a day; empty is 400,000. |
| `assistant_turns_per_hour` | int, count | min=0,max=10000 | none | assistant | read | How many questions a person may ask in an hour; empty is 60. |
| `dhcp_default_dns` | string | omitempty,oneof=this_firewall global custom | none | name_resolution_time | read | This_firewall: the interface's address; global: the servers this firewall uses; custom: the list below. |
| `dhcp_default_dns_servers` | []string | required_if=DHCPDefaultDNS custom,max=8,dive,ip | none | name_resolution_time | read | The DNS servers DHCP hands out when the default is custom. |
| `dhcp_default_domain` | string | omitempty,fqdn_or_wildcard | none | name_resolution_time | read | The domain name DHCP hands out; empty hands out none. |
| `dhcp_default_lease` | string | omitempty,duration | none | name_resolution_time | read | Such as 12h; empty is 1h. |
| `dhcp_default_ntp` | string | omitempty,oneof=this_firewall global | none | name_resolution_time | read | What DHCP hands out as time server: this firewall or the global servers; empty hands out none. |
| `dns_latency_ms` | float64, ms | min=0 | none | thresholds | read | DNS answers slower than this raise an alert. |
| `dns_mode` | string | omitempty,oneof=system custom | none | name_resolution_time | read | How the node itself resolves names and keeps time, and what DHCP hands out when a scope does not say (ADR 0015). Empty is "system". |
| `dns_servers` | []string | required_if=DNSMode custom,max=8,dive,dnsupstream | none | name_resolution_time | read | Address and optionally @port; #name for DNS over TLS such as 9.9.9.9#dns.quad9.net. |
| `ebpf_enabled` | bool | - | none | flow_export | read | Reads TCP quality per flow with eBPF where the kernel allows it. |
| `expected_down_mbps` | float64, Mbit/s | min=0 | none | thresholds | read | The download the uplink should give; the quality grade compares with it. |
| `expected_up_mbps` | float64, Mbit/s | min=0 | none | thresholds | read | The upload the uplink should give; the quality grade compares with it. |
| `flow_collector_port` | int | omitempty,min=1,max=65535 | none | flow_export | read | Receive IPFIX and NetFlow v9 from switches and routers on this UDP port (4739 is IPFIX's); a filter rule must let them in. |
| `flow_retrans_pct` | float64, percent | min=0,max=100 | none | thresholds | read | Flows with more retransmissions than this are flagged. |
| `guacamole_api_password` | string | max=256 | secret | integrations | none | Kept in a credential now; see Guacamole API password. Deprecated: use guacamole_credential. |
| `guacamole_api_user` | string | max=128 | none | integrations | read | The Guacamole account brokered sessions are made with. |
| `guacamole_conn_id` | string | max=128 | none | integrations | read | The Guacamole connection used when a resource names none. |
| `guacamole_credential` | Ref[Credential] | - | none | integrations | read | The credential with the Guacamole account's password. |
| `guacamole_recording_path` | string | max=512 | none | integrations | read | Where Guacamole keeps session recordings. |
| `guacamole_template` | string | max=512 | none | integrations | read | The URL a brokered session opens, with placeholders for the connection. |
| `guacamole_typescript_path` | string | max=512 | none | integrations | read | Where Guacamole keeps the typescripts of SSH sessions. |
| `guacamole_url` | string | omitempty,url,max=512 | none | integrations | read | The Guacamole server's address; empty turns brokered sessions off. |
| `incident_cooldown` | string | omitempty,duration | none | thresholds | read | For example 5m. |
| `ipfix_domain_id` | uint32 | - | none | flow_export | read | The observation domain the IPFIX records carry. |
| `ipfix_enabled` | bool | - | none | flow_export | read | Exports flow records to the collector. |
| `ipfix_endpoint` | string | omitempty,hostport | none | flow_export | read | The collector's address and port. |
| `ipfix_interval_sec` | int, s | min=0,max=3600 | none | flow_export | read | How often flow records are exported; 0 takes 60 s. |
| `ipfix_protocol` | string | omitempty,oneof=ipfix netflow9 | none | flow_export | read | Empty is IPFIX; netflow9 for collectors that only speak NetFlow v9. |
| `jitter_ms` | float64, ms | min=0 | none | thresholds | read | Jitter above this raises an alert. |
| `login_hide_identity` | bool | - | none | sign_in_page | read | Hides the node's name and version on the sign-in page. |
| `login_notice` | string | max=600 | none | sign_in_page | read | The sign-in page (docs/development/design-system/components/LoginPage). |
| `maxmind_account_id` | string | max=64 | none | geoip | read | The MaxMind account the databases are downloaded with. |
| `maxmind_auto_update` | bool | - | none | geoip | read | Downloads new MaxMind databases on their schedule. |
| `maxmind_credential` | Ref[Credential] | - | none | geoip | read | The credential with the MaxMind licence key. |
| `maxmind_db_dir` | string | max=512 | none | geoip | read | Where the MaxMind databases are kept; empty takes the storage directory. |
| `maxmind_editions` | string | max=256 | none | geoip | read | Edition IDs separated by commas. |
| `maxmind_enabled` | bool | - | none | geoip | read | Enriches addresses with the MaxMind databases. |
| `maxmind_license_key` | string | max=128 | secret | geoip | none | Kept in a credential now; see License key. Deprecated: use maxmind_credential. |
| `maxmind_refresh_hours` | int, h | min=0,max=8760 | none | geoip | read | How often the databases are checked for updates; 0 takes the default. |
| `meta.created_at` | time.Time | - | none | meta | read | When the object was created; set by the server. |
| `meta.created_by` | string | - | none | meta | read | The person or process that created the object; set by the server. |
| `meta.description` | string | max=512 | none | general | read | Free text for people: what the object is for. Empty says nothing. |
| `meta.id` | string | required,uuid4 | none | meta | read | The object's identifier (a UUID), stable for its whole life; references and kernel rules name it. |
| `meta.labels` | map[string]string | max=32,dive,keys,objname,endkeys,max=128 | none | meta | read | Key and value pairs for grouping and filtering objects; Testudo itself reads none of them. |
| `meta.made_with` | *OwnerRef | omitempty | none | meta | read | MadeWith is the object this one was made with: the main object of a wizard's result (its NAT rule owns the filter rule that lets the traffic in), or what generated it. Empty for what people made. |
| `meta.made_with.id` | string | required,uuid4 | none | general | read | The identifier of the object named. |
| `meta.made_with.kind` | Kind | required,max=64 | none | general | read | The kind of the object named, such as nat_rule. |
| `meta.name` | string | required,objname | none | general | read | Unique per type; letters digits dot dash underscore. |
| `meta.overrides` | []Override | dive | none | scope | read | Values that replace the object's own fields at one site or node; empty means the same everywhere. |
| `meta.overrides.scope` | Scope | required,scope,ne=global | none | general | read | The site or node where the values apply. |
| `meta.overrides.values` | map[string]interface {} | required,min=1 | none | general | read | The fields replaced there and their values, by JSON name. |
| `meta.scope` | Scope | required,scope | none | scope | read | Global or one site or one node. |
| `meta.updated_at` | time.Time | - | none | meta | read | When the object last changed; set by the server. |
| `meta.updated_by` | string | - | none | meta | read | The person or process that last changed the object; set by the server. |
| `meta.version` | int64 | min=0 | none | meta | read | Counts the object's changes; a write must name the version it read (If-Match). |
| `mobile_push_enabled` | bool | - | none | integrations | read | Paired Testudo apps may register for push; a notice says only that something is new and goes through dateo's relay (ADR 0042). |
| `mobile_vpn_enabled` | bool | - | none | integrations | read | Paired Testudo apps may register their own WireGuard peer; what it reaches is still up to access grants and the filter rules (ADR 0042). |
| `mobile_vpn_tunnel` | Ref[WGTunnel] | - | none | integrations | read | The tunnel phones get their peer on; empty takes the only road-warrior tunnel. |
| `ntp_mode` | string | omitempty,oneof=system custom | none | name_resolution_time | read | System: the time service's servers when it runs here and otherwise the operating system's. |
| `ntp_servers` | []string | required_if=NTPMode custom,max=8,dive,ntpserver | none | name_resolution_time | read | Host or address; nts: in front for NTS such as nts:time.cloudflare.com. |
| `packet_loss_pct` | float64, percent | min=0,max=100 | none | thresholds | read | Packet loss above this raises an alert. |
| `retransmissions_pct` | float64, percent | min=0,max=100 | none | thresholds | read | TCP retransmissions above this raise an alert. |
| `rtt_ms` | float64, ms | min=0 | none | thresholds | read | Round-trip times above this raise an alert. |
| `scan_snmp_community` | Ref[Credential] | - | none | network_scan | read | The active scan's SNMPv2c probe (network devices ADR N2): off unless a community is named here. |
| `search_domains` | []string | max=6,dive,fqdn_or_wildcard | none | name_resolution_time | read | The domains the node appends to short names, in order. |
| `sentry_credential` | Ref[Credential] | - | none | integrations | read | The credential with the Sentry DSN crash reports go to; empty sends none. |
| `sentry_dsn` | string | max=512 | secret | integrations | none | Kept in a credential now; see Sentry DSN. Deprecated: use sentry_credential. |
| `summary_at` | string | omitempty,datetime=15:04 | none | morning_summary | read | The morning summary (docs/decisions/0021-overview-dashboards.md): once a day what the Overview says, by mail, webhook or both. The cluster's leader sends it. |
| `summary_mail_credential` | Ref[Credential] | - | none | morning_summary | read | The credential with the password of the mail account the summary is sent from. |
| `summary_mail_from` | string | required_with=SummaryMailTo,omitempty,email | none | morning_summary | read | The sender address of the morning summary. |
| `summary_mail_server` | string | required_with=SummaryMailTo,omitempty,hostport | none | morning_summary | read | Host:port (STARTTLS when offered). |
| `summary_mail_to` | []string | max=16,dive,email | none | morning_summary | read | Who gets the morning summary by mail; empty sends none. |
| `summary_mail_user` | string | max=256 | none | morning_summary | read | The account name for the mail server; empty sends without logging in. |
| `summary_webhook` | string | omitempty,url,max=512 | none | morning_summary | read | Receives a JSON POST whose text field Slack and Mattermost show; a secret in the address belongs in a credential of type query. |
| `summary_webhook_credential` | Ref[Credential] | - | none | morning_summary | read | The credential with the webhook's URL or token the summary is posted to. |
| `time_zone` | string | omitempty,tzname | none | name_resolution_time | read | For the console and logs such as Europe/Berlin; empty is the operating system's. |

# References

- `apns_credential` (authenticates_with: authenticates with)
- `assistant_endpoint` (uses: uses)
- `guacamole_credential` (authenticates_with: authenticates with)
- `maxmind_credential` (authenticates_with: authenticates with)
- `mobile_vpn_tunnel` (uses: uses)
- `scan_snmp_community` (authenticates_with: authenticates with)
- `sentry_credential` (authenticates_with: authenticates with)
- `summary_mail_credential` (authenticates_with: authenticates with)
- `summary_webhook_credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
