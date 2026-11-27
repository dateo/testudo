# Data Model Kind

* [Access grant (access_grant)](access_grant.md) - AccessGrant is access to a resource that one user has for a limited time: what an approved request, a policy without approval or a break-glass becomes. The kind's fields, validation, references and permissions.
* [Access policy (access_policy)](access_policy.md) - AccessPolicy says who may request access to a resource and under which conditions. The kind's fields, validation, references and permissions.
* [Access resource (access_resource)](access_resource.md) - AccessResource is something a just-in-time grant can open: a network target, optionally reached through a brokered ssh or rdp session. The kind's fields, validation, references and permissions.
* [Alias (alias)](alias.md) - Alias is a named set of hosts, networks or ports, or a set filled at run time: from a URL, the intelligence sources (countries, autonomous systems, services, threats), or the addresses of users and groups. The kind's fields, validation, references and permissions.
* [API token (api_token)](api_token.md) - APIToken lets a program call the API. The kind's fields, validation, references and permissions.
* [Application rule (app_rule)](app_rule.md) - AppRule accepts or drops connections by what the IPS recognises on them: the application and the server name the client asks for (TLS and QUIC server names, HTTP hosts). The kind's fields, validation, references and permissions.
* [BGP neighbor (bgp_neighbor)](bgp_neighbor.md) - BGPNeighbor is one BGP session. The kind's fields, validation, references and permissions.
* [Bond (bond)](bond.md) - Bond joins network devices of a node into one link: LACP (802.3ad) with a switch, or active-backup without one. The kind's fields, validation, references and permissions.
* [Bridge (bridge)](bridge.md) - Bridge switches between network devices of a node. The kind's fields, validation, references and permissions.
* [Captive portal (captive_portal)](captive_portal.md) - CaptivePortal holds the devices on the networks of its zones until their user signs in on its page: with a voucher, an account of a directory, by accepting the terms, or by registering an email address. The kind's fields, validation, references and permissions.
* [Certificate (certificate)](certificate.md) - Certificate is a TLS certificate. The kind's fields, validation, references and permissions.
* [Certificate authority (certificate_authority)](certificate_authority.md) - CertificateAuthority is an authority whose certificates are trusted: one of Testudo's own (internal/pki) or an existing PKI's (R11). The kind's fields, validation, references and permissions.
* [Intended finding (check_exception)](check_exception.md) - CheckException records "Mark as intended" for a finding of the checks against Testudo (N8): the finding is shown as intended, not raised. The kind's fields, validation, references and permissions.
* [Cluster node (cluster_node)](cluster_node.md) - ClusterNode is one appliance. The kind's fields, validation, references and permissions.
* [Credential (credential)](credential.md) - Credential is a reusable, write-only secret. The kind's fields, validation, references and permissions.
* [Default data (data_defaults)](data_defaults.md) - DataDefaults is the ledger of the default data sources (ADR 0016): the mode chosen at the first start, and every default ever offered, so a source the operator deleted or switched off is not made again and a default new in a later release is offered, not added. The kind's fields, validation, references and permissions.
* [Device class (device_class)](device_class.md) - DeviceClass is an operator's word on what a device or host of the infrastructure map is: its class, and a name to show for it. The kind's fields, validation, references and permissions.
* [Device merge (device_merge)](device_merge.md) - DeviceMerge says that the inventory's devices listed are one machine: a laptop on Wi-Fi and wired, a phone whose private address rotated. The kind's fields, validation, references and permissions.
* [DHCP relay (dhcp_relay)](dhcp_relay.md) - DHCPRelay passes DHCP requests of clients on the listed interfaces to DHCP servers elsewhere, for IPv4 and IPv6 alike: the family of each server decides. The kind's fields, validation, references and permissions.
* [DHCP scope (dhcp_scope)](dhcp_scope.md) - DHCPScope hands out addresses on one interface, for one address family: the family of its subnet. The kind's fields, validation, references and permissions.
* [DHCPv6 client (dhcpv6_client)](dhcpv6_client.md) - DHCPv6Client asks a provider's DHCPv6 server on an upstream interface for an address, a delegated prefix, or both. The kind's fields, validation, references and permissions.
* [DNS record (dns_record)](dns_record.md) - DNSRecord is a name the resolver answers itself. The kind's fields, validation, references and permissions.
* [DNS resolver (dns_resolver)](dns_resolver.md) - DNSResolver is the node's caching resolver. The kind's fields, validation, references and permissions.
* [Fabric (fabric)](fabric.md) - Fabric is the network between the sites: a WireGuard tunnel for every pair of nodes at different sites (or between every spoke and every hub) and every color they share, with BGP over the tunnels. The kind's fields, validation, references and permissions.
* [Fence device (fence_device)](fence_device.md) - FenceDevice powers one node off: its server's management controller (Redfish) or a fence agent (IPMI, a switched power strip, a hypervisor). The kind's fields, validation, references and permissions.
* [Filter rule (filter_rule)](filter_rule.md) - FilterRule is one ordered packet-filter rule. The kind's fields, validation, references and permissions.
* [Firewall policy (firewall_policy)](firewall_policy.md) - FirewallPolicy holds the packet filter's defaults: whether unmatched traffic is dropped and which baseline traffic is always let through so the operator cannot be locked out. The kind's fields, validation, references and permissions.
* [Firmware baseline (firmware_baseline)](firmware_baseline.md) - FirmwareBaseline is the firmware the admin expects for a vendor's models (N8): the console runs offline and looks nothing up. The kind's fields, validation, references and permissions.
* [Gateway (gateway)](gateway.md) - Gateway is a next hop that can be monitored and grouped for multi-WAN. The kind's fields, validation, references and permissions.
* [Region (geo_region)](geo_region.md) - GeoRegion is a named set of countries a firewall rule's location can name (ADR P3 in docs/development/design-system/policy): EU, DACH, a continent, or one an operator makes. The kind's fields, validation, references and permissions.
* [Group (group)](group.md) - Group is a group of users: given by the model, mapped from an identity provider's group (a claim value), and nested in other groups (ADR I2 in docs/development/design-system/identity). The kind's fields, validation, references and permissions.
* [HA pair (ha_pair)](ha_pair.md) - HAPair makes two nodes of a site one router: VRRP moves the virtual addresses to whichever node is up, and conntrackd keeps the standby's connection table in step over a dedicated link, so connections survive the move. The kind's fields, validation, references and permissions.
* [Host (host)](host.md) - Host is an address object: one machine or network by its addresses, its DNS names, or both. The kind's fields, validation, references and permissions.
* [Host group (host_group)](host_group.md) - HostGroup is a named set of hosts and host groups. The kind's fields, validation, references and permissions.
* [Infrastructure discovery (infra_discovery)](infra_discovery.md) - InfraDiscovery is what the node asks over SNMP, and how often: the devices at the seeds and, following their LLDP and CDP neighbours, the devices those name, within the networks given. The kind's fields, validation, references and permissions.
* [Intelligence source (intel_source)](intel_source.md) - IntelSource is a source of network intelligence: a country or AS database, a provider's list of its service ranges, or a threat list. The kind's fields, validation, references and permissions.
* [Interface (interface)](interface.md) - Interface binds a kernel network device on one node to a zone and says how it is configured: addresses, a DHCP client, the MTU, the link state. The kind's fields, validation, references and permissions.
* [Intrusion prevention (ips_policy)](ips_policy.md) - IPSPolicy runs Suricata on the node's forwarded traffic: inline, where what its rules drop is dropped, or on a copy, where it only reports. The kind's fields, validation, references and permissions.
* [IPS rule source (ips_rule_source)](ips_rule_source.md) - IPSRuleSource is a published rule set for Suricata, kept on the node and fetched again at its pace (Emerging Threats Open, for example). The kind's fields, validation, references and permissions.
* [IPsec tunnel (ipsec_tunnel)](ipsec_tunnel.md) - IPsecTunnel is a route-based IKEv2 site-to-site tunnel to another firewall, a cloud VPN gateway or a partner. The kind's fields, validation, references and permissions.
* [Backend pool (lb_backend_pool)](lb_backend_pool.md) - LBBackendPool is a set of backends with a balancing policy. The kind's fields, validation, references and permissions.
* [Router (lb_router)](lb_router.md) - LBRouter selects a pool for traffic arriving on a service. The kind's fields, validation, references and permissions.
* [Load balancer service (lb_service)](lb_service.md) - LBService is a listener. The kind's fields, validation, references and permissions.
* [LDAP directory (ldap_directory)](ldap_directory.md) - LDAPDirectory proves console logins against an LDAP directory or Active Directory; the groups it reports map to the model's groups by their claim value (the group's common name or its DN). The kind's fields, validation, references and permissions.
* [Log export (log_export)](log_export.md) - LogExport sends records of the chosen categories to a log collector or SIEM: syslog or CEF over UDP, TCP or TLS, or JSON lines. The kind's fields, validation, references and permissions.
* [Middleware (middleware)](middleware.md) - Middleware is a reusable request-processing step. The kind's fields, validation, references and permissions.
* [Endpoint (nac_endpoint)](nac_endpoint.md) - NACEndpoint is what is durable and decided about one device: who owns it, whether it is registered or quarantined, which certificate it uses. The kind's fields, validation, references and permissions.
* [Network access policy (nac_policy)](nac_policy.md) - NACPolicy is one rule of network access: first match wins. The kind's fields, validation, references and permissions.
* [Access role (nac_role)](nac_role.md) - NACRole is what a session gets: a zone (its VLAN is resolved per site and switch), timeouts and an optional filter. The kind's fields, validation, references and permissions.
* [Network access scope (nac_scope)](nac_scope.md) - NACScope says where network access applies and how strictly: a site, a zone, a Wi-Fi network, a switch or a range of its ports. The kind's fields, validation, references and permissions.
* [Network access settings (nac_settings)](nac_settings.md) - NACSettings is how network access works at a site (or everywhere). The kind's fields, validation, references and permissions.
* [NAT rule (nat_rule)](nat_rule.md) - NATRule is a destination, source, masquerade or one-to-one translation. The kind's fields, validation, references and permissions.
* [Network device (network_device)](network_device.md) - NetworkDevice adopts a device a discovery found: it gets a name, a site, a role and a profile, and is read even outside the discoveries' networks, by the node of its site. The kind's fields, validation, references and permissions.
* [Node settings (node_settings)](node_settings.md) - NodeSettings are a node's monitoring thresholds and integrations. The kind's fields, validation, references and permissions.
* [NTP service (ntp_service)](ntp_service.md) - NTPService keeps the node's clock in step with upstream servers and serves time on the listed interfaces. The kind's fields, validation, references and permissions.
* [OIDC provider (oidc_provider)](oidc_provider.md) - OIDCProvider is the identity provider people log in through. The kind's fields, validation, references and permissions.
* [OSPF area (ospf_area)](ospf_area.md) - OSPFArea is an OSPFv2/v3 area and the interfaces in it. The kind's fields, validation, references and permissions.
* [Path policy (path_policy)](path_policy.md) - PathPolicy steers marked traffic to the other sites over a chosen kind of path. The kind's fields, validation, references and permissions.
* [Policy route (policy_route)](policy_route.md) - PolicyRoute sends traffic that a filter rule marked through a chosen gateway or gateway group instead of the main routing table. The kind's fields, validation, references and permissions.
* [Policy set (policy_set)](policy_set.md) - PolicySet is the rules, in order. The kind's fields, validation, references and permissions.
* [Policy set instance (policy_set_instance)](policy_set_instance.md) - PolicySetInstance places a set: the From and To zones of its rules, the sources and destinations its rules leave open, and where in the order its rules start. The kind's fields, validation, references and permissions.
* [PPPoE link (pppoe)](pppoe.md) - PPPoE is a dial-up link over Ethernet to a provider: a PPP device (such as ppp0) that an interface of the model can put in a zone. The kind's fields, validation, references and permissions.
* [RADIUS accounting (radius_accounting)](radius_accounting.md) - RADIUSAccounting takes RADIUS accounting from switches and access points that authenticate users (802.1X) and from VPN concentrators: who is behind which address. The kind's fields, validation, references and permissions.
* [RADIUS client (radius_client)](radius_client.md) - RADIUSClient is a switch, access point or controller that may ask for network access, or a device that only reports accounting (a VPN concentrator: R9 moved the old accounting listener's sources here). The kind's fields, validation, references and permissions.
* [RADIUS server (radius_server)](radius_server.md) - RADIUSServer proves console logins against RADIUS servers (with PAP and a Message-Authenticator); the groups come from the answer's Filter-Id or Class attribute. The kind's fields, validation, references and permissions.
* [Role (role)](role.md) - Role is a named set of permissions of the form "<area>:<read|write>". The kind's fields, validation, references and permissions.
* [Rollout policy (rollout_policy)](rollout_policy.md) - RolloutPolicy says how a change spreads over the cluster: which member tries it first (the canary) and how many members may fail to apply it before it is taken back everywhere. The kind's fields, validation, references and permissions.
* [Static route (route)](route.md) - Route is a static route. The kind's fields, validation, references and permissions.
* [Router advertisement (router_advert)](router_advert.md) - RouterAdvert announces this node as an IPv6 router on one interface, with the prefixes clients configure addresses from. The kind's fields, validation, references and permissions.
* [SAML identity provider (saml_provider)](saml_provider.md) - SAMLProvider is a SAML 2.0 identity provider the console's login page offers (Entra ID, AD FS, Keycloak, Okta...). The kind's fields, validation, references and permissions.
* [Scan schedule (scan_schedule)](scan_schedule.md) - ScanSchedule runs a discovery scan on a node at an interval (ADR 0012). The kind's fields, validation, references and permissions.
* [Service (service)](service.md) - Service is a protocol and its ports. The kind's fields, validation, references and permissions.
* [Service group (service_group)](service_group.md) - ServiceGroup is a named set of services, service groups and entries of the built-in catalogue, for one purpose. The kind's fields, validation, references and permissions.
* [Site (site)](site.md) - Site is one location of the cluster. The kind's fields, validation, references and permissions.
* [SNMP agent (snmp_agent)](snmp_agent.md) - SNMPAgent answers SNMPv3 requests on the listed interfaces, from the listed networks only: the interface counters, addresses and routes of the node (IF-MIB, IP-MIB and the like), read-only. The kind's fields, validation, references and permissions.
* [SNMP profile (snmp_profile)](snmp_profile.md) - SNMPProfile is a way to ask devices over SNMP: SNMPv3 with a user and its keys (or v2c with a community). The kind's fields, validation, references and permissions.
* [SNMP user (snmp_user)](snmp_user.md) - SNMPUser is an SNMPv3 user of the node's SNMP agent: authenticated with SHA-256 and encrypted with AES, read-only. The kind's fields, validation, references and permissions.
* [TACACS+ server (tacacs_server)](tacacs_server.md) - TACACSServer proves console logins against TACACS+ servers (PAP); the groups come from an authorization request for the console's service. The kind's fields, validation, references and permissions.
* [User (user)](user.md) - User is an identity known to the appliance. The kind's fields, validation, references and permissions.
* [VLAN (vlan)](vlan.md) - VLAN is a tagged sub-interface of a node's device. The kind's fields, validation, references and permissions.
* [Guest vouchers (voucher_batch)](voucher_batch.md) - VoucherBatch is a set of voucher codes for a captive portal, made from a key the cluster keeps: the console shows them for printing. The kind's fields, validation, references and permissions.
* [VRF (vrf)](vrf.md) - VRF is a routing instance. The kind's fields, validation, references and permissions.
* [Wall display (wall_display)](wall_display.md) - WallDisplay is a screen that shows overviews in wall mode (ADR O6, docs/decisions/0021-overview-dashboards.md): paired once with a code the screen shows, it may read the overviews it rotates through for its scope and nothing else. The kind's fields, validation, references and permissions.
* [WireGuard peer (wg_peer)](wg_peer.md) - WGPeer is one peer of a tunnel, optionally bound to an identity. The kind's fields, validation, references and permissions.
* [WireGuard tunnel (wg_tunnel)](wg_tunnel.md) - WGTunnel is one WireGuard device. The kind's fields, validation, references and permissions.
* [Wireless controller (wireless_controller)](wireless_controller.md) - WirelessController is a controller the access point views read (network devices ADR N9), read only, with a read-only local account. The kind's fields, validation, references and permissions.
* [Early drop (xdp_filter)](xdp_filter.md) - XDPFilter drops packets from the networks of its aliases in the driver, before the packet filter and connection tracking see them: the first line against floods from hostile networks. The kind's fields, validation, references and permissions.
* [Zone (zone)](zone.md) - Zone groups interfaces and tunnels that share a trust level. The kind's fields, validation, references and permissions.

# Reference

* [Model annotation report](annotation-report.md) - How much of the annotation standard the model meets, per concern; generated by go generate ./internal/model.

# Moved

* [ADR: complete model annotations and fine-grained permissions (prompt 15, parts B and C, step 2)](adr-annotations-permissions.md) - Moved to decisions/0031-annotations-and-permissions.md; this stub stays for one release.
* [Authorization inventory](authz-inventory.md) - Moved to references/audits/authz-inventory.md; this stub stays for one release.
